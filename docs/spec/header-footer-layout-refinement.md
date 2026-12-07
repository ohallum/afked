# AFKed: Header, Footer & Global Control Layout Refinement
(Founder handoff, 2026-12-07. Kept verbatim in substance.)

Refine the existing AFKed interface to establish a professional, consistent visual hierarchy across the application. This is a targeted layout improvement, not a rebuild. Inspect existing components and preserve their functionality.

## Header
Permanent arrangement:
- Left: menu icon, AFKed logo.
- Right: search, settings, profile avatar, close.

Changes:
- Remove the permanent tagline from the header.
- Move the tracked-game count into the existing game navigation.
- Move the username into the profile dropdown.
- Inspect the lock control and relocate it to the appropriate settings or utility menu without removing its functionality.
- Make the AFKed logo return to the existing home experience.
- Add descriptive tooltips to icon-only controls.
- Maintain consistent icon sizing and spacing.

## Footer
Arrangement:
- Left: intelligence status and last-checked timestamp.
- Right: refresh icon and the primary Time to Play button.

Behaviour:
- Remove the permanent completed progress bar.
- Show progress only during actual refresh operations.
- Do not fabricate progress percentages.
- Replace technical completion language with meaningful user-facing status.
- Use "You're caught up" only when supported by the available intelligence.
- Distinguish current, refreshing, cached, offline and unavailable states.
- Keep Time to Play available during refresh.
- Prevent duplicate refresh requests.

## Design system
| Element | Value |
|---|---|
| Header height | ~52 px |
| Footer height | ~60 px |
| Horizontal padding | 16 px |
| Utility icon size | 18–20 px |
| Minimum utility hit area | 36 × 36 px |
| Control spacing | 8 px |
| Primary button height | 36–40 px |
| Button corner radius | 8 px |
| Spacing increments | 4 px |

Adapt these dimensions to the existing compact, standard and large overlay modes.

## Visual hierarchy
- Reserve filled purple buttons for primary actions and selected controls.
- Neutral icon buttons for utilities.
- Subtle outlined buttons for secondary actions.
- Text links for external resources.
- Compact chips for content filters.
- Underlined or otherwise clearly differentiated active navigation tabs.
- Avoid excessive pill-shaped containers and unnecessary borders.

## Layout behaviour
- Keep the header and footer fixed; the main content scrolls independently.
- Prevent content from being clipped behind the header or footer.
- Maintain consistent alignment across all tabs.
- Support larger text and keyboard navigation.
- Handle narrow overlay widths without overlapping controls.
- Preserve all existing shortcuts, preferences and application behaviour.

## Constraints
- No new infrastructure, paid services or recurring costs.
- Use existing components and styling conventions.
- Update the shared design system so future features follow the same layout rules.
- Verify the final layout across all supported overlay sizes before marking the task complete.
