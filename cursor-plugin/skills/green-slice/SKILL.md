---
name: green-slice
description: Use small-step acceptance to move code changes in the current repository. When you are implementing a feature, fixing a bug, or editing the project from an AI suggestion, and this step needs code changes: write a plan of at most three lines, keep a single intent, and after the edits you must run green-slice verify (or the equivalent MCP tool). Only declare the step done on pass, or when it is clearly marked unverified; on failure, fix only this step and do not widen the scope.
---

# Small-step acceptance (green-slice)

Advance one intent at a time. Without acceptance, the step is not done. This Skill only sets the pace. The real test runner is the `green-slice` command (or the MCP tools from the plugin). Do not invent test scripts that do not exist in the repository.

## When to use

- The user wants to implement a feature, fix a defect, or have you edit files in a code repository
- You are about to edit, create, or delete project source

Do not force the full acceptance loop for pure Q&A, read-only explanation, or draft text unrelated to code behavior (unless the user asks to accept that too).

## Loop

1. Restate this step's intent in one sentence. If the user asked for several things at once, take only the first; list the rest as "next", and do not start them yet.
2. Write a plan of at most three lines: what you will read, what you might change, and how you will accept. Then start work.
3. Read existing implementations and project scripts first (such as `package.json`, `pyproject.toml`, Makefile), then write code.
4. Change only the files this step needs. Unrelated cleanup, refactors, and dependency upgrades wait for the next step.
5. Accept before you finish, in this order:
   1. Call green-slice's `verify` tool (when the environment provides it over MCP)
   2. Otherwise run `green-slice verify --json` at the project root
   3. If the CLI is not installed yet, tell the user clearly, and only with their agreement run a temporary check with a real test command already in the project; do not pretend a formal receipt was written
6. Decide from the receipt:
   - `pass`: you may declare this step done, and report the receipt points (files changed, commands run, result)
   - `fail`: do not declare done. Read the failure log, fix only this step, and `verify` again. Do not start a new feature on the side
   - `unverified`: tell the user why (no test command, timeout, language not supported yet, and so on), and let them decide whether to accept it, add tests, or run a heavier check by hand

## Do not

- Do not invent `npm run …`, `pytest` flags, or Makefile targets. Commands must come from detection or `.green-slice.yml`.
- Do not keep editing out-of-scope files after acceptance failed.
- Do not treat "I already thought this through locally, so it should pass" as acceptance. Without a receipt, do not say the tests passed.
- Do not spin empty retries just to get the hook to allow a commit. If the same place fails more than twice, stop, explain the blocker, and ask the user to decide.

## How strong is the constraint

When MCP is available, call the verify tool before you finish. Without MCP, run `green-slice verify --json` at the project root instead.
Without a Git hook, this rule can be ignored and the constraint is weaker: the model may still claim done without calling acceptance.
Do not assume Cursor has a Stop event that can block the end of a turn.

## Receipt

Trust only the receipt written by `green-slice verify`. When you report to the user, include at least the intent, the file list, the commands, and `result`. Do not rewrite what `result` means.
