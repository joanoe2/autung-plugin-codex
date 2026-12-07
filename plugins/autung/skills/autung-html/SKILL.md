---
name: autung-html
description: Format planned primaria and bachillerato lesson drafts as Moodle HTML in Autung School's teal, cyan, and yellow inline-styled card system. Also use for standalone STEM, robotics, programming, AI, or electronics lessons.
---

# Moodle STEM Lesson Designer

Create Moodle-compatible lessons that reduce cognitive load while increasing engagement and instructional effectiveness.

## Contrato visual obligatorio

Use the Autung School style in `references/design-system.md` as the visual source of truth. Match the supplied Caja de Pago/NFC example's structure, spacing, palette, rounded white cards, teal gradient header, and dark technical-reference panels; treat its lesson text and URLs as sample content only. The HTML component assets must follow this same design system. Do not copy class-specific content, code, images, or links into unrelated lessons.

## Workflow

For an Autung primaria or bachillerato momento:

1. Read `output/curriculum-map.md` and follow its lesson order. For every planned number, format `output/drafts/lesson-NN.md` as `output/lessons/lesson-NN.html` in the same momento's output folder. Return missing or incomplete drafts to `autung-curriculum-planner` before formatting that lesson.
2. Use the matching draft as the content source. Build one complete Moodle-ready HTML fragment with a single outer Autung wrapper. Follow `assets/templates/full-lesson-template.html`; use these exact canonical Spanish section titles in order: `Antes de clase` (only when planned), `¿Qué vas a lograr?`, `Materiales`, the four numbered sections `1` `Conexión con el Mundo Real`, `2` `Introducción Técnica`, `3` `Exploración Guiada`, `4` `Desafío Práctico`, `Punto de control` (in even-numbered lessons), `¡Lo lograste!`, and `Lista de Verificación para el Docente`.
3. Keep the visual hierarchy close to the style reference: header with school/module label, lesson title and duration; planned `Antes de clase` card; `¿Qué vas a lograr?` card; `Materiales` block with the `Materiales` heading and grid; optional prerequisite/quick-reference cards; the four numbered teaching sections using their canonical titles verbatim; the `assets/components/checkpoint-card.html` for each planned even-numbered lesson; optional learning paths; `¡Lo lograste!`; `Lista de Verificación para el Docente`; and an assessment embed only when supplied.
4. Preserve the objective, explanations, examples, activity sequence, supports, closure, assessment evidence, and teacher indicators. For a checkpoint, retain the covered pair, prompt, allocated minutes, evidence, and success criteria exactly as mapped and drafted. Escape Python as needed so displayed code, indentation, identifiers, and comments match the draft exactly. Keep circuit labels, values, units, and source figure references exact.
5. Preserve supplied images, diagrams, and videos beside the step that uses them. Use only supplied or approved URLs; never invent embed links or copy URLs from the style example. Add descriptive alt text and captions to images, and keep iframe sources unchanged while styling the embed responsively.
6. Compare each page against its draft and `references/validation-checklist.md`. If styling would remove substantive content, or the draft has a source gap, return the affected step to the planner. Pass the complete set to `autung-verification` for the momento verdict.

For diagram-based drafts, keep the page/figure reference beside the step that uses it. Retain the supplied diagram or direct learners to the figure in the supplied document. Describe relevant terminals and paths in Spanish using their printed identifiers. Keep unresolved build restrictions visible at the affected step; return unsupported endpoints, material specifications, or program mappings to the planner.

Preserve the exact canonical section titles (`Antes de clase`, `¿Qué vas a lograr?`, `Materiales`, `Conexión con el Mundo Real`, `Introducción Técnica`, `Exploración Guiada`, `Desafío Práctico`, `¡Lo lograste!`, `Lista de Verificación para el Docente`, plus `Punto de control` in even-numbered lessons). Do not substitute conversational phrases such as «Objetivos», «Cierre y reflexión» or «Verificación docente», and do not invent custom section titles. Return any draft that omits a required section to the planner; preserve all substance when normalizing headings to the canonical names. Do not impose a four-step cap per section.

For standalone Moodle requests, analyze the supplied content, identify objectives, simplify language for the audience, and build the lesson and aligned teacher tools using the same visual contract. Include pre-class preparation only when planned. Autung Preescolar moments use `preescolar-ui` for the cuento and two rotating-station activities instead of this workflow.

## Required references

Always consult:

- references/writing-guidelines.md
- references/design-system.md
- references/pedagogical-framework.md
- references/validation-checklist.md

Consult when needed:

- references/coding-content-rules.md
- references/multimedia-rules.md
- references/assessment-guidelines.md

## Output

Produce one complete Moodle-ready HTML fragment rooted in the styled outer `<div>`. Use the full-lesson template and component assets as starting points, but restyle any legacy snippet to match the required Autung palette.

- The full-lesson template already supplies the only outer wrapper; do not nest `main-container.html` around it.

- Inline styles only; no `<style>`, external CSS, CSS classes, or JavaScript.
- No Markdown fences, document shell, or unresolved `{{...}}` placeholders in the delivered HTML.
- Keep media, checklists, and assessment embeds in the lesson plan's order; omit optional blocks when there is no corresponding source material.
- Always consult `assets/templates/full-lesson-template.html`, `assets/components/*`, and `assets/checklists/teacher-checklist.html`.
