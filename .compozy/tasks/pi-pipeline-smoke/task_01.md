---
status: completed
title: Document Pi runtime workflow
type: docs
complexity: low
dependencies: []
---

# Task 01: Document Pi runtime workflow

## Overview
Create a short repository guide that explains how Pi is configured for this workspace and how to use Pi through Compozy for ad hoc execution and workflow execution.

<critical>
- ALWAYS READ the PRD and TechSpec before starting
- KEEP SCOPE LIMITED to the documentation file requested here
- RUN THE PROJECT VERIFICATION GATE before claiming completion
</critical>

<requirements>
- MUST create `ai-docs/pi-runtime-workflow.md`
- MUST explain that Pi defaults to MiniMax M2.7 with high reasoning in this workspace
- MUST include the key commands for direct `pi`, `compozy exec --ide pi`, and `compozy start --ide pi`
- MUST mention that Compozy skills for Pi live in `.pi/skills`
- MUST avoid changing unrelated files unless needed for task tracking
</requirements>

## Deliverables
- `ai-docs/pi-runtime-workflow.md`

## Tests
- [x] `make verify` passes
- [x] `ai-docs/pi-runtime-workflow.md` exists with the expected command examples

## Success Criteria
- The document is present, clear, and accurate for this repository
- `make verify` passes after the documentation change