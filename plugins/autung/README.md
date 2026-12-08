# Autung Lesson Pipeline — Codex plugin

ChatGPT/Codex plugin that transforms source code, circuits, schematics and technical material into ready-to-use Spanish (español) teaching sequences for Moodle.

## What it does

Runs the five-step Autung pipeline from `AGENTS.md`:

1. **Decompose** — analyzes symbols, concepts, prerequisites and circuit details (`autung-curriculum-decomposer`).
2. **Design** — adapts sequence, scaffolding and evidence to the learners (`autung-psychopedagogy-designer`).
3. **Plan + draft** — writes `curriculum-map.md` and renders `curriculum-plan.html` with the template for the educational level. Primaria also gets a separate `pedagogical-objectives.html` page. The planner then writes numbered lessons and evaluation checkpoints (`autung-curriculum-planner`).
4. **Format for Moodle** — converts drafts to `lessons/lesson-NN.html` and `checkpoints/checkpoint-NN.html` (`autung-html`).
5. **Judge** — issues `verification-report.md` before delivery (`autung-verification`).

Primaria, Bachillerato, Media General, and Secundaria use an autonomous flipped classroom. Students use written preparation, worked examples, step-by-step activities and self-assessment to learn without a live instructor. Every lesson includes graduated hints and a guide to common errors. After each pair of numbered lessons in a momento, the second lesson closes with a checkpoint and a recovery route with targeted review and a new attempt.

For projects that combine hardware and software, the lesson schedule reserves time for both. A code starting point leads to circuit work with confirmed materials and connections. A circuit starting point leads to designing, programming and checking the behavior in the agreed environment.

Preescolar (3–5 años) uses `preescolar-ui` instead of steps 1–4. An adult facilitates a read-aloud story and two weekly rotating stations.

## Skills

Bundled under `skills/` (one folder per skill, standard `SKILL.md`):

- `autung-curriculum-decomposer`
- `autung-psychopedagogy-designer`
- `autung-curriculum-planner` (includes the planning and objectives templates in `assets/` and their guide in `references/`)
- `autung-html` (includes `assets/` + `references/`)
- `autung-verification`
- `preescolar-ui` (includes `assets/` + `references/`)

All generated educational content stays in Spanish; code identifiers are never translated. Skill paths in `AGENTS.md` point to this flattened `skills/<name>/` layout.

## Install / test locally

```bash
# Marketplace catalog (repo root)
# .agents/plugins/marketplace.json -> ./plugins/autung (local)
```

Then install `autung` from the local marketplace in ChatGPT/Codex and invoke it with source material, e.g.:

> Aquí tienes el código fuente. Crea clases sobre bucles.

## Source of truth

`AGENTS.md` (root and `plugins/autung/AGENTS.md`) is the pipeline contract (language rule, teaching brief, model/effort assignments, outputs). Keep the plugin copy in sync with the root file — only the `skills/` path prefix differs.
