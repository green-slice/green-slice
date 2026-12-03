English | [简体中文](troubleshooting.zh-CN.md)

# Troubleshooting and FAQ

Practical notes distilled from running green-slice on real repositories (Click, itsdangerous, ohash, dsh-interpret). User-facing CLI, hook, MCP, Skill, and Cursor rule text is English. Chinese docs and week journals stay Chinese; journals quote the wording from the day they were run. [#20](https://github.com/green-slice/green-slice/issues/20) covered this work. For the method itself, see the [README](../README.md); for runnable examples, see [docs/examples.md](examples.md).

## Detection picked a command I did not expect

`detect` only reads what is already in the repository; it never installs anything.

- **Python.** If a runnable `.venv/bin/pytest` or `venv/bin/pytest` exists, `detect` uses that local file rather than `uv run` or `poetry run`, which could install dependencies. Without a local file it still writes `pytest` and notes that no install was performed. Only the Unix `bin/pytest` is recognized — not the Windows `Scripts\pytest.exe`.
- **Node.** `detect` reads the `test` script from `package.json`. A custom script such as `node scripts/test.mjs` is recorded as-is (`pnpm test` / `npm test`); green-slice does not guess a test runner inside it.
- **A hand-written command always wins.** If you set `test:` yourself in `.green-slice.yml`, `detect` keeps it unless you pass `--force`.

If detection looks wrong, edit `.green-slice.yml` directly. The receipt records the exact command that ran, so you can always see what was executed.

## The tests failed, but it looks like an environment problem

A `fail` receipt means the test command exited non-zero. That is not always a regression in your change — sometimes the environment is incomplete. Two real cases:

- **Click pager tests.** A full `pytest` run finished with 2604 passed and 24 failed, all in `tests/test_utils/test_echo_via_pager.py`. The failures come from the pager environment, not from detection or narrowing. green-slice was not changed because of them.
- **ohash missing `dist`.** A shallow clone has no build output. `src/hash.ts` imports from the package name `ohash/crypto`, which `package.json` maps to `./dist`, so `hash` and `serialize` tests fail with `Cannot find package 'ohash/crypto'`. After a local `pnpm build`, the same narrowed command passes. With `allow_full_build: true` in `.green-slice.yml`, verify runs the package-manager build before test and records it in the receipt — you no longer have to remember the hand build for that opt-in.

How to read this from the receipt:

- The failure detail is **not** in the receipt `notes`; it is in the test log at `.green-slice/logs/latest.log`. `notes` only carries detection/narrowing remarks.
- The receipt still reports `result: fail` and the command's real `exit_code`. green-slice does not soften an environmental failure into a pass — you decide whether to fix the environment (build, install a missing tool) and re-run `verify`, or treat it as a known environment limitation and record it.
- Narrowing with `--files` helps isolate whether the failure is in the file you touched or elsewhere in the suite.

## Install and build policies

`allow_install` and `allow_full_build` default to false. verify never invents a package manager. When `allow_install: true`:

- Node (`npm` / `pnpm` / `yarn` / `bun`): runs `{pm} install` only if `node_modules/` is missing.
- Python `poetry` / `uv`: runs `poetry install` or `uv sync` only if neither `.venv/` nor `venv/` exists.

When `allow_full_build: true` and `package.json` has a `build` script, verify runs `{pm} run build` (or `yarn build` / `bun run build`) before test. Both steps are listed in `commands` and noted. Schema stays at 2. Turning these on may use the network for installs — that is the point of the explicit opt-in.

## Running lint

By default `verify` still runs only `test`. When `.green-slice.yml` (or detection) has a `lint` command, the receipt notes that it is available. Pass `--lint` (or MCP `lint: true`) to run that command after test. Both commands appear in the receipt; if either exits non-zero, `result` is `fail`. With `--lint` but no lint command, verify exits 2 and writes no receipt — run `detect` or set `lint:` first. Schema stays at version 2: lint is another entry in the existing `commands` array.

## What `--files` narrowing actually supports

`verify --files <path>` tries to run only the relevant tests instead of the whole suite. It is deliberately conservative:

- **Configured `narrow` template** (highest priority): set `narrow:` in `.green-slice.yml` with a `{files}` placeholder, for example `narrow: node scripts/test.mjs {files}`. When `--files` is set, `{files}` becomes the space-separated, quoted file list. Note: `Narrowed with the configured narrow template.` `detect` never invents this key; `--force` keeps a handwritten `narrow`. Without `{files}`, the template is ignored and the rules below still apply.
- **pytest** (including `.venv/bin/pytest` / `venv/bin/pytest`): the file paths are appended to the command. Note: `Appended --files to pytest.`
- **jest / vitest**: when a local `node_modules/.bin/jest` or `node_modules/.bin/vitest` is executable, green-slice narrows to it. Note: `Narrowed to the local vitest binary from --files. Did not use npx.` The receipt records the **absolute** path to that binary; journals write it in relative form for readability.
- **Anything else falls back safely.** Without a `narrow` template, a custom Node test script (`node scripts/test.mjs`) cannot be reliably narrowed to one file, so green-slice keeps the default command and notes `Could not reliably narrow to one file. Fell back to the default test command.`

When narrowing is not possible, the full command still runs, so acceptance stays honest; you just do not get the speed-up.

## The receipt lists hundreds of `.venv/` files

`files_changed` covers every dirty path in the repository, including untracked files. If the target repository's `.gitignore` does not ignore `.venv/`, a freshly created virtual environment can add a thousand entries to the receipt (and to the content hash).

- This is correct behavior — untracked files are real changes — but noisy. See [#27](https://github.com/green-slice/green-slice/issues/27).
- **Python ≥ 3.13** writes a `.venv/.gitignore` containing `*` automatically, so git ignores the whole directory and the problem disappears. Older Python or some `uv` versions do not create that file.
- Fix: add `.venv/` (or your environment directory) to the repository's `.gitignore`. green-slice does not silently exclude untracked directories, because that would hide real untracked files from the receipt.
- `detect` (and therefore `verify` notes copied from detection) warns when `.venv/`, `venv/`, or `node_modules/` is present and not ignored: `Found unignored .venv/ in the work tree. Add it to .gitignore…`

Note that `.green-slice/` itself is always excluded from dirty paths, so writing the receipt never counts itself.

## Why did the hook reject my commit?

`hook pre-commit` checks the receipt against the current workspace. Exit code 2 means rejected; the message tells you which check failed:

| Message | Meaning | Next step |
| --- | --- | --- |
| `No receipt. Commit rejected.` | No receipt exists yet | Run `green-slice verify --slice "…"` first |
| `Receipt result is fail. Commit rejected.` | The receipt is a `fail` | Fix only this small step, then re-run `verify` |
| `Receipt is stale: file contents differ from verification` | Content hash changed since verification, or the receipt has no content hash | Re-run `verify` |
| `Receipt is stale: HEAD or the changed files do not match` | HEAD or the dirty-path set changed | Re-run `verify` |

A fresh `pass` (or fresh `unverified`) receipt with a matching workspace prints `The receipt is still valid. Commit allowed.` and exits 0. A clean workspace (no uncommitted changes) is allowed through without checking the receipt. The `fail` check runs before the staleness checks, so a `fail` receipt is rejected even if you have since reverted the failing edit.

## The hook cannot find my receipt

`verify` and the hook both read and write `.green-slice/receipt.json` under the directory they are given. Verifying from a subdirectory writes the receipt there, where the repository-root hook cannot see it. Run from the repository root, or point `--cwd` at the root.

## Where to go next

- Real `pass`/`fail` receipts and hook rejections: [docs/week-3.md](week-3.md) and [docs/week-5.md](week-5.md) (Chinese journals).
- Daily-use friction that already has a code fix: [#27](https://github.com/green-slice/green-slice/issues/27) (`.venv` dirty-path noise — detect warns; receipts still list the paths).