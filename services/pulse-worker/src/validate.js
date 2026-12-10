// AFKed Pulse: request validation shared by the Worker and its tests.
// Only allowlisted fields are kept; everything else is dropped.

export const MAX_BODY = 16 * 1024;
export const MAX_TEXT = 2000;
export const CATEGORIES = ["feature", "broken", "content", "other"];
const DIAG_STRINGS = ["gameId", "gameName", "launcher", "section", "timeframe", "os", "resolution", "contentStatus"];
const DIAG_LISTS = ["sourceErrors", "errorCodes"];
const HEX32 = /^[0-9a-f]{32}$/;
const CODE = /^[a-z0-9][a-z0-9:._/-]{0,59}$/;

function str(v, max) {
  if (typeof v !== "string") return "";
  // Strip control characters except newlines; cap length.
  const s = v.replace(/[\u0000-\u0009\u000B-\u001F\u007F﻿]/g, "").trim();
  return [...s].slice(0, max).join("");
}

function diagnostics(d) {
  if (d === undefined || d === null) return null;
  if (typeof d !== "object" || Array.isArray(d)) return null;
  const out = {};
  for (const k of DIAG_STRINGS) {
    const v = str(d[k], 80);
    if (v) out[k] = v;
  }
  for (const k of DIAG_LISTS) {
    if (Array.isArray(d[k])) {
      const v = [...new Set(d[k].filter((c) => typeof c === "string" && CODE.test(c)))].slice(0, 20);
      if (v.length) out[k] = v;
    }
  }
  for (const [k, lo, hi] of [["scalePercent", 1, 500], ["briefingMs", 1, 600000]]) {
    if (Number.isInteger(d[k]) && d[k] >= lo && d[k] <= hi) out[k] = d[k];
  }
  return Object.keys(out).length ? out : null;
}

// validate returns {ok:true, row} or {ok:false, error}.
export function validate(body, now = new Date()) {
  if (!body || typeof body !== "object" || Array.isArray(body)) return { ok: false, error: "body must be a JSON object" };
  const id = typeof body.id === "string" ? body.id : "";
  if (!HEX32.test(id)) return { ok: false, error: "bad id" };
  if (!CATEGORIES.includes(body.category)) return { ok: false, error: "bad category" };
  const text = str(body.text, MAX_TEXT);
  if ([...text].length < 3) return { ok: false, error: "text too short" };
  const install = typeof body.installId === "string" && HEX32.test(body.installId) ? body.installId : null;
  let created = new Date(body.createdAt);
  if (isNaN(created) || Math.abs(created - now) > 31 * 864e5) created = now; // queued up to 30 days on the PC
  return {
    ok: true,
    row: {
      id,
      created_at: created.toISOString(),
      received_at: now.toISOString(),
      category: body.category,
      text,
      app_version: str(body.appVersion, 40) || "unknown",
      install_id: install,
      diagnostics: diagnostics(body.diagnostics),
      spam: isSpam(text) ? 1 : 0,
    },
  };
}

// isSpam: cheap heuristics. Flagged feedback is kept (hidden by default)
// so a false positive is never lost.
export function isSpam(text) {
  const links = (text.match(/https?:\/\/|www\./gi) || []).length;
  if (links >= 3) return true;
  if (/(.)\1{24,}/u.test(text)) return true; // 25+ of the same character
  const words = text.toLowerCase().match(/[a-z]{3,}/g) || [];
  if (/\b(viagra|casino|crypto airdrop|seo services|backlinks)\b/i.test(text)) return true;
  if (words.length >= 12 && new Set(words).size / words.length < 0.2) return true; // the same words over and over
  return false;
}

// Constant-time comparison for the admin token.
export function safeEqual(a, b) {
  if (typeof a !== "string" || typeof b !== "string") return false;
  let diff = a.length ^ b.length;
  for (let i = 0; i < Math.max(a.length, b.length); i++) diff |= (a.charCodeAt(i) || 0) ^ (b.charCodeAt(i) || 0);
  return diff === 0;
}
