---
name: autung-html
description: Format planned primaria and bachillerato lesson drafts for Moodle. Also use for standalone requests to transform STEM, robotics, programming, AI, or electronics content into visually attractive, beginner-friendly Moodle lessons for students aged 12-16, including TinyMCE HTML, Micro:bit activities, robotics workshops, coding tutorials, and teacher materials.
---

# Moodle STEM Lesson Designer

Create autonomous flipped-classroom lessons for Moodle. Preserve the explanations, examples, resources and feedback a learner needs to prepare, practice, and check their own work without a live instructor.

## Workflow

For an Autung primaria or bachillerato momento:

1. Read `output/curriculum-map.md` and follow its lesson order. For every planned number, format `output/drafts/lesson-NN.md` as `output/lessons/lesson-NN.html` in the same momento's output folder. Return missing or incomplete drafts to `autung-curriculum-planner` before formatting that lesson.
2. Use the draft as the content source and [the complete Autung HTML template](assets/templates/full-lesson-template.html) as the visual and structural source. Preserve the objectives, explanations, activities, evidence, reflection and self-check criteria. Render these nine sections exactly once, in order:

   1. `Antes de clase (videos)`
   2. `Objetivos`
   3. `Materiales`
   4. `1. Conexión con el mundo real`
   5. `2. Introducción técnica`
   6. `3. Exploración guiada`
   7. `4. Desafío práctico`
   8. `5. Cierre y reflexión`
   9. `Observación docente`

   Use one `h2` per section and one `h1` for the lesson title. In cards 1–5 the number inside the heading appears in a separate badge. The number and heading text together are the canonical title. Keep other labels and differentiated routes inside their parent section.
3. Retain multimedia and block representations, including labels, values, order and nesting. Escape Python as needed for HTML so the displayed code, indentation, identifiers and comments match the draft exactly.
4. Render the learner's assessment prompt, criteria and expected evidence alongside the activity. Put the [graduated hints component](assets/components/graduated-hints.html) next to the main challenge. Keep the full answer separate from the hints in its self-check location. Render each class's «Errores frecuentes» guide within section 3 or 4. Repeat the [common error box](assets/components/common-error-box.html) for each case and preserve the symptom, possible cause, check, correction and observable result. Keep the model answer, checklist or rubric where the draft uses it. Carry the learner-facing checklist into «Observación docente». Send missing supports back to the planner.
5. Read the checkpoint schedule in the map. Format each `checkpoints/checkpoint-NN.md` as `checkpoints/checkpoint-NN.html` with the [checkpoint template](assets/templates/checkpoint-template.html). Put graduated hints by the relevant tasks in «Actividades». Group the questions before the answers and use the template’s native expandable feedback. Under «Próximo paso», explain how to select a recovery option and when to continue. Repeat the [recovery route component](assets/components/recovery-route.html) for each option with its review reference, practice, new attempt, expandable feedback and decision. In the second lesson of each pair, insert the same complete checkpoint in `{{evaluation_checkpoint}}` under «5. Cierre y reflexión». Use an `h3` for its title and `h4` for its subheadings within the lesson. Leave the slot empty in lessons without a checkpoint. Keep the activity and recovery instructions usable within Moodle even when a local file link is unavailable.
6. Check each formatted page against its draft and its applicable template. Pass the lessons and checkpoints to `autung-verification` for the momento verdict.

For a diagram-based draft, keep the page/figure reference beside the step that uses it. Retain the supplied diagram or reproduce its verified connection details where students need them. Include enough in the page to follow the task if the source document is unavailable to students. Keep labels legible and describe the relevant terminals and path in Spanish using their printed identifiers. Preserve the materials quantities, values and units, the worked example, the practice task and what learners must submit. Keep any unresolved build restriction visible at the affected step. If an endpoint, material specification or program mapping needed for the task is unsupported, return that step to the planner. Fit this content into the existing cards and section limits.

For standalone Moodle requests, analyze the supplied content, identify objectives, simplify the language for the audience and build the lesson and aligned teacher tools using the same templates and references. Always include «Antes de clase (videos)» with the supplied lesson videos or a labeled space when none is supplied, plus written preparation that works independently of the video. Follow the planner’s autonomous lesson guidance for standalone lessons as well. Autung Preescolar momentos use `preescolar-ui` for the cuento and two rotating-station activities in place of this workflow.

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

Fill the named slots in the full template to produce an HTML fragment for Moodle or TinyMCE. The root wrapper contains the title bar followed by the nine section cards. Fill the content slots with the lesson’s own HTML. Use the relevant components inside the cards for videos, materials, examples, steps, figures, tables and callouts. Use the teacher checklist component for student self-check criteria inside «Observación docente». The checklist can also be used by an observer when present.

Fill the hint fields with the draft's three hints as paragraphs or example markup. Fill the error box's `{{error}}` field with the case's labeled steps. Place recovery cards in the checkpoint template's `{{next_step}}` field and preserve the exercise and its feedback as separate content. Keep the expandable hints and feedback closed initially.

Use lesson-specific media only. When videos are supplied, repeat the responsive video component with a meaningful title for every video. When no video is supplied, include a visible labeled space such as «Espacio reservado para el video de preparación», without an iframe. Remove unused optional markup and all template tokens before handoff.
