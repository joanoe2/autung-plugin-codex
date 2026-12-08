---
name: autung-verification
description: Use this skill at the end of the Autung lesson pipeline to check each momento’s lessons for Spanish, section names, order and counts, and the Moodle font and palette for primaria and bachillerato HTML.
---

# Verification Skill

## Purpose

Check appropriate Spanish, exact section names and order, and section counts. For primaria and bachillerato HTML, also check the font and palette specified by the Moodle design system.

## When to Run

Run once per momento, after all its HTML lessons and checkpoints are ready and before delivery. For Preescolar, run after the three `preescolar-ui` deliverables exist.

## Verification Report

Write one Spanish report at `output/verification-report.md`. For several momentos, keep each report in its momento's output folder.

## Checks

### 1. Language

- Every educational text (instructions, headings, questions, assessment wording) is in Spanish.
- The vocabulary and sentence complexity fit the learners' age and grade from the approved plan. For autonomous Primaria and secondary lessons, check that the wording defines unfamiliar terms and clearly names each action and expected result.
- Code snippets, identifiers, and comments inside code blocks keep their original language.

### 2. Section Names and Order (Primaria and Bachillerato)

Each lesson’s draft (`drafts/lesson-NN.md`) and HTML (`lessons/lesson-NN.html`) must contain these nine sections, spelled exactly as written and in this order:

1. `Antes de clase (videos)`
2. `Objetivos`
3. `Materiales`
4. `1. Conexión con el mundo real`
5. `2. Introducción técnica`
6. `3. Exploración guiada`
7. `4. Desafío práctico`
8. `5. Cierre y reflexión`
9. `Observación docente`

In Markdown, the numeric prefixes 1–5 are part of the headings. In HTML, read the numeric badge and nearby title inside the same `h2` as one heading. Normalize whitespace between the badge and the title. Check the number, punctuation and words. The lesson title (`h1`) and headings inside a section do not count as sections. A renamed, misspelled, missing, extra or out-of-order section is a FAIL.

### 3. Section Counts (Primaria and Bachillerato)

- Each lesson has exactly nine sections.
- Each section appears exactly once per lesson.

### 4. Font and Palette (Primaria and Bachillerato HTML)

- Follow [the Moodle design system](../autung-html/references/design-system.md) for the font stack and code font. The root declares the lesson stack. Code uses the approved monospace font.
- Every inline color, including gradient and shadow colors, belongs to the palette. Ignore whitespace inside `rgba()` when comparing values.

### Checkpoints de evaluación (Primaria y Secundaria)

Check that each completed pair in the numbered lesson sequence has one checkpoint draft and HTML, and that the activity appears inside «5. Cierre y reflexión» of its even-numbered lesson. Use the same age-appropriate Spanish and HTML font/palette checks as for the lessons. In the checkpoint draft and standalone HTML, check for the title naming both lessons and the three headings in order: «Actividades», «Respuestas y retroalimentación», «Próximo paso». Count those headings only on the checkpoint page. Include checkpoint findings in the same report.

### Preescolar

For `cuento.html`, `actividad-semana1.html`, and `actividad-semana2.html`, check the language as above, and check the section names and counts defined in `skills/programs/preescolar-ui/SKILL.md`. Nothing else.

## Report Format

```markdown
# Informe de verificación

## Momento y fecha

## Resumen

- Veredicto: PASS / FAIL
- Lecciones aprobadas: X / Y
- Checkpoints aprobados: X / Y (cuando corresponda)

## Hallazgos

| Lección | Archivo | Problema | Etapa responsable | Corrección requerida |
| --- | --- | --- | --- | --- |

## Acciones correctivas y recomprobación

...
```

## Rules

- Verdict PASS when every check passes. Otherwise FAIL.
- Each finding names the file, the section name, count, phrase, font or color that failed, and the required correction.
- Route each finding to the stage that produced it: planner for lesson and checkpoint drafts, including missing checkpoint pairs in the schedule; HTML formatter (`autung-html`) for lesson and checkpoint HTML, including placement, section names, order, counts, rendered language, font or palette; `preescolar-ui` for Preescolar.
- Return every FAIL to its stage, regenerate the affected artifacts, and rerun these checks on the affected lessons before delivery.
