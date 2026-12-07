# Autung School Visual System

Use the supplied Caja de Pago/NFC lesson as the visual reference for every Moodle page. Reproduce its Autung colors, proportions, rounded cards, and hierarchy—not its subject-specific wording, circuit, or URLs.

## Palette

- Deep teal: `#045f63` — headings, primary panels, borders.
- Teal: `#13808a` — supporting text and secondary accents.
- Turquoise: `#12c9cc` — borders, highlights, and interactive details.
- Dark teal: `#02383b` — code panels and teacher checklist.
- Pale aqua: `#f0fdfd` — page canvas and alternating table rows.
- Yellow: `#ffdf40` — badges, emphasis, and warm callouts.
- Olive: `#c8cd54` — secondary accent and tips.
- White: `#ffffff` — cards and text on dark panels.

Do not introduce unrelated purple, blue, green, or gray themes. Keep text/background contrast readable; reserve white text for dark teal or gradient panels.

## Page shell

Use one outer `<div>` with inline styles and this visual profile: font stack `'Plus Jakarta Sans', 'Nunito', 'Segoe UI', system-ui, -apple-system, sans-serif`; `max-width: 1024px`; centered; `padding: 24px`; `line-height: 1.65`; text `#045f63`; background `#f0fdfd` with the subtle radial-dot pattern `radial-gradient(rgba(19, 128, 138, 0.14) 1.5px, transparent 1.5px)` at `24px` sizing; `border-radius: 28px`; and a soft turquoise border.

The full-lesson template supplies this one wrapper; do not wrap its output again with `main-container.html`. Use that component only when building a page without the full template.

Typography: title 32px, section heading 24px, card heading 22px, subheading 18px, body 15px, and teacher-checklist text 14px.

## Hierarchy and components

- **Header:** centered gradient `#045f63 → #13808a → #12c9cc`; 42px/30px padding; 24px radius; soft teal shadow; thin yellow border. Show an `Autung School` badge, the lesson title, and the duration in a yellow pill. Add the module name only when the source provides it.
- **Content cards:** white background, 22–24px radius, 26px padding, 30px bottom spacing, and a subtle teal shadow. Use a 6px top border or an 8px teal left border to distinguish the card type.
- **Pre-class card (`Antes de clase`):** include only when planned. Use the heading `Antes de clase` (do not append `(opcional)` to the heading text). Use the white, teal-left-border treatment; supplied video iframes should fill the card, use a 580px target height when appropriate, rounded corners, and a 2px turquoise border. Do not fabricate a video placeholder URL.
- **Objectives (`Objetivos`):** use the heading `Objetivos` in deep teal (not «¿Qué vas a lograr?»); checklist bullets in deep teal; highlight safety-critical facts with a yellow background.
- **Materials (`Materiales`):** include a deep-teal `Materiales` heading above the responsive grid `repeat(auto-fit, minmax(190px, 1fr))`, 20px gap. Each centered white card uses a large relevant emoji, bold deep-teal name, and concise teal quantity/purpose. Rotate only through the defined palette.
- **Technical quick reference:** use a deep-teal outer card with a darker `#02383b` `<pre><code>` panel, pale text, and yellow label. Preserve wiring, units, identifiers, indentation, and warnings exactly.
- **Numbered sections (1–4):** four white cards with a 6px palette top border; number in a 48px rounded-square deep-teal badge with yellow text; title in deep teal; readable 15px body text. Always use these four canonical titles in order: `1` `Conexión con el mundo real`, `2` `Introducción técnica`, `3` `Exploración guiada`, and `4` `Desafío práctico`. Let the approved plan determine the number of steps inside each section.
- **Questions, challenges, and tips:** pale yellow or pale olive fills, teal borders, dashed teal outlines for reflection prompts, and 16–18px rounded corners. Keep warnings visually distinct with the yellow accent.
- **Media:** responsive images with descriptive alt text and captions. Style supplied iframes at full width with rounded corners and turquoise borders; preserve their original `src` and permissions.
- **Closure (`Cierre y reflexión`):** teal-to-turquoise gradient, white body text, yellow heading `Cierre y reflexión` (not «¡Lo lograste!») and yellow border; retain the learner task, reflection, and next-step cue when present.
- **Teacher checklist (`Verificación docente`):** dark teal `#02383b` card, white text, heading `Verificación docente`, turquoise labels, yellow/olive dimension accents, and clear spacing between conceptual, procedural, and attitudinal evidence.

## Moodle and accessibility

- Put styles directly on HTML elements. No `<style>` blocks, external stylesheets, CSS classes, or JavaScript.
- Prefer semantic headings and lists; keep tables legible on narrow screens and code blocks horizontally scrollable.
- Use meaningful image alt text and captions. Keep iframe titles, `allowfullscreen`, and source URLs from the supplied material.
- Use emojis as meaningful visual cues, not as a quota. Avoid repeating decorations that compete with the lesson content.
