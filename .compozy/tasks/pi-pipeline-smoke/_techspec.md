# Technical Specification: Pi Runtime Workflow Documentation

## Objective

Add a concise repository document that explains how to use Compozy with Pi in this workspace now that Pi is configured to default to MiniMax M2.7 with high reasoning.

## Scope

- Create one new markdown file at `ai-docs/pi-runtime-workflow.md`
- Explain the required setup already present in this workspace:
  - Pi global AGENTS contract
  - Pi global and project settings
  - Compozy skills installed into `.pi/skills`
- Document the recommended commands for:
  - direct Pi usage in the repository
  - `compozy exec --ide pi`
  - `compozy start --ide pi`
- Keep the document factual and short
- Do not change unrelated product behavior

## Validation

- Run `make verify`
- Confirm the new document path exists and is readable

