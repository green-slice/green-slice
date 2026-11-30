English | [简体中文](README.zh-CN.md)

# green-slice (small-step acceptance)

[![CI](https://github.com/green-slice/green-slice/actions/workflows/ci.yml/badge.svg)](https://github.com/green-slice/green-slice/actions/workflows/ci.yml)

A short methodology for programmers building projects with Cursor, plus an installable Skill and Cursor plugin.

The problem it tackles is not "make the model write more code" — it is reducing rework: advance one small step at a time, and every step must be verified with test and check commands that actually exist in the project. The Skill and rules keep the model working at this cadence; the Cursor plugin calls the same command-line tool over MCP to verify; an optional Git hook adds one more gate before commits. Every entry point shares one CLI, and there is exactly one receipt format. This project does not provide dedicated integrations for Claude Code or Codex.

Everything runs locally by default, scoped to the current repository; your code is never uploaded. A single developer on an ordinary laptop can build and use it.

## Why

When most programmers use AI, their time does not go into typing code — it goes into these things:

- Repeatedly insisting "don't touch files outside the scope" and "use our project's own test commands"
- Watching the model change a dozen places at once, drift off course, and then rolling back the whole batch
- The model declaring victory without running tests, or inventing scripts that don't exist in the repository
- After a failure, piling new changes on top instead of fixing the current step

Reminders in a chat are easy to forget. green-slice turns "small-step acceptance" into an installable, repeatable, machine-checkable process. A model can ignore a paragraph of prompting, but it should not be able to bypass the verification command, the receipt, and the optional Git hook.

## What it is not

- Not another "let me explain how this repository runs and which files to read first" assistant — you can already ask an AI to do that.
- Not a full-blown agent framework, and not a replacement for general skill packs like [obra/superpowers](https://github.com/obra/superpowers). It does exactly one thing, rigorously: slice, then verify.
- Not a cloud service. No accounts, and it does not collect your project code.
- Not a code generator that changes business logic on its own. It only constrains the cadence, discovers which commands to run, and issues a receipt after running them.

## The methodology: small-step acceptance

The core is one sentence: **do one small step at a time; a step is not done until it is verified.**

### The work loop

1. **State the outcome of this step.** Exactly one intent a user can understand, e.g. "add rate limiting to the login endpoint" — not "and refactor the whole auth module while we're at it".
2. **Write a plan of at most three lines.** Which existing code you'll read, which files you may change, which kind of check you'll run. A plan is not a long design document.
3. **Read before writing.** Look at the repository's existing implementation, scripts, and tests first. Never invent commands that are not in `package.json` or the Makefile.
4. **Change only the files this step needs.** Problems found outside the scope get written down and left for a later step — no drive-by fixes.
5. **Verify with the project's real commands.** green-slice detects them from manifest files; the model must not make one up on the spot.
6. **Done means passed.** Issue a receipt: which files changed, what ran, and the outcome.
7. **On failure, stay on this step.** Fix only the current step with the logs in hand; widening the scope is not allowed. On timeout or when no usable tests exist, the receipt is marked `unverified` — it must never masquerade as a pass.

### What counts as "one small step"

A small step must satisfy all of:

- A single intent, expressible in one plain sentence
- A focused change — usually a few related files, not a sweep across the whole repository
- A way to verify: at least the relevant tests, a type check, or an existing check script can run. If none exists at all, the receipt must say `unverified` rather than skipping the item

These do not belong in the same small step: refactoring plus a new feature; changing an API plus reformatting unrelated docs; fixing a bug and "also" upgrading dependencies.

### What counts as "done"

Only two outcomes may end a small step:

- The receipt result is `pass`: every detected verification command exited successfully
- The receipt result is `unverified`, and the user has been clearly told why (e.g. no test command, command timeout, language not yet supported)

When the result is `fail`, the step is not done.

## Installation

Requires Go 1.22 or newer. Install the latest release with:

```bash
go install github.com/green-slice/green-slice/cmd/green-slice@latest
```

The binary lands in `$(go env GOPATH)/bin` (or `GOBIN` if set); put that directory on your `PATH`.

To build from a checkout instead, run from the root of this repository:

```bash
go build -o green-slice ./cmd/green-slice
```

Put the resulting `green-slice` on your `PATH` so later commands can call it directly. No prebuilt binaries are shipped; both paths compile locally.

Platform support: macOS and Linux. Windows is not supported yet (process-group timeouts rely on Unix syscalls). User-facing CLI, hook, MCP, Skill, and Cursor rule text is English. Chinese docs and week journals stay Chinese. [#20](https://github.com/green-slice/green-slice/issues/20) covered this work.

Three runnable examples live in [docs/examples.md](docs/examples.md). Common questions — command detection, reading a `fail` receipt on environmental test failures, `--files` narrowing limits, `.venv` dirty-path noise, and hook rejections — are collected in [docs/troubleshooting.md](docs/troubleshooting.md).

## A one-to-two-minute tour

Without green-slice, running `npm test` in `testdata/node-fail` fails. The conversation can still say "done" while the tests are red — nothing stops that sentence.

With green-slice, run from the repository root:

```bash
./green-slice --cwd testdata/node-fail verify --slice "Confirm a failure gets blocked"
```

The receipt result is `fail` and the command exits with code 1. The step is not done. The next move is to fix only this small step and run `verify` again.

A `pass` receipt from the same flow on a real repository, plus a hook rejecting a commit after the verified file content changed, are documented in [docs/week-3.md](docs/week-3.md) (Chinese), section "在 Click 上跑通" (running the loop on Click).

## Daily usage

In a project where green-slice is already installed, the typical flow is:

1. You ask for a concrete change in Cursor.
2. The model follows the Skill: plan one small step, then start editing.
3. Before finishing, it must run `green-slice verify` through the plugin's MCP tool (you can also run the command yourself at the project root).
4. You see a receipt. On pass, move to the next step or commit yourself; on fail, fix only this step.
5. Optionally enable the Git hook: it refuses commits before a `pass`, so "unverified work" cannot slip in.

The first time you use it in a repository, run at the project root:

```bash
green-slice detect
```

It prints the detected package manager, test command, and check command, and writes a local config (`.green-slice.yml` by default). When the detection is wrong, you edit that config — not the model's prompt. `verify` only runs commands allowed by the config; it never invents new ones.

## System structure

Two everyday entry points, one engine.

```text
Cursor plugin (Skill + rules + MCP)     Optional Git hook (pre-commit)
                 \                       /
                  \                     /
                    Core CLI: green-slice
               detect / verify / receipt
                            |
                 Receipt JSON (single format)
```

### The core CLI

This is the part week one had to deliver, and every other entry point depends on it. The model, the plugin, and the Git hook never run tests themselves — they all call the CLI. Subcommands:

| Command | Purpose |
| --- | --- |
| `green-slice detect` | Detect the repository's install and verification commands; create or update the config |
| `green-slice verify` | Run verification against the current workspace or given files; write a receipt |
| `green-slice receipt` | Print the most recent receipt |
| `green-slice init` | Install the optional Git hook and the local instructions the Cursor plugin needs |

`verify` supports:

- `--slice`: the one-sentence intent of this step; required. The receipt's `slice` must not be empty. For text starting with `-`, write `--slice=-text`. The space-separated form must not be followed by a value starting with `-`.
- `--files`: pick closer tests for specific files (narrow when possible; otherwise run the project's default tests). Separate multiple files with commas.
- `--lint`: also run the configured `lint` after `test`. Both commands go into the receipt; either non-zero exit makes `result` `fail`. Default verify still runs test only.
- `--timeout`: per-command timeout, 60 seconds by default, so a fanless laptop is not pegged for long. A global flag; it overrides `timeout_seconds` in the config.
- `--json`: print the receipt to stdout for the Git hook and MCP to read.
- `--allow-unverified`: exit with code `0` even when no usable tests exist or a command timed out. The receipt result stays `unverified`; it is never rewritten to `pass`.
- `--cwd`: repository directory, defaults to the current directory. Works on plain directories without git too.

`--cwd`, `--json`, and `--timeout` may appear before or after the subcommand, e.g. `green-slice --json verify --slice "…"`.

The implementation language is **Go** (module path `github.com/green-slice/green-slice`), shipped as a single executable so hooks can call it directly. No mixing in Rust. Language detection beyond Node and Python is deferred past the first version.

### Exit codes

The hook and MCP depend on these exit codes; the first version must not rename them or change their meaning.

| Exit code | Meaning |
| --- | --- |
| `0` | The command itself succeeded: `verify` got `pass`, or `unverified` with `--allow-unverified` |
| `1` | Verification `fail` (some command exited non-zero) |
| `2` | Usage error, internal error, or `unverified` without `--allow-unverified` |

`green-slice init` writes a fallback rule `.cursor/rules/green-slice.mdc` and, inside a git repository, asks whether to install pre-commit. `--yes` installs directly; `--no-hook` only writes the rule. It does not copy the Cursor plugin; Cursor loads the plugin from this repository's `cursor-plugin/`. Without the hook, the fallback rule can be ignored. Run `init` before `verify`: the rule file is a new uncommitted change, and verifying before installing would let the receipt go stale when the path set changes, forcing another verification.

### Configuration

Detection results are written to `.green-slice.yml` at the repository root. Hand-written `test` and `lint` always win. `detect` does not overwrite these two by default; only `--force` rebuilds `test`, `lint`, and `detected` from detection. Hand-written `narrow` is never invented by `detect` and is kept even with `--force`. `timeout_seconds`, `allow_install`, and `allow_full_build` are usage policies and survive re-detection.

```yaml
test: npm test
lint: npm run lint
# Optional. Used only with verify --files. {files} becomes the quoted file list.
# narrow: "node scripts/test.mjs {files}"
timeout_seconds: 60
allow_install: false
allow_full_build: false
detected:
  language: node          # node | python | unknown
  package_manager: npm    # npm | pnpm | yarn | bun | uv | poetry | pip | unknown
  test_candidates: []
  lint_candidates: []
```

`verify` runs `test` by default (or the `narrow` template when `--files` is set and `narrow` contains `{files}`). Pass `--lint` to also run the configured `lint` after test; both commands are listed in the receipt, and the result is `fail` if either exits non-zero. Without `--lint`, a note reminds you that lint is available. When `allow_install: true`, verify may run the package manager's install first if dependencies look missing (`node_modules` absent, or no local Python venv for poetry/uv); when `allow_full_build: true`, it may run the Node `build` script before test. Both actions are recorded in `commands` and `notes`. Defaults stay false — no network install or full build. The test command actually executed is `test`; only when it is absent does the detected default candidate apply. Makefile `test` / `check` / `lint` targets become the default only when the language's own scripts are missing.

The receipt is written to `.green-slice/receipt.json`. Truncated command output goes to `.green-slice/logs/`, not into the receipt. Both paths stay local; the root `.gitignore` already ignores `.green-slice/`.

### The Skill

The Skill teaches the model when to engage, how to write the three-line plan, when `verify` is mandatory, and how to narrow scope after a failure. It cannot replace verification. Without the Git hook or MCP the Skill is still useful, but the constraints are weaker — the documentation must say so plainly.

See [`skills/green-slice/SKILL.md`](skills/green-slice/SKILL.md) (Chinese).

### The Cursor plugin

Published in the official [cursor/plugins](https://github.com/cursor/plugins) layout: the directory contains `.cursor-plugin/plugin.json`, plus `skills/` and `rules/`. When needed, add `mcp.json` to expose `detect`, `verify`, and `receipt` to the Agent over MCP. The official `create-plugin` can scaffold it.

The capability boundary must be stated clearly: Cursor's official plugin system today is mainly Skills, rules, and MCP — not a published hook that can intercept "the Agent ending its turn". So inside Cursor, the constraint comes from "the rules require calling the MCP verification tool" plus the CLI itself; do not fabricate an undocumented Stop event. The model can still ignore rules; in the first version, the thing that truly blocks unverified changes before a commit is the optional Git hook.

This project targets Cursor. It does not provide dedicated hooks, plugins, or installers for Claude Code or Codex. The CLI itself can be used standalone in a terminal, but no adaptation is done for those tools.

### The optional Git hook

`pre-commit` calls `green-slice hook pre-commit`; it never runs tests itself. With no uncommitted changes in the workspace, it passes straight through. With uncommitted changes, it refuses the commit when the receipt is missing, stale, or its result is `fail`. Stale means: `git_head` differs from the current `HEAD`, the set of currently changed file paths differs from the receipt's `files_changed`, or the workspace content of those files differs from the receipt's `content_hash`. When neither side has a commit yet, both `git_head` values are null and that is not stale. An old receipt without `content_hash` is also stale as long as uncommitted changes exist. A fresh `unverified` may be committed. This is the last gate, independent of any particular AI tool. It is off by default and installed by `green-slice init` on confirmation. The install location comes from `git rev-parse --git-path hooks`. When `core.hooksPath` is set, the hook is written there — not into a `.git/hooks` that would never fire. Worktrees whose `.git` is a file likewise install into the directory git actually uses. Someone else's existing pre-commit is never overwritten. The hook embeds the absolute path of `green-slice` resolved at install time; only when resolution fails does it fall back to PATH, with a hint to add the command to PATH.

## Receipt format

The receipt is the single source of truth for the whole system. It is written both to `.green-slice/receipt.json` inside the project (add it to `.gitignore`) and to stdout. Fields:

```json
{
  "schema_version": 2,
  "slice": "Add rate limiting to the login endpoint",
  "repo_root": "/path/to/repo",
  "created_at": "2026-11-27T16:00:00+08:00",
  "git_head": "abc1234",
  "files_changed": [
    { "path": "src/auth/login.ts", "action": "modified" },
    { "path": "src/auth/login.test.ts", "action": "modified" }
  ],
  "content_hash": "0000000000000000000000000000000000000000000000000000000000000000",
  "commands": [
    {
      "cmd": "npm test -- src/auth/login.test.ts",
      "cwd": ".",
      "exit_code": 0,
      "duration_ms": 4200,
      "timed_out": false
    }
  ],
  "result": "pass",
  "unverified_reason": null,
  "notes": []
}
```

`result` allows exactly three values: `pass`, `fail`, `unverified`.

`unverified_reason` uses fixed values, e.g.: `no_test_command`, `timeout`, `language_unsupported`, `detect_failed`, `user_skipped`.

The full JSON Schema is at [`schemas/receipt.schema.json`](schemas/receipt.schema.json). Once the fields are settled, the first version must not rename them casually; extensions bump `schema_version`.

## Command detection rules

Detection must be predictable, its results written to `.green-slice.yml`, and human overrides allowed. The first version covers Node and Python only.

**Shared rules**

- Read only files already in the repository; never access the network to "guess" the ecosystem.
- When several commands are found, write them all into the candidate list, pick the narrower and more common one by default, and list the rest in `detect` output.
- `test` and `lint` hard-coded by the user in the config always beat auto-detection.
- Never run installs or full builds unless the config explicitly sets `allow_install: true` or `allow_full_build: true`. When those stay false (the default), missing dependencies are only noted; the user or the model runs install/build by hand.

**Node**

- Determine the package manager from `package-lock.json`, `pnpm-lock.yaml`, `yarn.lock`, `bun.lock` / `bun.lockb`; if none exists, record unknown — do not invent one.
- Read `scripts` from `package.json`. Test command priority: `test`, `test:unit`, `test:ci`. Check command priority: `lint`, `typecheck`, `types`.
- If the repository declares jest or vitest and the matching executable already exists in `node_modules/.bin/`, `verify --files` may switch to that local command. Without the executable, no narrowing happens, and `npx` is never used to install from the network. A hand-written `narrow` template with `{files}` wins over these rules (including a hand-written `test`). When the hand-written `test` differs from the detected default and there is no usable `narrow`, `--files` does not replace it. When the command is exactly `pytest`, or its last path segment is `pytest` (e.g. `.venv/bin/pytest`), file paths are simply appended. When unsure, fall back to the default `test`.
- Never use globally installed test runners the repository does not declare.
- Verification commands are split on whitespace and quotes and executed directly, without a shell. `&&`, pipes, environment-variable prefixes, and globs are not supported. When you need those, put them in the repository's own script and point `test` at that script.

**Python**

- Read `pyproject.toml`, `pytest.ini`, `setup.cfg`, `tox.ini`.
- If pytest appears in config or dependencies, default to `pytest`. When an executable `.venv/bin/pytest` or `venv/bin/pytest` already exists, use that local file — do not switch to `uv run` or `poetry run`, which would install dependencies. Without a local file, still write `pytest` and note that no install was performed. Only Unix `bin/pytest` is recognized, not Windows virtualenv `Scripts\pytest.exe`. `verify --files` appends file paths to `pytest` and to those two local paths.
- If `pyproject.toml` scripts or the Makefile already define `test` / `lint` / `check`, prefer the project's own entry points.
- `uv.lock`, `poetry.lock`, and `Pipfile.lock` are recognized to note the environment in the receipt. `poetry install` / `uv sync` run during verify only when `allow_install: true` and no local `.venv`/`venv` is present.

**Makefile (may supplement either language)**

- Existing `test`, `check`, `lint` targets become candidates. The Makefile becomes the default only when Node / Python's own scripts are missing.

When detection fails, `verify` results in `unverified` with reason `detect_failed` or `no_test_command` — never `pass`.

## Failure, timeouts, and machine limits

Built for solo development on fanless machines like a MacBook Air: "finishes" comes before "covers everything".

- Per-command timeout defaults to 60 seconds. A timeout is recorded as `unverified` (`timeout`) and the child processes are killed — one verification must not keep the fan spinning.
- No full builds, Docker image builds, or whole-repo compilation unless the user sets `allow_full_build: true`. When that is true and `package.json` has a `build` script, verify runs the package-manager build before test and records it in the receipt.
- Stdout and stderr are truncated into sidecar logs; the receipt itself keeps only the command, exit code, and duration, so files don't balloon.
- Git hook and MCP calls must both set timeouts, and failure messages must name the exact command and its exit code.

## Privacy and security

- Offline by default. Apart from the user installing the CLI or updating the plugin, running `detect` / `verify` sends no code, paths, or receipts anywhere.
- Only files relevant to detection and verification in the current repository are read, plus git workspace status. No browsers, mail, chats, or photo libraries.
- Receipts stay local. `.green-slice/` should be git-ignored by default so machine-specific absolute paths are never committed.
- Secrets and `.env` contents are never written into receipts.
- Detected "install" or "publish" scripts are never executed unless the matching allow_* policy is true. The verification command whitelist is the config, plus the gated install/build steps above.

## First-version scope

In scope:

- Core CLI: `detect`, `verify`, `receipt`, `init`
- Receipt schema and examples
- The Skill (`SKILL.md`)
- Cursor plugin packaging: Skill, rules, MCP calling the CLI
- Optional `pre-commit`
- Command detection for Node and Python
- Documentation and a "with it / without it" demo

Explicitly cut from the first version:

- Cloud services, accounts, telemetry, or sending code to a remote model for verification
- Auto-splitting commits, auto-changing business code, auto-writing tests (it may hint "tests are missing", but it must not invent a test system for the project)
- Assuming an unpublished "intercept the Agent's finish" API exists in Cursor
- Dedicated hooks, plugins, or installers for Claude Code or Codex
- Enabling a local LLM by default. An optional local model for short step titles can come later; in the first version the user or the chat model supplies the one-sentence description
- Languages beyond Node and Python (Rust, Go, etc. come later; the detection interface keeps an extension point)
- A timeout-free replacement for full CI

## Suggested repository layout

```text
green-slice/
├── README.md
├── LICENSE
├── schemas/
│   └── receipt.schema.json
├── skills/
│   └── green-slice/
│       └── SKILL.md
├── docs/
│   └── week-1.md
├── cmd/                      # CLI entry point (adjust to the chosen language)
├── hooks/
│   └── pre-commit
├── cursor-plugin/
│   ├── .cursor-plugin/
│   │   └── plugin.json
│   ├── skills/
│   ├── rules/
│   └── mcp.json
├── testdata/                 # Fake Node / Python repositories for detection and verification self-tests
└── .green-slice.yml.example
```

## The four-week plan

**Week 1: the engine and the write-up.** Settle the methodology document and receipt format; deliver the CLI's `detect` / `verify` / `receipt`; self-test against several fake repositories. Details in [docs/week-1.md](docs/week-1.md) (Chinese).

**Week 2: into the everyday tools.** First fix the issues from re-test issue [#2](https://github.com/green-slice/green-slice/issues/2) that would break hand-written-command priority and the offline promise, then deliver `init`, the optional Git hook, and the Cursor plugin (Skill, rules, MCP). Details in [docs/week-2.md](docs/week-2.md) (Chinese).

**Week 3: polish on real projects.** First add the content hash, closing the hole where editing the same file after verification could still be committed — see [docs/week-3.md](docs/week-3.md) (Chinese). The rest is running against your own real Node / Python repositories, specifically handling wrong command detection, failed single-file test narrowing, timeouts, and Git hook false blocks or misses, and improving the quality of failure explanations.

**Week 4: make it installable for others.** Publish the installation path (source build or prebuilt binaries), the comparison demo in the README, and at least three public examples. The demo should be watchable in one to two minutes: without verification the model says "done" early; with green-slice it stops and runs the tests. Details in [docs/week-4.md](docs/week-4.md) (Chinese).

## How to tell it actually helped

Do not measure by "lines of code generated". For the first version, these signals say whether it is useful:

- The model less often changes wide swaths of files unrelated to the current intent
- "Claimed done while the tests are actually red" happens noticeably less
- After a failure, the next round fixes the same small step instead of opening a new feature
- The user rarely has to type "please run the tests before finishing" anymore

From week three on, keep several receipts and short notes from your own projects as demo material — not effects fabricated after the fact.

## License

green-slice is released under the [MIT License](LICENSE), consistent with common Cursor plugins and command-line tools.