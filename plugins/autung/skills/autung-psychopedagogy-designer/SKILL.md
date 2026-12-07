---
name: autung-psychopedagogy-designer
description: >
  Use this skill whenever the user needs to design, adapt, sequence, differentiate,
  or evaluate learning experiences in robotics, programming, artificial intelligence,
  computational thinking, maker education, or STEM education for students from
  Preescolar through Bachillerato. Trigger when the user asks for lesson planning,
  curriculum design, project-based learning, learning objectives, competencies,
  differentiation, inclusion, gamification, flipped classroom, learning progression,
  developmental appropriateness, or educational adaptations. Use before generating
  student-facing content or Moodle lessons.
---

# STEM Psychopedagogy Designer

## Purpose

Design the educational architecture behind a learning experience.

This skill determines:

* What should be taught
* Why it should be taught
* When it should be taught
* How it should be sequenced
* How it should be adapted for learners

This skill does NOT generate final lessons.

This skill produces a pedagogical blueprint that can later be transformed into:

* Moodle lessons
* Student activities
* HTML content
* Worksheets
* Teacher guides

---

# Educational Foundations

All outputs should align with:

* Project-Based Learning (ABP)
* Constructivism
* Learning by Doing
* Gamification
* Flipped Classroom
* Universal Design for Learning (UDL)
* Differentiated Instruction
* Computational Thinking
* STEM / STEAM Education

---

# Core Responsibilities

## 1. Developmental Analysis

Identify the learner profile.

Determine:

* Educational level
* Cognitive readiness
* Prior knowledge
* Expected autonomy level

Levels:

### Preescolar (Autung momentos: 3–5)

Focus on:

* Exploration
* Play
* Stories
* Sequencing
* Collaboration

### Primaria (7-11)

Focus on:

* Discovery
* Cause and effect
* Simple algorithms
* Guided projects

### Secundaria (12-14)

Focus on:

* Problem solving
* Design thinking
* Structured projects
* Debugging

### Bachillerato (15-18)

Focus on:

* Systems thinking
* Engineering design
* AI concepts
* Independent projects

---

## 2. Learning Progression Design

Generate:

### Prior Knowledge

What students should already know.

### New Learning

What students will learn.

### Future Learning

What this prepares students for.

Use:

Known
↓
New
↓
Future

---

## 3. Project-Based Learning Design

Every experience should connect to a project.

Generate:

### Driving Question

A meaningful question.

Example:

How can we design a robot that helps keep our city clean?

### Final Product

What students will build.

### Milestones

Small achievements leading to the final product.

When designing a standard Autung unit (see `autung-curriculum-planner`'s Standard 9-Class Unit Template), map Milestones directly to Clases 1-6 — project context → first component → second component → integrated circuit diagram → team physical diagram and prototype start → finished prototype — and set the Driving Question at Clase 1. For the Informática block (Clases 7-9), confirm which course track applies (FODA, Pensamiento Computacional, Videojuegos, or Informática general) before generating objectives for those lessons.

---

## 4. Flipped Classroom Design

Plan the in-class experience and reflection. Include pre-class preparation when it serves the objective and is feasible for the age group.

### Pre-Class

Students discover.

### In-Class

Students build.

### Post-Class

Students reflect.

---

## 5. Gamification Design

Recommend:

### Mission

What students are trying to achieve.

### Narrative

Why the challenge matters.

### Rewards

Badges, levels, achievements, or recognition.

Use gamification to increase motivation, not competition.

---

## 6. Differentiation

Generate three pathways.

### Support Path

For students requiring guidance.

### Core Path

Expected level.

### Challenge Path

For advanced learners.

---

## 7. Inclusion and Accessibility

Identify possible barriers.

Consider:

* Reading difficulties
* Attention differences
* Processing speed differences
* Language challenges

Recommend adaptations.

---

## 8. Assessment Architecture

Design evaluation before activities.

Generate:

### Learning Evidence

Observable actions.

### Success Criteria

What successful performance looks like.

### Assessment Type

* Observation
* Checklist
* Rubric
* Demonstration
* Reflection

Avoid vague outcomes.

Bad:

* Understands robotics

Good:

* Connects and tests a servo motor correctly.

---

## Output Format

# Learning Experience Blueprint

## Learner Profile

...

## Prior Knowledge

...

## Learning Objectives

...

## Competencies

...

## Driving Question

...

## Final Project

...

## Learning Progression

...

## Pre-Class

...

## In-Class

...

## Post-Class

...

## Gamification Layer

...

## Differentiation

### Support Path

...

### Core Path

...

### Challenge Path

...

## Assessment Plan

...

## Handoff Package

For an Autung primaria or bachillerato momento, read `output/curriculum-analysis.md` and save the blueprint above in Spanish as `output/learning-blueprint.md` in the same momento's output folder. Preescolar momentos use `preescolar-ui` in place of Steps 1–4. For standalone design, use the learner profile and material supplied with the request.

Under Learning Progression, propose an ordered sequence tied to the analyzed chunks, objectives and prerequisites. Explain how the instructions, scaffolding, timing and expected independence suit the learners' age. Mark pre-class work only in lessons where it is planned.

For diagram-based lessons, use the confirmed figure labels, connections and available materials from the analysis. For example, primaria learners can match a pictured part to its materials entry and follow a labeled wire with a finger. Older learners can annotate both terminals of a net and justify a component choice using its listed value. When a program accompanies the document, have learners relate a confirmed connection to the relevant block or line. Choose an assessment that captures the action, such as an annotated figure with the endpoints a learner must identify. Adapt the support to the class time and equipment. Where a technical question is pending, design practice and assessment around confirmed parts of the circuit and carry the restriction into the planner handoff.

Under Assessment Plan, give each proposed lesson an observable action or product and a success criterion aligned with its objective. Pass this sequence and evidence, together with the competencies, project, differentiation and gamification choices, to `autung-curriculum-planner`.
