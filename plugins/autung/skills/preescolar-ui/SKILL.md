---
name: preescolar-ui
description: "Trigger: lección preescolar, cuento y actividades preescolar, momento preescolar 3-5 años, Estación Desconectada, Estación Tecnológica. Genera cuento + 2 actividades semanales en HTML estilo Autung."
license: Apache-2.0
metadata:
  author: "joanoe"
  version: "1.0"
---

# Skill: Preescolar UI

## Activation Contract

Load when the user asks to create or adapt an Autung Preescolar (3-5 años) "momento": a
cuento plus two weekly rotating-station activities, or mentions "Estación Desconectada",
"Estación Tecnológica", "cuento contado dos veces", or "momento preescolar".

## Hard Rules

- Output exactly 3 files: `cuento.html`, `actividad-semana1.html`, `actividad-semana2.html`.
  Never merge them or add more.
- Reuse the Autung brand verbatim from `references/autung_html_lesson.md` (main container, palette
  `#12c9cc`/`#0891b2`/`#0e7490`, background `#ecfdf5→#d1fae5`). Do not redesign it.
- Inline styles only. Never use `<style>`, CSS classes, or JavaScript.
- Station color coding is fixed and must never change across lessons: Estación Desconectada
  = coral `#ff7043` top-border; Estación Tecnológica = teal `#12c9cc` top-border.
- `actividad-semana2.html`'s story recap MUST be a rhymed retelling (verse), never a
  verbatim repeat of `actividad-semana1.html`'s plain recap.
- Assume the child cannot read: short read-aloud sentences, teacher-facing narration/gesture
  cues (e.g. "🗣️ Dilo así"), no instruction that requires independent reading by the student.

## Decision Gates

| Input missing | Ask the user |
|---|---|
| Story topic | Offer an early computational-thinking concept fit for 3-5 años: secuencias, patrones, or causa-efecto. |
| Mascot | Offer Auty, Nina, or Tino (the three established Autung plush mascots). |

## Execution Steps

1. Read `assets/story-example.html`, `assets/activity-semana1-example.html`, and
   `assets/activity-semana2-example.html` — these are the validated structural ground truth.
   Match their component layout exactly; only the story/topic content changes.
2. Confirm story topic and mascot with the user if not given (see Decision Gates).
3. Write `cuento.html`: header card → "Antes de narrar" teacher-prep callout → 3-4 numbered
   scene cards (emoji illustration + narration paragraph + "🗣️ Dilo así" dashed callout) →
   purple closing card teasing the week-2 retelling.
4. Write `actividad-semana1.html`: header → plain-retelling recap card → materials grid →
   gold rotation banner → coral/teal station-pair grid → green teacher-checklist callout →
   purple closing.
5. Write `actividad-semana2.html`: same shape as semana1, but the recap card is rhymed
   verse, the rotation banner calls out swapping which group starts at which station, and
   each station's activity description shows more independence than semana1.
6. Verify against the Output Contract checklist before returning.

## Output Contract

Return the 3 file paths written, plus explicit confirmation of: exactly 3 files present, no
`<style>`/classes/JS, station colors correct (coral=Desconectada, teal=Tecnológica), week-2
recap is rhymed (not copy-pasted), read-aloud teacher cues present, sentences short enough
for a non-reading 3-5-year-old audience.

## References

- `references/autung_html_lesson.md` — shared Autung brand: container, palette, component library,
  writing principles by age.
- `assets/story-example.html`, `assets/activity-semana1-example.html`,
  `assets/activity-semana2-example.html` — validated reference templates (ground truth).
- Pedagogical source (autung repo):
  `robotica/capacitacion_docente_preescolar/cuentos.html` — Fase 1/2/3 methodology
  (narrativa, estaciones rotativas, repetición estratégica con rima).
