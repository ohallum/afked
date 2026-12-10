// AFKed Pulse ingestion Worker (Cloudflare Workers Free plan + D1).
//
//   POST /v1/feedback   the app's feedback (validated, rate-limited)
//   GET  /v1/export     the founder's review session (Bearer PULSE_ADMIN_TOKEN)
//   POST /v1/clusters   the review session writes themes (Bearer token)
//   GET  /health
//
// Free-plan limits are hard caps: past them requests fail (the app keeps
// feedback queued and retries); nothing is billed. Feedback is untrusted
// data: it is stored and returned as text, never executed or followed.

import { MAX_BODY, safeEqual, validate } from "./validate.js";

const PER_INSTALL_DAY = 20;
const PER_ADDRESS_HOUR = 60;

const json = (obj, status = 200) =>
  new Response(JSON.stringify(obj), {
    status,
    headers: { "content-type": "application/json; charset=utf-8", "cache-control": "no-store", "x-content-type-options": "nosniff" },
  });

async function sha256(s) {
  const d = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(s));
  return [...new Uint8Array(d)].map((b) => b.toString(16).padStart(2, "0")).join("");
}

async function overLimit(env, req, row, now) {
  // Per network address per hour, keyed by a hash with a daily salt (no
  // addresses are stored).
  const ip = req.headers.get("cf-connecting-ip") || "unknown";
  const day = now.toISOString().slice(0, 10);
  const bucket = await sha256(`${env.RATE_SALT || "afked-pulse"}|${day}|${ip}`);
  const hour = Math.floor(now.getTime() / 3600e3);
  const r = await env.DB.prepare(
    "INSERT INTO rate (bucket, hour, n) VALUES (?1, ?2, 1) ON CONFLICT(bucket, hour) DO UPDATE SET n = n + 1 RETURNING n"
  ).bind(bucket, hour).first();
  if (r && r.n > PER_ADDRESS_HOUR) return true;
  if (row.install_id) {
    const since = new Date(now.getTime() - 864e5).toISOString();
    const c = await env.DB.prepare("SELECT COUNT(*) AS n FROM feedback WHERE install_id = ?1 AND received_at > ?2")
      .bind(row.install_id, since).first();
    if (c && c.n >= PER_INSTALL_DAY) return true;
  }
  return false;
}

async function ingest(req, env) {
  const len = Number(req.headers.get("content-length") || 0);
  if (len > MAX_BODY) return json({ error: "too large" }, 413);
  const raw = await req.text();
  if (raw.length > MAX_BODY) return json({ error: "too large" }, 413);
  let body;
  try {
    body = JSON.parse(raw);
  } catch {
    return json({ error: "invalid JSON" }, 400);
  }
  const now = new Date();
  const v = validate(body, now);
  if (!v.ok) return json({ error: v.error }, 400);
  const row = v.row;
  if (await overLimit(env, req, row, now)) return json({ error: "rate limited" }, 429);
  await env.DB.prepare(
    `INSERT INTO feedback (id, created_at, received_at, category, text, app_version, install_id, diagnostics, spam)
     VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8, ?9) ON CONFLICT(id) DO NOTHING`
  ).bind(row.id, row.created_at, row.received_at, row.category, row.text, row.app_version, row.install_id,
    row.diagnostics ? JSON.stringify(row.diagnostics) : null, row.spam).run();
  return json({ ok: true }, 202);
}

function admin(req, env) {
  const h = req.headers.get("authorization") || "";
  return env.PULSE_ADMIN_TOKEN && safeEqual(h, `Bearer ${env.PULSE_ADMIN_TOKEN}`);
}

async function exportFeedback(url, env) {
  const since = url.searchParams.get("since") || "1970-01-01T00:00:00Z";
  const spam = url.searchParams.get("spam") === "1" ? 1 : 0;
  const { results } = await env.DB.prepare(
    `SELECT id, created_at, received_at, category, text, app_version, install_id, diagnostics, spam, status, cluster_id
       FROM feedback WHERE received_at > ?1 AND spam <= ?2 ORDER BY received_at LIMIT 1000`
  ).bind(since, spam).all();
  const clusters = (await env.DB.prepare("SELECT * FROM clusters ORDER BY priority DESC LIMIT 200").all()).results;
  return json({ feedback: results, clusters });
}

async function writeClusters(req, env) {
  let body;
  try {
    body = JSON.parse(await req.text());
  } catch {
    return json({ error: "invalid JSON" }, 400);
  }
  const now = new Date().toISOString();
  const stmts = [];
  for (const c of (body.clusters || []).slice(0, 200)) {
    if (typeof c.id !== "string" || !/^[a-z0-9-]{1,64}$/.test(c.id)) continue;
    stmts.push(env.DB.prepare(
      `INSERT INTO clusters (id, title, summary, category, members, installs, priority, status, updated_at)
       VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8, ?9)
       ON CONFLICT(id) DO UPDATE SET title=?2, summary=?3, category=?4, members=?5, installs=?6, priority=?7, status=?8, updated_at=?9`
    ).bind(c.id, String(c.title || "").slice(0, 120), String(c.summary || "").slice(0, 1000), String(c.category || "other").slice(0, 20),
      c.members | 0, c.installs | 0, Number(c.priority) || 0,
      ["open", "planned", "in_progress", "shipped", "declined"].includes(c.status) ? c.status : "open", now));
  }
  for (const a of (body.assign || []).slice(0, 1000)) {
    if (typeof a.id === "string" && typeof a.cluster === "string") {
      stmts.push(env.DB.prepare("UPDATE feedback SET cluster_id = ?2, status = CASE WHEN status = 'new' THEN 'reviewed' ELSE status END WHERE id = ?1")
        .bind(a.id, a.cluster.slice(0, 64)));
    }
  }
  // Keep the rate table small (older than two days).
  stmts.push(env.DB.prepare("DELETE FROM rate WHERE hour < ?1").bind(Math.floor(Date.now() / 3600e3) - 48));
  if (stmts.length) await env.DB.batch(stmts.slice(0, 50 * 20));
  return json({ ok: true, written: stmts.length - 1 });
}

export default {
  async fetch(req, env) {
    const url = new URL(req.url);
    try {
      if (url.pathname === "/health") return json({ ok: true });
      if (url.pathname === "/v1/feedback" && req.method === "POST") return await ingest(req, env);
      if (url.pathname === "/v1/export" && req.method === "GET") return admin(req, env) ? await exportFeedback(url, env) : json({ error: "unauthorized" }, 401);
      if (url.pathname === "/v1/clusters" && req.method === "POST") return admin(req, env) ? await writeClusters(req, env) : json({ error: "unauthorized" }, 401);
      return json({ error: "not found" }, 404);
    } catch (e) {
      return json({ error: "temporarily unavailable" }, 503); // the app retries later
    }
  },
};
