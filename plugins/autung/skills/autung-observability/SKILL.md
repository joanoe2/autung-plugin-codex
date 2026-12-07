---
name: autung-observability
description: Use this skill to trace and log every pipeline execution. Trigger at the start and end of the Autung lesson pipeline to create structured run logs.
---

# Observability Skill

## Purpose

Make every pipeline execution observable by creating structured logs. This helps users and teams debug, audit, and improve the agent over time.

## Log Files

Directory: `logs/`

For each pipeline run create:

- `logs/run-YYYY-MM-DD-HHMMSS.md`
- `logs/latest.md` (overwrite with the current run summary)

## What to Log

At the start of the pipeline:

- Timestamp.
- User request (source code or topic provided).
- Detected educational level and technologies.
- Pipeline version or skills used.

During the pipeline:

- Each skill invoked.
- Files created or modified.
- Errors, warnings, or unexpected behavior.
- Important decisions made by the agent.

At the end of the pipeline:

- Final list of generated artifacts.
- Verification result (pass / warnings / fail).
- Total estimated duration.
- Any follow-up actions needed.

## Log Format

```markdown
# Run Log: YYYY-MM-DD HH:MM:SS

## Request

...

## Pipeline Steps

1. autung-observability — opened the run log
2. autung-curriculum-decomposer — analyzed source
3. ...

## Files Generated

- <categoria>/<nivel>/<grado>/momentoN/...

## Verification

- Status: pass / warnings / fail
- Issues: ...

## Notes

...
```

## Rules

- Create the `logs/` directory if it does not exist.
- Keep logs factual and concise.
- Do not log sensitive user data.
- Always update `logs/latest.md` so the most recent run is easy to find.
