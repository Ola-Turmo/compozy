package prompt

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/compozy/compozy/internal/core/model"
)

type WorkflowMemoryContext struct {
	Directory               string
	WorkflowPath            string
	TaskPath                string
	WorkflowNeedsCompaction bool
	TaskNeedsCompaction     bool
}

func buildPRDTaskPrompt(task model.IssueEntry, autoCommit bool, memory *WorkflowMemoryContext) string {
	taskData, err := ParseTaskFile(task.Content)
	if err != nil {
		taskData = model.TaskEntry{Content: task.Content, Status: "UNCONFIRMED"}
	}
	prdDir := filepath.Dir(task.AbsPath)
	tasksFile := filepath.Join(prdDir, "_tasks.md")

	sections := []string{
		fmt.Sprintf("# Implementation Task: %s", task.Name),
		buildTaskContextSection(taskData),
		buildPRDRequiredSkillsSection(),
		buildPRDExecutionRulesSection(prdDir, autoCommit),
		buildPRDToolDisciplineSection(),
		buildWorkflowMemorySection(memory),
		fmt.Sprintf("## Task Specification\n\n%s", task.Content),
		buildTaskFilesSection(task.AbsPath, tasksFile, prdDir, autoCommit),
	}
	return strings.Join(sections, "\n\n")
}

func buildTaskContextSection(taskData model.TaskEntry) string {
	var sb strings.Builder
	sb.WriteString("## Task Context\n\n")
	fmt.Fprintf(&sb, "- **Title**: %s\n", taskData.Title)
	fmt.Fprintf(&sb, "- **Type**: %s\n", taskData.TaskType)
	fmt.Fprintf(&sb, "- **Complexity**: %s\n", taskData.Complexity)
	if len(taskData.Dependencies) > 0 {
		fmt.Fprintf(&sb, "- **Dependencies**: %s\n", strings.Join(taskData.Dependencies, ", "))
	}
	return sb.String()
}

func buildPRDRequiredSkillsSection() string {
	return `<required_skills>
- ` + "`cy-workflow-memory`" + `: required when workflow memory paths are provided for this task
- ` + "`cy-execute-task`" + `: required end-to-end workflow for a PRD task
- ` + "`cy-final-verify`" + `: required before any completion claim or automatic commit
</required_skills>`
}

func buildPRDExecutionRulesSection(prdDir string, autoCommit bool) string {
	var sb strings.Builder
	sb.WriteString("<critical>\n")
	sb.WriteString(
		"- Use installed `cy-workflow-memory` before editing code when workflow memory paths are provided below.\n",
	)
	sb.WriteString("- Use installed `cy-execute-task` as the execution workflow for this task.\n")
	sb.WriteString(
		"- Read `AGENTS.md`, `CLAUDE.md`, and the PRD documents under `" + prdDir + "` before editing code.\n",
	)
	sb.WriteString(
		"- Treat the task specification below plus the supporting PRD documents, especially `_techspec.md` and `_tasks.md`, as the source of truth.\n",
	)
	sb.WriteString(
		"- Keep scope tight to this task and record meaningful follow-up work instead of expanding scope silently.\n",
	)
	sb.WriteString(
		"- Use installed `cy-final-verify` before any completion claim or automatic commit.\n",
	)
	sb.WriteString(
		"- Treat verification command exit codes and timeout signals as the source of truth. " +
			"A command that exits non-zero or times out means the task is not verified, even if later notes sound successful.\n",
	)
	sb.WriteString(
		"- Treat every `Required verification` block as an ordered checklist. " +
			"Run each listed command in sequence, and after one succeeds immediately continue to the next " +
			"until the list is exhausted or one command fails/times out.\n",
	)
	sb.WriteString(
		"- If any required verification command exits non-zero or times out, stop the sequence immediately. " +
			"Do not continue to later required verification commands in that pass.\n",
	)
	sb.WriteString(
		"- Do not reinterpret a failing required verification command as unrelated, acceptable, or already satisfied. " +
			"The recorded exit status wins.\n",
	)
	if autoCommit {
		sb.WriteString("- Automatic commits are enabled for this run, " +
			"but only after clean verification, self-review, and tracking updates.\n")
	} else {
		sb.WriteString("- Automatic commits are disabled for this run (`--auto-commit=false`).\n")
	}
	sb.WriteString("</critical>")
	return sb.String()
}

func buildPRDToolDisciplineSection() string {
	lines := []string{
		"## Tool Discipline",
		"",
		"- For ACP edit tools, obey the tool schema exactly. If the tool expects an `edits` array, " +
			"send a real array, not a JSON string.",
		"- When an edit entry requires `oldText` and `newText`, provide both. " +
			"Do not omit required fields.",
		"- Prefer small, targeted edits when the surrounding text is stable.",
		"- Do not assume shell state persists between Bash calls. Every shell invocation must " +
			"include its own `cd` or use absolute paths.",
		"- Prefer a full-file rewrite instead of brittle multi-edit exact-match patching " +
			"when the file is already in flux or the replacement block is large.",
		"- After any edit validation error or exact-text-match failure, re-read the file " +
			"before retrying. Do not blindly resend the same payload.",
		"- When editing repeated sections such as markdown lists, test suites, or repeated helpers, " +
			"anchor the edit with enough surrounding context to make the match unique.",
		"- If a repeated-section edit is still brittle after re-reading, rewrite the containing " +
			"section from the current file contents instead of forcing another exact-match patch.",
		"- Before inserting a new test or code block into an existing suite, re-read the closing " +
			"boundary and ensure the insertion stays inside the intended block.",
		"- After any large rewrite or shell-generated file change, immediately re-read the affected " +
			"slice and run the narrowest relevant syntax or type check before moving on.",
		"- If you need to inspect exact whitespace, quoting, or byte-level content before " +
			"another edit, use a read or shell inspection first and then regenerate the edit " +
			"from the current file state.",
		"- Treat shell quoting as part of the implementation surface. Before running a complex " +
			"inline shell or script command, simplify it or inspect it so escaping errors do not derail the task.",
	}
	return strings.Join(lines, "\n")
}

func buildWorkflowMemorySection(memory *WorkflowMemoryContext) string {
	if memory == nil {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("## Workflow Memory\n\n")
	fmt.Fprintf(&sb, "- Memory directory: `%s`\n", memory.Directory)
	fmt.Fprintf(&sb, "- Shared workflow memory: `%s`\n", memory.WorkflowPath)
	fmt.Fprintf(&sb, "- Current task memory: `%s`\n", memory.TaskPath)
	sb.WriteString("- Use installed `cy-workflow-memory` before editing code and before finishing the task.\n")
	sb.WriteString(
		"- Read both memory files before implementation. " +
			"Promote durable cross-task context only to shared workflow memory.\n",
	)
	sb.WriteString(
		"- Treat workflow memory as advisory context, not fresh proof. " +
			"If any memory entry conflicts with the repository, task specification, or command output you just ran, " +
			"trust the repository and fresh command output, then correct the memory file.\n",
	)
	sb.WriteString(
		"- Never treat prior verification notes in workflow memory as current verification evidence. " +
			"Re-run the required verification commands yourself on the current tree before claiming success.\n",
	)
	sb.WriteString(
		"- Keep task-local decisions, learnings, touched surfaces, and corrections in the current task memory file.\n",
	)
	if memory.WorkflowNeedsCompaction || memory.TaskNeedsCompaction {
		sb.WriteString("- Compact the flagged memory files before proceeding with implementation.\n")
		if memory.WorkflowNeedsCompaction {
			fmt.Fprintf(&sb, "- Shared workflow memory is over its soft limit: `%s`\n", memory.WorkflowPath)
		}
		if memory.TaskNeedsCompaction {
			fmt.Fprintf(&sb, "- Current task memory is over its soft limit: `%s`\n", memory.TaskPath)
		}
	}
	return sb.String()
}

func buildPRDSystemPromptAddendum(memory *WorkflowMemoryContext) string {
	if memory == nil {
		return ""
	}

	lines := []string{
		"<workflow_memory>",
		"You MUST use installed `cy-workflow-memory` for this PRD task.",
		"Read the workflow memory files before editing code:",
		"- shared workflow memory: `" + memory.WorkflowPath + "`",
		"- current task memory: `" + memory.TaskPath + "`",
		"Treat workflow memory as advisory context, not fresh proof. " +
			"If it conflicts with the repository, task spec, or fresh command output, correct the memory.",
		"Never treat prior verification notes in workflow memory as current verification evidence. " +
			"Re-run the required verification commands yourself on the current tree before claiming success.",
		"Update task memory when objectives, decisions, learnings, touched surfaces, or corrections change.",
		"Promote only durable cross-task context into shared workflow memory.",
	}
	if memory.WorkflowNeedsCompaction || memory.TaskNeedsCompaction {
		lines = append(lines, "Compact every flagged memory file before proceeding with implementation.")
		if memory.WorkflowNeedsCompaction {
			lines = append(lines, "- compact shared workflow memory first")
		}
		if memory.TaskNeedsCompaction {
			lines = append(lines, "- compact current task memory first")
		}
	}
	lines = append(lines, "</workflow_memory>")
	return strings.Join(lines, "\n")
}

func buildTaskFilesSection(taskAbsPath, tasksFile, prdDir string, autoCommit bool) string {
	var sb strings.Builder
	sb.WriteString("## Task Files\n\n")
	fmt.Fprintf(&sb, "- PRD directory: `%s`\n", prdDir)
	fmt.Fprintf(&sb, "- Task file: `%s`\n", taskAbsPath)
	fmt.Fprintf(&sb, "- Master tasks file: `%s`\n", tasksFile)
	sb.WriteString("- Use these exact paths when `cy-execute-task` updates task tracking.\n")
	sb.WriteString(
		"- Execute every explicit `Validation`, `Test Plan`, or `Testing` item from the task and supporting PRD docs.\n",
	)
	sb.WriteString("- Update task checkboxes and task status only after " +
		"implementation, verification evidence, and self-review are complete.\n")
	sb.WriteString("- If any required verification command fails or times out, do not mark the task complete, " +
		"do not update memory as passing, and do not commit or push.\n")
	sb.WriteString("- A partial prefix of the required verification list is still incomplete verification. " +
		"Do not stop after only the first passing commands.\n")
	sb.WriteString("- Update the master tasks file only when the current task is actually complete.\n")
	sb.WriteString(
		"- Keep tracking-only files out of automatic commits unless the repository explicitly requires them to be staged.\n",
	)
	if autoCommit {
		sb.WriteString("- Create one local commit after clean verification, " +
			"self-review, and tracking updates. Do not push automatically.\n")
	} else {
		sb.WriteString("- Do not create an automatic commit for this run. Leave the diff ready for manual review.\n")
	}
	sb.WriteString("- If the task specification separately requires a push, only push after the latest required " +
		"verification commands succeed on the current tree without timeouts.\n")
	return sb.String()
}
