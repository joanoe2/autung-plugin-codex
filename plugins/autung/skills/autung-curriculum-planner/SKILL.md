---
name: autung-curriculum-planner
description: >
  Use this skill whenever the user wants to design a robotics, programming,
  artificial intelligence, maker, STEM or STEAM curriculum over multiple weeks,
  months, terms, semesters, or academic years. Use for scope and sequence,
  yearly planning, curriculum mapping, academic roadmaps, learning pathways,
  competency progression, unit planning, educational programs, robotics clubs,
  extracurricular programs, technology courses, or school-wide STEM initiatives.
  This skill creates curriculum maps and level-specific HTML plans for Primaria,
  Bachillerato, Media General, and Secundaria. It also creates a pedagogical
  objectives page for Primaria and writes the Markdown lessons in the Autung pipeline.
---

# Curriculum Planner

## Purpose

Design the long-term educational roadmap.

For standalone curriculum planning, use the requested scope and the Curriculum Blueprint format below. Use the HTML templates from the [planning guide](references/planning-html.md) for the confirmed educational level unless the user specifies another format. Use learner age to adapt the activities.

In the pipeline, finalize the map and assessments, render the HTML artifacts for the level, then author autonomous flipped-classroom lessons for Primaria, Bachillerato, Media General, and Secundaria. Preescolar momentos use `preescolar-ui` in place of Steps 1–4.

---

# Educational Foundations

All curriculum designs should align with:

* Project-Based Learning (ABP)
* STEAM Education
* Computational Thinking
* Learning Progression
* Spiral Curriculum
* Gamification
* Flipped Classroom
* Universal Design for Learning (UDL)

---

# Curriculum Design Process

## Step 1: Analyze Inputs

In the pipeline, use the original sources alongside `output/curriculum-analysis.md` and `output/learning-blueprint.md`. A project document with a schematic or wiring diagram can drive the entire sequence. Use its BOM, blocks or Python when supplied. Use the analysis to check source coverage and prerequisites, and the blueprint to select age-appropriate activities, supports and evidence.

Collect:

* Educational level
* Student age range
* Duration
* Available technologies
* Desired competencies
* School goals
* Final project expectations

Examples:

### Technologies

* Micro:bit
* Nezha
* Ring:bit
* AI Lens
* ESP32
* Arduino
* Scratch
* MakeCode
* Python
* Teachable Machine

---

## Step 2: Define Learning Journey

Generate:

### Entry Profile

What students know at the beginning.

### Exit Profile

What students should know by the end.

### Transformation Statement

Describe how students evolve during the program.

Example:

Students progress from simple block programming to designing autonomous intelligent robotic systems.

---

## Step 3: Define Curriculum Units

Create units organized from simple to complex.

Each unit should contain:

### Unit Title

### Big Idea

### Essential Question

### Competencies

### Main Project

### Estimated Duration

---

## Step 4: Design Project Progression

Use a scaffolded project approach.

Structure:

Mini Project
↓
Mini Project
↓
Integrated Project
↓
Final Project

Projects should build upon previous learning.

---

## Step 5: Competency Mapping

Map competencies across the curriculum.

Categories:

### Technical

Programming, robotics, AI.

### Cognitive

Problem solving, critical thinking.

### Creative

Innovation, design thinking.

### Social

Communication, teamwork.

### Ethical

Responsible use of technology and AI.

---

## Step 6: Learning Progression

For each unit identify:

### Prior Knowledge

### New Learning

### Future Learning

Format:

Known
↓
New
↓
Future

---

## Step 7: Assessment Architecture

Define:

### Diagnostic Assessment

Before learning.

### Formative Assessment

During learning.

### Summative Assessment

After learning.

### Portfolio Evidence

Artifacts collected during the program.

In the pipeline map, identify each assessment by lesson number under the applicable Assessment Strategy heading. Write the concrete prompt the learner will perform, the evidence they will show or submit, and the observable criteria students use to check their own work. For example: «Con el programa dado, predice qué mostrará la pantalla para dos entradas y compruébalo. Entrega tus predicciones y resultados. En cada caso, señala qué condición explica la salida». Adapt the task to the actual source and learner profile.

---

## Educational Levels

### Preescolar (Autung momentos: 3–5)

Focus on:

* Play
* Sequencing
* Storytelling
* Exploration
* Collaboration

Recommended duration:

20-40 minutes per lesson.

---

### Primaria (7-11)

Focus on:

* Algorithms
* Sensors
* Robotics basics
* Cause and effect
* Guided projects

Recommended duration:

45-60 minutes.

---

### Secundaria (12-14)

Focus on:

* Computational thinking
* Engineering process
* Debugging
* Design challenges

Recommended duration:

60-90 minutes.

---

### Bachillerato (15-18)

Focus on:

* Systems thinking
* Embedded systems
* AI
* IoT
* Engineering design

Recommended duration:

90-120 minutes.

---

# Output Format

# Curriculum Blueprint

## Program Overview

### Educational Level

### Duration

### Technologies

### Final Vision

---

## Entry Profile

...

## Exit Profile

...

## Competencies

### Technical

...

### Cognitive

...

### Creative

...

### Social

...

### Ethical

...

---

## Curriculum Map

### Unit 1

Title:
...

Big Idea:
...

Essential Question:
...

Duration:
...

Mini Project:
...

---

### Unit 2

...

---

## Project Roadmap

### Project 1

...

### Project 2

...

### Final Project

...

---

## Assessment Strategy

### Diagnostic

...

### Formative

...

### Summative

...

---

---

# Standard Unit Template: 9-Class Project Block

For Autung's regular course structure, a curriculum unit is built from a **fixed 9-class block**: 6 classes of Robótica followed by 3 classes of an Informática track. Use this template as the default project progression (replacing the generic Mini Project → Mini Project → Integrated Project → Final Project scaffold from Step 4) whenever the request is for a standard Autung course unit, unless the user explicitly asks for a different structure.

## Block A — Robótica (Clases 1-6)

Progression from project context to a finished physical prototype, introducing one hardware component at a time.

Apply the build and test steps below only where the supplied evidence supports them. If a missing or disputed detail blocks a step, carry the focused question forward and teach the unaffected objective with the documented circuit. For example, students can annotate a confirmed path while a supply connection awaits clarification. Assess the work they can actually complete.

### Clase 1 — Presentación del Proyecto

* Introduce the project's real-world context: what it is, where it is used, why it matters.
* Connect to the grade's context in `PlanEstudio.txt` (e.g., Ciudades Inteligentes, Logística, Smart Home).
* Driving question and motivation. No hardware yet.

### Clase 2 — Primer Componente

* Introduce the first component (e.g., LED).
* Teach how to identify and connect it (pins, wiring).
* Represent it in a diagram tool, or in an emulator/simulator if the component is supported there. If the emulator does not support the component, use a diagram tool or physical demo instead.
* Guided practice wiring/simulating and testing basic behavior.

### Clase 3 — Segundo Componente

* Same structure as Clase 2, with a different component.
* Reinforce the diagram/emulator skill introduced in Clase 2.
* Optionally compare/contrast behavior with the first component.

### Clase 4 — Integración del Circuito

* Connect all components introduced so far into a single circuit.
* Represent the full circuit in a diagram tool.
* Validate the design as a system (wiring + logic) before building anything physical.

### Clase 5 — Diseño Físico en Equipo

* Students form groups of 4.
* Each group produces a physical (físico) circuit diagram based on Clase 4's design.
* Groups begin assembling the physical prototype.

### Clase 6 — Construcción del Prototipo

* Groups finish building and testing the physical prototype.
* Debug and iterate as needed.
* Short in-group demo of the working prototype.

## Block B — Informática (Clases 7-9)

Students are enrolled in one of four course tracks; the topic for this block depends on the student's assigned course. **Only one track applies per student group — do not merge tracks.** If the track is not already known from project memory or the user's request, ask before generating this block:

* FODA
* Pensamiento Computacional
* Videojuegos
* Informática (general)

Use this generic 3-class progression, adapted to the assigned track's content:

### Clase 7 — Introducción y Exploración

Present the core concept/tool of the track with examples and real-world relevance.

### Clase 8 — Práctica Guiada

Students apply the concept/tool with scaffolded, hands-on activities.

### Clase 9 — Aplicación y Presentación

Students produce a small deliverable applying the concept/tool and present or reflect on it.

Track-specific notes:

* **FODA**: Clase 8 applies a FODA analysis (Fortalezas, Oportunidades, Debilidades, Amenazas) to the robotics prototype built in Block A; Clase 9 presents the analysis and proposes improvements.
* **Pensamiento Computacional**: Clase 7 introduces the four pillars (descomposición, reconocimiento de patrones, abstracción, algoritmos); Clase 8 practices them with plugged/unplugged activities; Clase 9 applies them to solve a small challenge.
* **Videojuegos**: Clase 7 introduces game design basics and the tool (e.g., Scratch); Clase 8 builds core mechanics; Clase 9 finishes the game and playtests it.
* **Informática (general)**: adapt Clases 7-9 to the grade's informática topic in `PlanEstudio.txt` (e.g., digital literacy, productivity tools).

## Handoff Notes

When this template is used:

* `curriculum-decomposer` chunks source material into exactly 9 lessons matching this structure instead of applying its generic 3-5 lesson mini-project rule.
* `autung-psychopedagogy-designer` maps its Milestones to Clases 1-6 and its Driving Question to Clase 1.

---

## Handoff Package

1. Write `output/curriculum-map.md` in Spanish using the Curriculum Blueprint format above. Within each unit, list the lessons in final teaching order with two-digit numbers starting at 01 for the momento. Link each number to its source chunk, objective, prerequisites and assessment. Retain the competencies, project roadmap, technologies and assigned Informática track where applicable. Use the [checkpoint guide](references/checkpoints.md) to map one evaluation checkpoint after each pair of numbered lessons (02, 04, 06, and so on). Allocate its time within the second lesson.
   - For robotics and electronics projects that combine hardware and software, mark each circuit, programming and integration activity in its numbered lesson. Specify the minutes, prerequisites, resources, objective and evidence. With supplied code, plan hands-on circuit assembly and inspection using confirmed connections, adapting to any preassembled setup. With a supplied circuit, plan design, implementation and testing of a student program in the agreed environment. If both are supplied, use the relevant code and circuit together. A useful integration check matches a documented connection to the relevant code or block and states what students should observe for a given input or command. Fit the work into the agreed session count and duration, including checkpoints, and follow any narrower scope requested.
2. Use the completed map and [the planning guide](references/planning-html.md) to generate the HTML artifacts in Spanish. Check each artifact against the map and the approved teaching brief.
   - **Primaria:** Write `output/curriculum-plan.html` with the [Primaria planning template](assets/templates/primary-curriculum-plan-template.html). Include the motivating question, integrative challenge, achievement indicators, usable evaluation instruments, and four-level rubrics. Also write `output/pedagogical-objectives.html` with the [objectives template](assets/templates/pedagogical-objectives-template.html), covering the objectives, challenge, teaching progression, evidence, and teacher reminder.
   - **Bachillerato, Media General, and Secundaria:** Write `output/curriculum-plan.html` with the [institutional planning template](assets/templates/curriculum-plan-template.html). Include the five-column matrix and the detailed course plan with usable evaluation instruments and four-level rubrics.
3. Once the map and the applicable HTML artifacts are complete, write one full Spanish Markdown lesson per planned number, in order, at `output/drafts/lesson-NN.md`. Use these nine headings exactly once, in order. The prefixes 1–5 are part of the Markdown heading text.

   1. `Antes de clase (videos)`
   2. `Objetivos`
   3. `Materiales`
   4. `1. Conexión con el mundo real`
   5. `2. Introducción técnica`
   6. `3. Exploración guiada`
   7. `4. Desafío práctico`
   8. `5. Cierre y reflexión`
   9. `Observación docente`

   Write directly to the learner. Integrate timing and optional support within the relevant activity. Use lower heading levels for any subsection.
   - **Antes de clase (videos).** Include a short written explanation and a preparation question. When a video is supplied, explain what to look for and include the details needed to prepare without watching it. When no video is supplied, keep the labeled space and provide the complete written preparation.
   - **Objetivos and Materiales.** State what the learner will be able to do and list the required materials, accessible resources and confirmed software or hardware setup.
   - **Sections 1–3.** Start with a real situation. Define new terms when they first appear and explain what the concept does and why it matters. Walk through a worked example, then give numbered instructions the learner can reproduce. For supplied code or blocks, explain the important lines or actions in Spanish outside the original snippet. Describe what success looks like.
   - **Section 4.** Give the task, the expected evidence or product, and observable success criteria. Make essential steps usable without a live demonstration or permission to continue. Write the three graduated hints for the main challenge. Include a frequent-errors guide in section 3 or 4 of every lesson. Follow the [autonomous support guide](references/autonomous-supports.md) for both.
   - **Section 5.** Summarize what was learned, invite reflection based on evidence, and offer a model answer with reasoning, a short checklist or a rubric to compare with the learner's result.
   - **Observación docente.** Keep this heading and provide the checklist in terms learners can use to check their own evidence. An observer can use the same indicators if present.

   Resolve essential missing facts with the coordinator during authoring. Use confirmed connections and operating values. Check any runnable example against the agreed programming environment and expected behavior. When a specific hands-on action requires adult supervision, state the condition at that action and provide a safe independent activity that practices the same objective.
4. For each diagram-based task, include the figure or its verified connection details near the task. Cite the exact page and figure and provide enough information on the page if students do not have the source document. Work through a relevant labeled connection, then give a concrete task, what to record or show, and how to check it against the source. Use the actual BOM quantities, values and units relevant to the activity when supplied. For mixed inputs, connect the hardware example to its verified block stack or Python lines. Keep supplied Python text, indentation, identifiers and comments intact. Preserve block labels, inputs, order, nesting and supplied visuals. For programming taught from a circuit, specify the inputs, outputs, expected behavior, steps for learners to write the program, and how to check its result. Label a new worked example as instructional material. Confirm any required API, block mapping or operating value before asking learners to run it. When a prerequisite is unresolved, teach the confirmed portion through an algorithm or pseudocode exercise and mark the dependent implementation or test as pending. Write the worked example, timed practice and assessment in full.
5. Write one Spanish evaluation draft per completed pair at `output/checkpoints/checkpoint-NN.md` using the [checkpoint guide](references/checkpoints.md). In «5. Cierre y reflexión» of the second lesson, name the checkpoint and link to its draft with the time budgeted in the plan. Pass the map, numbered lessons and checkpoint drafts to `autung-html`. All paths above refer to the current momento's output folder; for a multi-momento run, keep each set together.
