---
name: autung-curriculum-planner
description: >
  Use this skill whenever the user wants to design a robotics, programming,
  artificial intelligence, maker, STEM or STEAM curriculum over multiple weeks,
  months, terms, semesters, or academic years. Use for scope and sequence,
  yearly planning, curriculum mapping, academic roadmaps, learning pathways,
  competency progression, unit planning, educational programs, robotics clubs,
  extracurricular programs, technology courses, or school-wide STEM initiatives.
  This skill creates curriculum maps and, in the Autung lesson pipeline, writes
  the complete Markdown lessons that follow the map.
---

# Curriculum Planner

## Purpose

Design the long-term educational roadmap.

For standalone curriculum planning, use the requested scope and the Curriculum Blueprint format below. For a primaria or bachillerato pipeline run, finalize the map and assessments for the momento, then author its lessons. Preescolar momentos use `preescolar-ui` in place of Steps 1–4.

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

In the pipeline map, identify each assessment by lesson number under the applicable Assessment Strategy heading. Write the concrete prompt the learner will perform, the evidence they will show or submit, and the observable criteria used to judge it. For example: «Con el programa dado, predice qué mostrará la pantalla para dos entradas y compruébalo. Entrega tus predicciones y resultados. En cada caso, señala qué condición explica la salida». Adapt the task to the actual source and learner profile.
### Formative checkpoint after every pair

For each numbered primaria/bachillerato momento, count planned lessons from 01. At the end of each completed pair, add a formative checkpoint inside the second lesson of that pair (02, 04, 06, ...). It covers key objectives taught in the preceding two classes. Keep it within that lesson's existing period; do not add a class or a separate lesson deliverable. A sequence shorter than two lessons has no checkpoint; an unpaired final lesson has none unless the approved plan calls for a separate final assessment.

Include one learner-facing task, allocated minutes, expected evidence, observable success criteria, and a teacher follow-up or reteach decision if criteria are not met. Record it in the even-numbered lesson's `Assessment Strategy` entry in `curriculum-map.md` and as a distinct Spanish `Punto de control` section in that lesson's draft. Do not apply this numbered-lesson rule to the Preescolar cuento/station branch unless requested.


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
Checkpoint placements for this nine-class block: inside Classes 2, 4, 6, and 8, each covering the preceding pair. These checks use the existing class period and do not add sessions.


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

1. Write `output/curriculum-map.md` in Spanish using the Curriculum Blueprint format above. Within each unit, list lessons in final teaching order with two-digit numbers starting at 01 for the momento. Link each number to its source chunk, objective, prerequisites and assessment. For every even-numbered lesson (02, 04, 06, ...), map the checkpoint for that lesson and the preceding class, including the task, time, evidence, and success criteria. Retain the competencies, project roadmap, technologies and assigned Informática track where applicable.
2. Once the map is complete, write one full Spanish Markdown lesson per planned number, in order, at `output/drafts/lesson-NN.md`. Use these exact canonical Spanish section headings, in this order, and do not rename or replace them with narrative titles: `Antes de clase` (only when pre-class work is planned), `¿Qué vas a lograr?`, `Materiales`, `1. Conexión con el Mundo Real`, `2. Introducción Técnica`, `3. Exploración Guiada`, `4. Desafío Práctico`, `Punto de control` (only in even-numbered lessons 02, 04, 06, ...), `¡Lo lograste!`, and `Lista de Verificación para el Docente`. Write directly to the learner: give the objective, prerequisites and materials, explain the concept, work through the source example, guide practice and close with reflection. Include the mapped learner task, its success criteria and expected evidence, plus aligned teacher checklist indicators. In each even-numbered lesson, keep the `Punto de control` section within the planned period, not as an extra class. Carry through the blueprint's supports and any planned `Antes de clase` activity with video placeholder and preparation material.
3. For each diagram-based task, direct learners to the exact page and figure. Work through a relevant labeled connection, then give a concrete task, what to record or show, and how to check it against the source. Use the actual BOM quantities, values and units relevant to the activity when supplied. For mixed inputs, connect the hardware example to its verified block stack or Python lines. Keep Python text, indentation, identifiers and comments intact. Preserve block labels, inputs, order, nesting and supplied visuals. A document-only lesson needs no invented program. Write the worked example, timed practice and assessment in full; a list of topics or instructions for a future author is an incomplete draft.
4. Pass the numbered drafts and map to `autung-html`. All paths above refer to the current momento's output folder; for a multi-momento run, keep each set together.
