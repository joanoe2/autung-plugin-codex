---
name: autung-verification
description: Use this skill at the end of the Autung lesson pipeline to verify outputs against project rules and quality checklists before delivering results.
---

# Verification Skill

## Purpose

Verify that all generated artifacts comply with project rules and quality standards before finishing the pipeline.

## When to Run

Act as the final judge once per momento after all its HTML lessons are ready and before delivery. Review the whole teaching sequence together. For Preescolar, review the three deliverables from `preescolar-ui` after that branch finishes.

## Verification Report

Write one Spanish report at `output/verification-report.md`. All paths below are relative to the run's output folder. For several momentos, keep each report in its own momento's output folder alongside that momento's drafts and HTML.

## Checks to Perform

### Primaria and Bachillerato

- [ ] Read the supplied source, `curriculum-analysis.md`, `learning-blueprint.md` and `curriculum-map.md`. Confirm the map follows the established format and includes concrete learner assessments.
- [ ] Compare the ordered lesson numbers in the map with `drafts/lesson-NN.md` and `lessons/lesson-NN.html`. Check for missing, duplicate or unplanned lessons. Read every matched pair.
- [ ] Trace the supplied diagrams, materials, blocks or Python through analyzed objectives, concepts and prerequisites to the lessons that teach them. Identify any omitted source concept or unsupported claim.
- [ ] For diagram-based lessons, reopen the original figure and follow each taught connection between its labeled endpoints. Compare the page/figure, component and pin labels, polarity and supply details with the analysis, draft and displayed page. Match materials to their BOM rows when supplied and verify quantities, values and units. For mixed inputs, cross-check the physical connections and claimed behavior against the actual block stacks or Python lines.
- [ ] Confirm that a blocking ambiguity has a focused question and that no activity or assessment relies on the unresolved fact. Treat an invented technical specification or unsafe instruction as a blocking finding. Assess unaffected work on its own evidence.
- [ ] Check that prerequisites are taught before use or established as prior knowledge. Compare task difficulty, vocabulary, scaffolding and expected autonomy with the age and learner profile.
- [ ] For each lesson, compare the mapped assessment with the draft and rendered HTML. Can the learner carry out the task as written and show the expected evidence? Do the observable criteria measure the stated objective?
- [ ] In each numbered primaria/bachillerato momento, verify a checkpoint is mapped, drafted and rendered in every even-numbered lesson (02, 04, 06, ...). It must assess the preceding pair and retain the same task, allocated time, evidence and criteria across the map, draft and HTML. A missing or changed checkpoint is a blocking FAIL; do not expect an extra lesson or a checkpoint after an unpaired final lesson.
- [ ] Require a teachable lesson in both formats: the learner can locate the source, follow the worked example, complete the practice in the allotted time and respond to the assessment. A topic outline or directions for a future author in place of a complete lesson is a blocking finding.
- [ ] Check source examples against the draft and displayed HTML: Python text and indentation, block labels, values, order and nesting. Compare the draft's explanations, steps, supports, media and assessment with the page for loss or changes in meaning.

### Language Rule

- [ ] All educational content is in Spanish.
- [ ] File and folder names follow the applicable branch's naming convention.
- [ ] Code snippets, variable names, function names, and comments inside code blocks are preserved in their original language.

### Primaria and Bachillerato HTML Quality

- [ ] Each lesson uses the exact canonical section headings in order: `Antes de clase` (only when planned), `¿Qué vas a lograr?`, `Materiales`, `1` `Conexión con el Mundo Real`, `2` `Introducción Técnica`, `3` `Exploración Guiada`, `4` `Desafío Práctico`, `Punto de control` (in even-numbered lessons), `¡Lo lograste!`, and `Lista de Verificación para el Docente`. Include prerequisites when established or planned.
- [ ] Reject custom or legacy section titles (such as «¿Qué vas a lograr?», «¡Lo lograste!», or «Lista de Verificación para el Docente»); treat renamed or missing canonical sections as a blocking FAIL.
- [ ] Preserve every planned step; there is no fixed maximum number of steps per section.
- [ ] Emojis are meaningful and restrained; there is no numeric minimum.
- [ ] Every even-numbered lesson has its planned checkpoint card, with pair, task, time, evidence and success criteria intact.
- [ ] Inline styles are used; no CSS classes or JavaScript.

### Preescolar

Apply the `preescolar-ui` output contract in place of the linear pipeline and its HTML checklist. Inspect `cuento.html`, `actividad-semana1.html` and `actividad-semana2.html` for source/topic fidelity, read-aloud cues suitable for ages 3–5, the two weekly station rotations, and the rhymed second-week retelling. Check the prescribed structure, brand and teacher observation checklists. Retain observability and one report per momento.

### Observability

- [ ] A log file was created in `logs/`.

## Report Format

```markdown
# Informe de verificación

## Momento y fecha

## Resumen

- Veredicto: PASS / WARN / FAIL
- Comprobaciones superadas: X / Y

## Hallazgos

| Lección y fuente | Archivo o sección | Evidencia del problema | Etapa responsable | Corrección requerida |
| --- | --- | --- | --- | --- |

## Acciones correctivas y recomprobación

...
```

## Rules

- Assign PASS when all applicable checks pass, WARN for documented nonblocking issues, and FAIL for blocking issues such as missing lessons, broken prerequisites, age-inappropriate tasks, altered source or missing assessment evidence. Record only checks actually performed.
- Route each finding to the stage where the discrepancy first arose: decomposer for source analysis, psychopedagogy designer for age adaptation or proposed sequence/evidence, planner for the final map, assessments or drafts, and HTML formatter for rendering losses. Route Preescolar content findings to `preescolar-ui` and log issues to observability.
- Correct blocking findings at their responsible stage and update affected downstream artifacts. Recheck the corrected chain and lesson set, then update the same report before delivery. Deliver only with PASS or a WARN that discloses the remaining findings.
