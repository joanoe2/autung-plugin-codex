---
name: autung-html
description: Format planned primaria and bachillerato lesson drafts for Moodle. Also use for standalone requests to transform STEM, robotics, programming, AI, or electronics content into visually attractive, beginner-friendly Moodle lessons for students aged 12-16, including TinyMCE HTML, Micro:bit activities, robotics workshops, coding tutorials, and teacher materials.
---

# Moodle STEM Lesson Designer

Create Moodle-compatible lessons that reduce cognitive load while increasing engagement and instructional effectiveness.

## Workflow

For an Autung primaria or bachillerato momento:

1. Read `output/curriculum-map.md` and follow its lesson order. For every planned number, format `output/drafts/lesson-NN.md` as `output/lessons/lesson-NN.html` in the same momento's output folder. Return missing or incomplete drafts to `autung-curriculum-planner` before formatting that lesson.
2. Use the matching draft as the content source. Apply the Moodle template, cards and readable layout while preserving the objective, explanations, examples, activities, sequence, supports and learning path. Use these exact canonical section headings, in this order, each exactly once: «Antes de clase», «Objetivos», «Materiales», «Conexión con el mundo real», «Introducción técnica», «Exploración guiada», «Desafío práctico», «Camino de aprendizaje», «Observación docente». Do not add other section headings or use other titles for these sections.
3. Retain multimedia and block representations, including labels, values, order and nesting. Escape Python as needed for HTML so the displayed code, indentation, identifiers and comments match the draft exactly.
4. Render the learner's assessment prompt, criteria and expected evidence alongside the activity. Carry the teacher indicators into «Observación docente». If the layout cannot accommodate the lesson without losing substance, return it to the planner for revision.
5. Check each formatted page against its draft and the nine canonical sections. Pass the complete set to `autung-verification` for the momento verdict.

For a diagram-based draft, keep the page/figure reference beside the step that uses it. Retain the supplied diagram or direct learners to the figure in the supplied document. Keep labels legible and describe the relevant terminals and path in Spanish using their printed identifiers. Preserve the materials quantities, values and units, the worked example, the practice task and what learners must submit. Keep any unresolved build restriction visible at the affected step. If an endpoint, material specification or program mapping needed for the task is unsupported, return that step to the planner. Fit this content into the existing cards and section limits.

For standalone Moodle requests, analyze the supplied content, identify objectives, simplify the language for the audience and build the lesson and aligned teacher tools using the same templates and references. Always include the «Antes de clase» section with a video placeholder and preparation material. Autung Preescolar momentos use `preescolar-ui` for the cuento and two rotating-station activities in place of this workflow.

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

Produce Moodle-ready HTML using:

- assets/templates/full-lesson-template.html
- assets/components/*
- assets/checklists/teacher-checklist.html
