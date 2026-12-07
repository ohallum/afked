# AFKed — Approved Orbital Collapse Exit Animation

## 1. Founder Approval

The founder has selected **Orbital Collapse** as the permanent signature dismissal animation for AFKed.

This is the original Orbital Collapse concept demonstrated in the ChatGPT interactive prototype.

Do not explore alternative animations, redesign the existing loading animation or reinterpret the approved visual direction.

This is an incremental refinement to the existing application.

## 2. Creative Direction

The opening and closing animations should feel like two halves of the same experience.

- Opening: AFKed gathers intelligence.
- Closing: AFKed completes its mission and returns control to the gamer.

The closing animation should reuse the visual language of the approved loading animation:

- Counter-rotating orbital rings.
- Subtle purple energy.
- Small orbiting particles.
- Centered AFKed wordmark.
- Smooth acceleration.
- Controlled inward collapse.
- A final point of light.

The experience should feel premium, sophisticated and satisfying.

**90% premium. 10% personality.**

## 3. Trigger

Trigger Orbital Collapse when the gamer clicks the existing **Time to Play** button.

Do not change the button's placement, wording, dimensions or surrounding footer.

Prevent duplicate triggers from repeated clicks.

## 4. Approved Animation Timeline

Total target duration: **720 milliseconds.**

### Phase 1 — Dashboard Departure

0–216ms

- Smoothly scale the existing dashboard from 100% to 95%.
- Fade the dashboard from full opacity to zero.
- Reveal the centered animation underneath.
- Avoid abrupt transitions or excessive blur.

### Phase 2 — Orbital Reveal

0–180ms

- Reveal the centered afked. wordmark.
- Fade in both orbital rings.
- Reveal the surrounding particles.
- Begin counter-rotation immediately.
- Maintain the existing dark background.

### Phase 3 — Orbital Acceleration

180–396ms

- The outer ring rotates clockwise.
- The inner ring rotates counterclockwise.
- Particles follow the orbital motion.
- The wordmark remains centered and clearly recognizable.
- The orbital energy begins accelerating inward.

### Phase 4 — Orbital Collapse

396–677ms

- Both rings rapidly contract toward the center.
- Rotation accelerates during contraction.
- Particles spiral inward.
- The wordmark contracts with the rings.
- All visual elements converge toward one central point.

The collapse must feel coordinated, not like separate elements independently fading away.

### Phase 5 — Final Point

Approximately 550–720ms

- A small, subtle purple-white point of light appears at the center.
- The remaining energy contracts into that point.
- The point disappears completely.
- The overlay is hidden.
- Control returns to the game.

No additional messaging or confirmation screen.

## 5. Exact Visual Specifications

Reuse the existing approved loading animation assets and styles wherever possible.

### Colors

- Background: #101018
- Primary purple: #A78BFA
- Wordmark white: #F5F5FA
- Particle color: #C4B5FD
- Secondary energy purple: #6944CC
- Highlight: #F5EEFF

### Wordmark

- Text: afked.
- "afk" in purple.
- "ed" in white.
- Period in purple.
- Font weight: 900.
- Reference prototype font size: 80px.
- Reference letter spacing: -6px.
- Centered horizontally and vertically.

Use the existing approved brand typography rather than introducing another font.

### Orbital Rings

Reference dimensions:

- Outer diameter: 216px.
- Inner diameter: 190px.
- Ring thickness: approximately 2px.

Use conic-gradient energy trails with transparent sections.

Outer ring gradient:

- Transparent: 0–43%.
- Subtle purple: 65%.
- Primary purple: 95%.
- Bright highlight: 98%.
- Transparent: 100%.

The inner ring begins approximately 180 degrees opposite the outer ring.

### Particles

- Approximately 15 particles.
- Diameter: 2–4px.
- Orbital radius: 109–121px.
- Opacity: 35–95%.
- Subtle purple glow.
- No randomized explosions or excessive particle effects.

### Final Energy Point

- Reference diameter: 8px.
- Soft purple-white center.
- Restrained surrounding glow.
- Rapid contraction and disappearance.

Scale these reference dimensions proportionally for the existing overlay viewport.

## 6. Reference CSS Keyframes

Use these keyframes as the reference for the approved prototype. Adapt them to the existing animation infrastructure rather than creating a duplicate system.

```css
@keyframes dashboardExit {
  0% {
    opacity: 1;
    transform: scale(1);
  }
  30%, 100% {
    opacity: 0;
    transform: scale(.95);
  }
}

@keyframes orbitalOuter {
  0% {
    opacity: 0;
    transform: scale(1.1) rotate(0deg);
  }
  25% {
    opacity: 1;
  }
  55% {
    opacity: 1;
    transform: scale(1) rotate(100deg);
  }
  100% {
    opacity: 0;
    transform: scale(.01) rotate(440deg);
  }
}

@keyframes orbitalInner {
  0% {
    opacity: 0;
    transform: scale(1.1) rotate(180deg);
  }
  25% {
    opacity: .9;
  }
  55% {
    opacity: 1;
    transform: scale(1) rotate(80deg);
  }
  100% {
    opacity: 0;
    transform: scale(.01) rotate(-300deg);
  }
}

@keyframes orbitalParticles {
  0% {
    opacity: 0;
    transform: scale(1) rotate(0deg);
  }
  25% {
    opacity: 1;
  }
  55% {
    opacity: .8;
    transform: scale(.95) rotate(90deg);
  }
  100% {
    opacity: 0;
    transform: scale(.01) rotate(360deg);
  }
}

@keyframes orbitalWordmark {
  0% {
    opacity: 0;
    transform: scale(.94);
  }
  25%, 50% {
    opacity: 1;
    transform: scale(1);
  }
  70% {
    opacity: 1;
    transform: scale(.85);
  }
  94%, 100% {
    opacity: 0;
    transform: scale(.01);
  }
}

@keyframes orbitalCore {
  0%, 76% {
    opacity: 0;
    transform: scale(0);
  }
  84% {
    opacity: 1;
    transform: scale(1);
  }
  100% {
    opacity: 0;
    transform: scale(0);
  }
}
```

Reference animation assignments:

```css
.dashboard-exit {
  animation: dashboardExit 720ms ease-in both;
}

.orbital-outer {
  animation: orbitalOuter 720ms
    cubic-bezier(.4, 0, .8, 1) both;
}

.orbital-inner {
  animation: orbitalInner 720ms ease-in both;
}

.orbital-particles {
  animation: orbitalParticles 720ms ease-in both;
}

.orbital-wordmark {
  animation: orbitalWordmark 720ms ease-in-out both;
}

.orbital-core {
  animation: orbitalCore 720ms linear both;
}
```

## 7. Overlay Dismissal Behavior

After the animation completes:

- Hide the overlay completely.
- Restore focus to the game where supported.
- Preserve AFKed's background process.
- Preserve cached intelligence.
- Preserve game detection.
- Preserve the user's current session.
- Preserve the configured overlay hotkey.

**Time to Play dismisses the overlay. It does not terminate AFKed.**

Do not leave a black window, invisible input-blocking surface or animation container over the game.

## 8. Reopening Behavior

When the gamer uses the configured overlay hotkey:

- Reopen the existing overlay immediately using cached intelligence.
- Restore the previous category where appropriate.
- Do not replay the loading animation unnecessarily.
- Allow Time to Play to trigger Orbital Collapse again.

Manual refresh should continue using the existing approved loading animation.

## 9. Performance and Accessibility

- Target smooth 60 FPS animation where supported.
- Prefer compositor-friendly transforms and opacity.
- Respect system and application reduced-motion preferences.
- Provide immediate dismissal when reduced motion is enabled.
- Escape should remain an immediate dismissal mechanism.
- Include a reliable dismissal fallback if animation completion fails.
- Release animation resources after dismissal.
- Never interfere with gameplay or bypass anti-cheat restrictions.
- No audio by default.

## 10. Permanent Cost Mandate

This feature must introduce:

- Zero additional API requests.
- Zero cloud processing.
- Zero recurring expenses.
- Zero paid dependencies.
- Zero external animation assets.
- Zero per-user operating costs.

Reuse native animation capabilities and existing application components.

## 11. Continuous Iteration Mandate

Do not rebuild the application.

Do not redesign the dashboard.

Do not change the existing loading animation.

Do not introduce a separate animation framework if the existing implementation can support this.

Extend the current Time to Play dismissal handler.

Preserve all previously approved functionality.

## 12. Acceptance Testing

Verify the following:

- Time to Play triggers Orbital Collapse.
- Both rings visibly counter-rotate.
- The particles spiral inward.
- The wordmark contracts into the center.
- The final point of light disappears.
- The entire animation completes in approximately 720ms.
- The overlay disappears completely.
- Game focus is restored where supported.
- AFKed remains running in the background.
- The hotkey reopens the overlay.
- Repeated dismissal works correctly.
- Rapid button clicks do not cause duplicate animations.
- Reduced-motion dismissal works.
- No invisible window intercepts game input.
- No material CPU or GPU overhead remains after dismissal.
- No unrelated functionality regresses.
- No operating costs are introduced.

Provide a working preview or short screen recording demonstrating the completed animation before marking this iteration complete.

## Final Product Standard

The animation should become a recognizable AFKed brand interaction.

It should feel like the software has completed its job, gathered its energy and disappeared so the gamer can do what they came to do.

No unnecessary friction. No waiting. No distractions.

**We keep up. You just play.**