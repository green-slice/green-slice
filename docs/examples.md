English | [简体中文](examples.zh-CN.md)

# Three public examples

These three directories live in this repository; after cloning you can run them as shown. First build `green-slice` per the [README](../README.md). Run the commands below from the repository root.

The `detect` and `verify` outcomes below are authoritative. These directories belong to green-slice's own git repository, so a receipt's `files_changed` covers the whole repository's dirty paths, not just the example directory — that is why no full receipt (which would vary with the workspace) is pasted here.

## testdata/node-pass

The `test` script in `package.json` is `node -e "process.exit(0)"`.

```bash
./green-slice --cwd testdata/node-pass detect
./green-slice --cwd testdata/node-pass verify --slice "Run the passing Node example"
```

`detect` writes `test: npm test`, language `node`, package manager `npm`. `verify` runs `npm test`, result `pass`, exit code 0. Requires `node` and `npm` on the machine.

## testdata/node-fail

The `test` script in `package.json` is `node -e "process.exit(1)"`.

```bash
./green-slice --cwd testdata/node-fail detect
./green-slice --cwd testdata/node-fail verify --slice "Run the failing Node example"
```

`detect` likewise writes `test: npm test`. `verify` runs `npm test`, result `fail`, exit code 1. Stderr is `Next: fix only this step, then run green-slice verify --slice "Run the failing Node example" again`. Requires `node` and `npm` on the machine.

## testdata/python-pass

This directory has no pytest. `pyproject.toml` only declares the project; the verification command comes from the Makefile's `test` target, which is actually `python3 -m unittest`.

```bash
./green-slice --cwd testdata/python-pass detect
./green-slice --cwd testdata/python-pass verify --slice "Run the passing Python example"
```

`detect` writes `test: make test`, language `python`. `verify` runs `make test`, result `pass`, exit code 0. Requires `make` and `python3` on the machine.