package cli

const rootHelp = `green-slice — small-step acceptance for the current repo

Usage:
  green-slice [--cwd DIR] [--json] [--timeout SEC] <command> [args]

Commands:
  detect     Detect test and lint commands and write .green-slice.yml
  verify     Run test (and optionally lint) and write a receipt
  receipt    Print the latest receipt
  init       Write the fallback rule and optionally install a Git hook
  hook       For pre-commit: check the latest receipt
  mcp        Serve detect, verify, and receipt over stdin/stdout

Global flags:
  --cwd DIR       Project root. Defaults to the current directory. Git is optional.
  --json          Machine-readable JSON on stdout
  --timeout SEC   Per-command timeout. A number of seconds (60) or a duration
                  (500ms, 1m). Default 60s. Overrides timeout_seconds in config.
  -h, --help      Show help

Exit codes:
  0  verify result pass, or unverified with --allow-unverified
  1  verify result fail
  2  usage error, internal error, or unverified without --allow-unverified

Success:
  green-slice detect
  green-slice verify --slice "add rate limiting to the login endpoint"

Failure:
  green-slice verify
  # exit 2. Next: add --slice

  green-slice verify --slice "fix the calculation"
  # exit 1 when tests fail. The receipt result is fail.
  # Next: fix only this step, then run the same verify again

Next:
  From the project root, run green-slice detect
`

const detectHelp = `green-slice detect — find the test and lint commands this repo already has

Usage:
  green-slice detect [--force]

Flags:
  --force    Rewrite test, lint, and detected. Existing test / lint values are
             kept unless you pass this. timeout_seconds, allow_install, and
             allow_full_build are always kept.

Detection only reads files in the repo. It does not use the network or install
dependencies. verify runs test by default. Pass --lint to run the configured
lint as well. allow_install / allow_full_build stay false unless you change them;
verify runs those gated steps only when they are true.

Success:
  green-slice detect
  # Prints what will run by default and what else was found, and writes
  # .green-slice.yml

  green-slice --json detect
  # stdout is JSON, including test, lint, and test_candidates

Failure:
  green-slice detect --force
  # Overwrites a hand-written test. Drop --force and run again to keep it.

Next:
  After reading the result, run green-slice verify --slice "what this step does"
`

const verifyHelp = `green-slice verify — run the test from .green-slice.yml and write a receipt

Usage:
  green-slice verify --slice TEXT [--files A,B] [--lint] [--allow-unverified]

Flags:
  --slice TEXT          Required. One sentence for this step. If the text starts
                        with -, write --slice=-text
  --files A,B           Comma-separated files. If .green-slice.yml has narrow with
                        {files}, that template runs. Else: appended when the command
                        is pytest, or its last path segment is pytest. jest / vitest
                        switch to the local binary only when it already exists under
                        node_modules/.bin. npx is not used. A hand-written test that
                        differs from the detected default is not replaced. Otherwise
                        the default test runs, and notes say so
  --lint                Also run the configured lint after test. Both commands go
                        into the receipt. Default verify still runs test only
  --allow-unverified    The result stays unverified, but the exit code is 0

Success:
  green-slice verify --slice "add rate limiting to the login endpoint"
  # exit 0 when tests pass. The receipt result is pass

  green-slice verify --slice "add rate limiting to the login endpoint" --lint
  # exit 0 when test and lint both exit 0. The receipt lists both commands

  green-slice --json --timeout 30 verify --slice "add rate limiting to the login endpoint" --allow-unverified
  # stdout is a receipt matching schemas/receipt.schema.json

Failure:
  green-slice verify
  # exit 2. Next: add --slice

  green-slice verify --slice "fix the calculation"
  # exit 1 when a command exits non-zero. The result is fail.
  # Next: fix only this step, then run the same verify again

  green-slice verify --slice "adjust one piece of copy"
  # exit 2 when there is no test command. The result is unverified and
  # unverified_reason is no_test_command.
  # Next: add a test, or pass --allow-unverified

  green-slice verify --slice "check style" --lint
  # exit 2 when there is no lint command.
  # Next: run detect, or set lint in .green-slice.yml

The receipt is .green-slice/receipt.json. Truncated command output is
.green-slice/logs/latest.log.
`

const receiptHelp = `green-slice receipt — print the latest receipt

Usage:
  green-slice receipt

Success:
  green-slice receipt
  # Prints .green-slice/receipt.json

  green-slice --json receipt
  # The same JSON, for MCP or a hook

Failure:
  green-slice receipt
  # exit 2 when there is no receipt yet.
  # Next: run green-slice verify --slice "what this step does"

Next:
  If the receipt is fail, fix only this step and verify again. Do not widen the change.
`

const initHelp = `green-slice init — write the fallback rule and optionally install a Git hook

Usage:
  green-slice init [--yes | --no-hook]

This does not copy the Cursor plugin. Cursor loads cursor-plugin/ from this repo.
init only writes .cursor/rules/green-slice.mdc. Without the hook, that rule can be ignored.

Flags:
  --yes       Install the pre-commit hook in a git repo, without asking
  --no-hook   Write the rule only. Do not install a hook

If pre-commit already belongs to someone else, it is left in place and the exit code is 2.

Success:
  green-slice init --yes
  # Writes the rule and installs a hook that runs green-slice hook pre-commit

  green-slice init
  # Asks whether to install the hook. n or Enter: write the rule only, exit 0

Failure:
  green-slice init --yes
  # exit 2 when .git/hooks/pre-commit is already another script. The file is unchanged.
  # Next: add green-slice hook pre-commit to that hook, or move the file and pass --yes again

Next:
  After changing code, run green-slice verify --slice "what this step does"
`

const hookHelp = `green-slice hook pre-commit — check the latest receipt before a commit

Usage:
  green-slice hook pre-commit

When the work tree is dirty, a commit is rejected with exit code 2 when:
  there is no receipt
  the receipt result is fail
  file contents differ from verification, or the receipt has no content hash
  HEAD changed, or the set of changed files does not match

A fresh unverified receipt is allowed. A clean work tree is allowed. This command does not run tests.

Success:
  green-slice hook pre-commit
  # The receipt is still valid. Exit code 0

Failure:
  green-slice hook pre-commit
  # exit 2 when there is no receipt.
  # Next: green-slice verify --slice "what this step does"
`

const mcpHelp = `green-slice mcp — MCP server for the Cursor plugin

Usage:
  green-slice mcp

Reads JSON-RPC from stdin. Each message is one line of JSON, with no newline inside it.
The reader still accepts the older Content-Length framing.
The only tools are detect, verify, and receipt. They call the same CLI logic and do not run a separate test suite.
verify requires slice. Optional lint runs the configured lint after test.
Each command times out after 60 seconds unless configured otherwise.

Success:
  green-slice mcp
  # Started by Cursor from mcp.json. verify returns the receipt JSON as text

Failure:
  green-slice mcp --cwd /tmp
  # mcp takes no business flags. Pass cwd inside the tool arguments. Exit code 2.
  # Next: run green-slice mcp with no extra arguments
`
