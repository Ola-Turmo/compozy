# Task Memory: task_01.md

Keep only task-local execution context here. Do not duplicate facts that are obvious from the repository, task file, PRD documents, or git history.

## Objective Snapshot

Create `ai-docs/pi-runtime-workflow.md` explaining Pi runtime configuration and usage commands via Compozy.

## Important Decisions

- Document written to `ai-docs/pi-runtime-workflow.md` (new file, new directory `ai-docs/`)
- Content covers: Pi default config (MiniMax M2.7, high reasoning), direct `pi` usage, `compozy exec --ide pi`, `compozy start --ide pi`, and skill locations in `.pi/skills/`

## Learnings

- `compozy` binary is not in PATH; must be run via `go run ./cmd/compozy`
- `.pi/settings.json` holds the Pi defaults, not `.pi/AGENTS.md`
- `pi` binary is at `/usr/bin/pi`
- Compozy skills for Pi live in `.pi/skills/` (not `.agents/skills/`)

## Files / Surfaces

- Created: `ai-docs/pi-runtime-workflow.md`

## Errors / Corrections

- None encountered.

## Ready for Next Run

- None — task is self-contained documentation.