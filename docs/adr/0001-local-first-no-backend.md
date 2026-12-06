# ADR-0001: Local-first, no backend

Status: Accepted (2026-12-06)

## Context
The top business requirement is near-zero marginal cost: growing from 100 to 100,000 users must not grow infrastructure spend. Gamers must not need an account, and no paid AI API or cloud database may be required.

## Decision
All detection, fetching, ranking, personalization and storage run on the user's PC. Each install fetches news directly from approved public sources, for the games its owner plays only. GameIntel operates no API server or database. The only planned hosted asset is a static, signed catalog file (ADR-0004).

## Consequences
+ Cost per install is effectively zero; no scaling work, no on-call, no user-data liability.
+ Privacy by construction: nothing about the player leaves the machine.
− Ranking can't use cross-user signals (e.g. "trending"). If ever wanted, it must come from sources that publish such signals, or an opt-in, aggregated design reviewed with the founder.
− Each source sees requests from many IPs; we must respect per-source terms and rate limits (staggered jitter, cache-first, ≤ 12 targets).
