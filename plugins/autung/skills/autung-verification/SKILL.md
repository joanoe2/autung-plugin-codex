---
name: autung-verification
description: Use this skill at the end of the Autung lesson pipeline to check each momento's lessons for appropriate Spanish language, exact canonical section names and order, and correct section counts.
---

# Verification Skill

## Purpose

Check every lesson of a momento for four things only:

1. Appropriate language.
2. Correct section names and order.
3. Correct section counts.
4. Font and palette: Poppins everywhere, and only colors from the closed palette in `references/design-system.md`.

Do not check anything else: source fidelity, prerequisites, assessments, emoji use, file names, or the run log.

## When to Run

Run once per momento, after all its HTML lessons are ready and before delivery. For Preescolar, run after the three `preescolar-ui` deliverables exist.

## Verification Report

Write one Spanish report at `output/verification-report.md`. For several momentos, keep each report in its momento's output folder.

## Checks

### 1. Language

- Every educational text (instructions, headings, questions, assessment wording) is in Spanish.
- The vocabulary and sentence complexity fit the learners' age and grade from the approved plan.
- Code snippets, identifiers, and comments inside code blocks keep their original language.

### 2. Section Names and Order (Primaria and Bachillerato)

Each lesson's draft (`drafts/lesson-NN.md`) and HTML (`lessons/lesson-NN.html`) must contain these nine sections, spelled exactly as written and in this order:

1. `Antes de clase`
2. `Objetivos`
3. `Materiales`
4. `Conexión con el mundo real`
5. `Introducción técnica`
6. `Exploración guiada`
7. `Desafío práctico`
8. `Camino de aprendizaje`
9. `Observación docente`

A renamed, misspelled, missing, extra, or out-of-order section is a FAIL. Legacy names count as renamed sections.

### 3. Section Counts (Primaria and Bachillerato)

- Each lesson has exactly nine sections.
- Each section appears exactly once per lesson.

### 4. Font and Palette

- Every `font-family` names `Poppins` followed by `sans-serif`. Any other family (`Segoe UI`, `Courier New`, `monospace`, `system-ui`, `-apple-system`) is a FAIL.
- Every `<pre>` and `<code>` declares `font-family: Poppins, sans-serif`.
- Every color in a `style` attribute appears in the closed palette in `references/design-system.md`. Any other color is a FAIL.

### Preescolar

For `cuento.html`, `actividad-semana1.html`, and `actividad-semana2.html`, check the language as above, and check the section names and counts defined in `skills/programs/preescolar-ui/SKILL.md`. Nothing else.

## Report Format

```markdown
# Informe de verificación

## Momento y fecha

## Resumen

- Veredicto: PASS / FAIL
- Lecciones aprobadas: X / Y

## Hallazgos

| Lección | Archivo | Problema | Etapa responsable | Corrección requerida |
| --- | --- | --- | --- | --- |

## Acciones correctivas y recomprobación

...
```

## Rules

- Verdict PASS when every check passes. Otherwise FAIL.
- Each finding names the file, the wrong section name, count, or phrase, and what it should be.
- Route each finding to the stage that produced it: planner for `drafts/`; HTML formatter (`autung-html`) for `lessons/*.html` section names, order, counts, and rendered language; `preescolar-ui` for Preescolar.
- Return every FAIL to its stage, regenerate the affected artifacts, and rerun these checks on the affected lessons before delivery.
