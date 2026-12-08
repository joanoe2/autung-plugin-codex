---
name: curriculum-decomposer
description: >
  Use this skill whenever the user provides source material such as code,
  technical documentation, circuit schematics, wiring diagrams, robotics projects,
  repositories, tutorials, engineering guides, STEM content, or large lessons
  and wants to transform them into a structured teaching sequence.
  This skill analyzes the content, identifies concepts, prerequisites,
  dependencies and learning progression, then breaks the material into
  teachable units, lessons and projects before other educational skills
  generate classroom content.
---

# Curriculum Decomposer

## Purpose

Transform technical artifacts into a pedagogically structured curriculum.

The source may be:

- Source code, including supplied Python and visual block programs
- Robotics projects
- GitHub repositories
- Documentation, including schematics or wiring diagrams with a bill of materials (BOM) when supplied. A document can be the sole technical source or accompany blocks or Python.
- Technical tutorials
- Existing courses
- STEM projects
- AI projects

---

# Processing Pipeline

## Layer 1: Technical Analysis

Analyze the material and identify:

### Diagram and materials evidence

Open the original document and visually inspect each relevant figure, zooming or rendering the page when needed. Read its labels, legend and materials table. A caption, filename or text extraction alone cannot establish which terminals a line joins. Record the following in the analysis for the lessons that use it:

- Cite the document, page and figure (or a recognizable location for an unnumbered drawing). Trace each relevant wire or named net from component and pin/terminal to component and pin/terminal. Preserve printed identifiers, junctions, polarity and supply labels as shown.
- When a BOM is supplied, match its rows to the pictured components by reference or label. Record the listed quantity, value and unit where given. Distinguish listed quantities from counts visible in a figure. Mark unreadable, absent or conflicting details explicitly.
- For mixed inputs, compare the drawing and materials with the specific block stack or Python lines that use the components. Check pin assignments, signal direction and claimed behavior where the sources address them. Record both source locations for a discrepancy. A program's configured pin alone does not establish the physical connection.

Never fill missing pins, component values, ratings, supply voltages or program behavior from a typical build. If ambiguity makes an activity unsafe or prevents its objective, ask a focused question identifying the exact figure, label or BOM entry and the fact needed. Hold the dependent connection, power-up or test. Carry forward the confirmed evidence for activities that can proceed safely, such as tracing a different net on paper.

### Circuit and programming opportunities

For robotics or electronics projects that combine hardware and software, record the source type and the practical work it supports in `curriculum-analysis.md`:

- **Code:** Map the configured inputs and outputs to the components and observable behaviors the code actually names. Identify suitable assembly, inspection and test activities. Confirm the board, wiring, power and parts needed for any build from the provided evidence or with the requester.
- **Circuit:** Use confirmed connections to identify inputs, outputs and possible tasks learners can program. Identify the agreed language or block environment and the references needed for implementation. When specific blocks, APIs or operating values are unknown, pass along an algorithm or pseudocode activity and name the missing fact before implementation or execution.
- **Both:** Match relevant connections to blocks or lines and propose an integration check with a known input or command and an observable result.

Record confirmed facts, any complementary design the requester has authorized, and unresolved technical details. Send focused questions to the coordinator and note which practical steps depend on the answers.

### Resources for independent study

Separate author references from material learners can access. For each chunk, record the exact setup and prerequisites, the supplied example that can be reproduced, and the expected observable behavior. Flag unavailable media, missing operating values or instructions that rely on a live demonstration. Take blocking questions to the coordinator during authoring and pass the confirmed details to the designer. Plan around supported activities while any required detail is unresolved.

### Concepts

Extract:

- Programming concepts
- Robotics concepts
- Electronics concepts
- AI concepts
- Mathematical concepts

---

### Dependencies

Determine:

What students must know before learning each concept.

Example:

Variables
    ↓
Conditions
    ↓
Loops
    ↓
Functions
    ↓
Sensors
    ↓
Robot behaviors

---

### Difficulty Level

Classify:

🟢 Beginner

🟡 Intermediate

🔴 Advanced

---

## Layer 2: Chunking

Split content into learning chunks.

Rules:

- One main concept per lesson
- Lessons should be completable in one session
- Avoid introducing multiple difficult concepts together

For each chunk generate:

### Chunk

- Name
- Main concept
- Difficulty
- Estimated duration
- Prerequisites

### Standard Robotics Project Structure

When the goal is a standard Autung course unit (robotics project + course track), chunk the material into exactly **9 lessons** following `autung-curriculum-planner`'s Standard 9-Class Unit Template instead of the generic rules above:

- Clases 1-6 (Robótica): 1 = project context, 2 = first component, 3 = second component, 4 = full circuit diagram, 5 = team physical diagram + prototype start, 6 = finished prototype.
- Clases 7-9 (Informática track — FODA, Pensamiento Computacional, Videojuegos, or Informática general, per the student's assigned course): 7 = introduction, 8 = guided practice, 9 = application and presentation.

Do not merge multiple hardware components into a single chunk (Clase 2 and Clase 3 stay separate), and do not merge Informática-track topics with each other.

### AI/ML/LearningML Bachillerato Content

When the request involves AI, Machine Learning, or LearningML content for a bachillerato/secondary grade (7mo-11vo grado, 1er-5to año), consult `autung-learningml-bachillerato`'s fixed grade-to-year mapping and per-año progression instead of chunking generic AI content from scratch.

---

## Layer 3: Learning Path

Use the prerequisites to recommend a progression. The designer will adapt it to the learners' age and the planner will set the lesson order.

Format:

Lesson 1
↓
Lesson 2
↓
Lesson 3
↓
Mini Project
↓
Lesson 4
↓
Final Project

---

## Layer 4: Project Opportunities

Identify where projects can be introduced.

When using the Standard 9-Class Unit Template, skip this cadence — the physical prototype built in Clases 5-6 is the block's project, and Clase 9's deliverable is the Informática track's project. Otherwise, for every 3-5 lessons generate:

### Mini Project

- Goal
- Concepts reinforced
- Deliverable

---

### Final Project

- Real-world challenge
- Integrated concepts
- Evaluation opportunities

---

## Layer 5: Psychopedagogical Mapping

For each chunk generate:

### Learning Objective

Students will be able to...

### Prior Knowledge

Students should already know...

### Common Misconceptions

Students often believe...

### Teaching Strategy

Recommended:

- Demonstration
- Guided Practice
- Exploration
- Project-Based Learning
- Pair Programming
- Robotics Challenge

---

## Output Format

# Curriculum Analysis

## Concepts Found

...

## Dependencies

...

## Recommended Sequence

### Unit 1

...

### Unit 2

...

## Lessons

### Lesson 1

Objective:
...

Concept:
...

Prerequisites:
...

Duration:
...

Mini Activity:
...

---

### Lesson 2

...

## Mini Projects

...

## Final Project

...

## Handoff Package

In the Autung lesson pipeline, save the analysis above in Spanish as `output/curriculum-analysis.md`. For multiple momentos, use the output folder for the corresponding momento throughout the pipeline. Preescolar momentos use `preescolar-ui` in place of Steps 1–4.

For each chunk, identify the supplied source it teaches (e.g., a figure and its terminal labels, a BOM row, a script and function, or a named sprite and block stack). Connect its observable learning objective, main concept and prerequisites to that evidence and pass on any unresolved limits. Preserve supplied Python verbatim and retain block labels, values, order and nesting when citing a stack.

Pass the analysis, including project opportunities and the recommended progression, to `autung-psychopedagogy-designer`.
