[English](examples.md) | 简体中文

# 三个公开示例

这三个目录就在本仓库里，克隆之后可以照着跑。先按 [README](../README.zh-CN.md) 编译出 `green-slice`。下面的命令在仓库根目录执行。

`detect` 和 `verify` 的结果以下面为准。这些目录属于 green-slice 自己的 git 仓库，回执里的 `files_changed` 是整个仓库的脏路径，不限于示例目录，所以这里不贴一份会随工作区变化的完整回执。

## testdata/node-pass

`package.json` 里的 `test` 是 `node -e "process.exit(0)"`。

```bash
./green-slice --cwd testdata/node-pass detect
./green-slice --cwd testdata/node-pass verify --slice "跑通过的 Node 示例"
```

`detect` 写出 `test: npm test`，语言是 `node`，包管理器是 `npm`。`verify` 运行 `npm test`，结果 `pass`，退出码 0。需要本机有 `node` 和 `npm`。

## testdata/node-fail

`package.json` 里的 `test` 是 `node -e "process.exit(1)"`。

```bash
./green-slice --cwd testdata/node-fail detect
./green-slice --cwd testdata/node-fail verify --slice "跑失败的 Node 示例"
```

`detect` 同样写出 `test: npm test`。`verify` 运行 `npm test`，结果 `fail`，退出码 1。标准错误是 `Next: fix only this step, then run green-slice verify --slice "跑失败的 Node 示例" again`。需要本机有 `node` 和 `npm`。

## testdata/python-pass

这个目录没有 pytest。`pyproject.toml` 只声明了项目，验收命令来自 `Makefile` 的 `test` 目标，实际是 `python3 -m unittest`。

```bash
./green-slice --cwd testdata/python-pass detect
./green-slice --cwd testdata/python-pass verify --slice "跑通过的 Python 示例"
```

`detect` 写出 `test: make test`，语言是 `python`。`verify` 运行 `make test`，结果 `pass`，退出码 0。需要本机有 `make` 和 `python3`。
