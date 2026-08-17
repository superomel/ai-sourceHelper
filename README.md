# Instruction-Driven Development Workspace

This workspace is organized for Codex-assisted development where ideas are analyzed before implementation begins.

## Workflow

1. Capture a raw idea in `ideas/`.
2. Analyze the idea into requirements, risks, assumptions, and acceptance criteria in `analysis/`.
3. Convert the analysis into small task files in `tasks/ready/`.
4. Implement only tasks that are in `tasks/ready/`.
5. Move completed tasks to `tasks/done/` and record review notes in `reviews/`.
6. Run QA after review and record results in `qa/`.

## Core Rule

Implementation should not start from a raw idea. Codex should first produce analysis, then implementation-ready tasks, and only then change project code.

## Local Codex Files

The planned hidden directories `.codex/` and `.agents/` exist in this environment but are mounted read-only. Their writable equivalents are:

- `codex/` for Codex instructions, workflows, prompts, and skill drafts.
- `agents/` for role-specific agent instructions.
