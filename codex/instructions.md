# Codex Operating Instructions

Use this project as an instruction-driven development workspace.

## Default Behavior

- Start from `ideas/` when the user provides a raw idea.
- Create structured analysis in `analysis/` before creating tasks.
- Create implementation tasks in `tasks/ready/` only after analysis is clear.
- Implement only tasks from `tasks/ready/`.
- Record completed work in `implementation/` when the change is substantial.
- Review completed work against task acceptance criteria.
- Run QA after review and record results in `qa/`.

## Do Not Skip

- Do not implement directly from a raw idea unless the user explicitly overrides the workflow.
- Do not hide assumptions.
- Do not create broad tasks that mix unrelated work.
- Do not mark work complete without verification notes.
- Do not skip QA for implemented tasks.

## Escalation

If implementation reveals missing requirements, stop implementation planning and update the analysis first.
