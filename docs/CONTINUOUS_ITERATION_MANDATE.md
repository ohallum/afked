# AFKed: Continuous Iteration Mandate (founder, 2026-12-07)

We are iterating on an existing product, not repeatedly building a new one. All future feature requests, founder feedback and development handoffs are incremental improvements to the current application unless explicitly stated otherwise.

## Development rules
- Inspect the current implementation before making changes.
- Reuse existing components, services, data structures and functionality.
- Extend existing systems before proposing new ones.
- Preserve all previously approved functionality and design decisions.
- Do not create duplicate systems that accomplish similar objectives.
- Do not redesign unrelated portions of the application.
- Do not introduce unnecessary architectural complexity.
- Do not restart development because a new opportunity has been identified.
- Fix underlying problems rather than repeatedly replacing entire features.
- Maintain backward compatibility where practical.
- Comply with FOUNDER_COST_MANDATE.md at all times.

## Release report (every iteration)
- What existing functionality was improved.
- What was added.
- What was fixed.
- What existing components were reused.
- Whether any regressions were introduced.
- Whether operating costs changed.
- What remains unresolved.

## Philosophy
Build on what works. Fix what doesn't. Add what creates value. Remove what creates friction. Never reinvent unnecessarily. Every version of AFKed should be a better version of the previous one, not a different product.


## Addendum (founder, 2026-12-07): the marketing site moves with the app
Every release increment also updates the marketing site (`site/marketing`). This covers What's new, the version, and any feature, UI, FAQ or requirement that changed. The release report includes a "Marketing site:" line. CI enforces it (`internal/sitecheck`).
