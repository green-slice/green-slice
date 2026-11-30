[English](README.md) | 简体中文

# green-slice（小步验收）

[![CI](https://github.com/green-slice/green-slice/actions/workflows/ci.yml/badge.svg)](https://github.com/green-slice/green-slice/actions/workflows/ci.yml)

给正在用 Cursor 写项目的程序员用的一套短方法论，加上可安装的 Skill 和 Cursor 插件。

它要解决的不是「让模型多写一段代码」，而是减少返工：一次只推进一小步，并且必须用项目里真实存在的测试和检查命令验收。Skill 和规则负责让模型按这个节奏工作；Cursor 插件通过 MCP 调用同一个命令行工具做验收；可选的 Git hook 在提交前再挡一层。所有入口共用同一个 CLI，回执格式也只有这一种。本项目不提供 Claude Code 或 Codex 的专用集成。

默认全程本机，只处理当前仓库，代码不会被上传。一个人用一台普通笔记本就能构建和使用。

## 为什么做

大多数程序员用 AI 时，时间并不花在敲代码上，而是花在这几件事里：

- 反复叮嘱「不要改范围以外的文件」「用我们项目自己的测试命令」
- 看着模型一次改了十几处，方向偏了再整团回退
- 模型宣称做完，实际没跑测试，或者臆造了仓库里不存在的脚本
- 失败之后不修这一步，又继续往上堆新改动

对话里的提醒很容易被忘掉。green-slice 把「小步验收」做成可安装、可重复、机器能检查的流程。模型可以忽略一段提示词，但不应该能绕过验收命令、回执，以及可选的 Git hook。

## 它不是什么

- 不是又一个「讲解这个仓库该怎么跑、该先看哪些文件」的助手，那件事现在问 AI 就能做。
- 不是大而全的智能体框架，也不试图取代 [obra/superpowers](https://github.com/obra/superpowers) 这类通用技能包。它只把一件事做死：分片，然后验收。
- 不是云服务，没有账号，也不收集项目代码。
- 不是会自动改业务逻辑的代码生成器。它只约束节奏、发现该跑什么命令、跑完后出具回执。

## 方法论：小步验收

核心只有一句话：**一次只做一小步，没验收就不算做完。**

### 工作循环

1. **说清这一步要达成的结果。** 只允许一个用户能看懂的意图，例如「给登录接口加上限流」，而不是「顺便重构整个认证模块」。
2. **写出不超过三行的计划。** 包括准备看哪些已有代码、可能改哪些文件、准备跑哪类检查。计划不是长方案。
3. **先读，再写。** 先看仓库里已有的实现、脚本和测试，再动手。禁止臆造 `package.json` 或 Makefile 里不存在的命令。
4. **只改这一步需要的文件。** 发现范围外的问题，记下来，留给下一步，不在这一步里顺手修。
5. **用项目里的真实命令验收。** 由 green-slice 从清单文件里探测，而不是由模型临时编一条。
6. **通过才算做完。** 出具一张回执：改了哪些文件、跑了什么、结果如何。
7. **失败就停在这一步。** 带着日志只修当前这一步，不允许扩大范围。超时或没有可用测试时，回执标记为「未验证」，不能伪装成通过。

### 什么算「一小步」

一小步必须同时满足：

- 只有一个意图，可以用一句普通话说完
- 改动集中，通常是少数相关文件，而不是一次扫过整个仓库
- 有办法验收：至少能跑到相关测试、类型检查或项目里已有的检查脚本；如果完全没有，必须在回执里标明「未验证」，而不是跳过这一项

下面这些不应该放进同一小步：重构加新功能、改接口加改无关文档风格、修一个 bug 再「顺便」升级依赖。

### 什么算「做完」

只有下面两种情况可以宣布这一小步结束：

- 回执结果为 `pass`：探测到的验收命令都成功结束
- 回执结果为 `unverified`，并且已经明确告诉使用者原因（例如没有测试命令、命令超时、该语言暂不支持）

结果为 `fail` 时，这一步没有做完。

## 安装

需要 Go 1.22 或更新的版本。安装最新发布版：

```bash
go install github.com/green-slice/green-slice/cmd/green-slice@latest
```

二进制会落在 `$(go env GOPATH)/bin`（设置了 `GOBIN` 则在 `GOBIN`）；把该目录放进 `PATH`。

如果想从检出的源码编译，在本仓库根目录运行：

```bash
go build -o green-slice ./cmd/green-slice
```

把生成的 `green-slice` 放到 `PATH` 里，后面的命令就可以直接写 `green-slice`。不附带预编译二进制，两种方式都是本机编译。

平台支持：macOS 与 Linux。Windows 暂不支持（进程组超时依赖 Unix 系统调用）。面向用户的 CLI、hook、MCP、Skill 和 Cursor 规则文案已是英文。中文文档与 week 留档仍是中文。[#20](https://github.com/green-slice/green-slice/issues/20) 覆盖了这项工作。

三个可以直接跑的示例在 [docs/examples.zh-CN.md](docs/examples.zh-CN.md)。常见问题——命令探测、环境性测试失败时怎么读 `fail` 回执、`--files` 缩窄的边界、`.venv` 脏路径噪音、hook 拒绝——收在 [docs/troubleshooting.zh-CN.md](docs/troubleshooting.zh-CN.md)。

## 一两分钟看完

没有 green-slice 时，在 `testdata/node-fail` 里运行 `npm test` 会失败。对话仍然可以在测试是红的时候说「做完了」，没有东西拦住这句话。

有 green-slice 时，在仓库根目录运行：

```bash
./green-slice --cwd testdata/node-fail verify --slice "确认失败会被拦住"
```

回执结果是 `fail`，命令退出码是 1。这一步没有做完。下一步是只修这一小步，再运行 `verify`。

同一套流程在真实仓库上的 `pass` 回执，以及验收后只改文件内容、hook 拒绝提交，写在 [docs/week-3.md](docs/week-3.md) 的「在 Click 上跑通」。

## 日常怎么用

在已经安装好的项目里，典型过程是这样的：

1. 你在 Cursor 里提出一个具体改动。
2. 模型按 Skill 只规划一小步，并开始改代码。
3. 它准备结束时，必须通过插件提供的 MCP 工具运行 `green-slice verify`（也可以在项目根目录直接跑这条命令）。
4. 你看到一张回执。通过就可以进入下一步，或自己提交；失败则只修这一步。
5. 可选打开 Git hook：在 `pass` 之前拒绝提交，避免「没验收就交进去」。

第一次在某个仓库使用时，先在项目根目录运行：

```bash
green-slice detect
```

它会打印探测到的包管理器、测试命令和检查命令，并写出本地配置（默认是 `.green-slice.yml`）。探测结果不对时，你可以改这个配置，而不是改模型的提示词。`verify` 只运行配置里允许的命令，不会自己发明新命令。

## 系统结构

两个日常入口，一个引擎。

```text
Cursor 插件（Skill + 规则 + MCP）     可选 Git hook（pre-commit）
                 \                       /
                  \                     /
                    核心 CLI：green-slice
               detect / verify / receipt
                            |
                   回执 JSON（唯一格式）
```

### 核心 CLI

这是第一周就要做出来的部分，也是后面所有入口的依赖。模型、插件和 Git hook 都不自己跑测试，一律调用 CLI。建议的子命令：

| 命令 | 作用 |
| --- | --- |
| `green-slice detect` | 探测当前仓库的安装与验收命令，生成或更新配置 |
| `green-slice verify` | 对当前工作区或指定文件跑验收，写出回执 |
| `green-slice receipt` | 打印最近一次回执 |
| `green-slice init` | 安装可选 Git hook，以及 Cursor 插件所需的本地说明 |

`verify` 应支持：

- `--slice`：这一小步的一句话意图，必填。回执的 `slice` 不能是空字符串。文本以 `-` 开头时写成 `--slice=-文本`。空格后面不能再跟一个以 `-` 开头的参数。
- `--files`：只针对某些文件选择更贴近的测试（能缩小就缩小，不能缩小就跑项目默认测试）。多个文件用逗号分隔。
- `--lint`：在 `test` 之后再跑配置里的 `lint`。两条命令都进回执；任一非零退出则 `result` 为 `fail`。默认 verify 仍只跑 test。
- `--timeout`：单条命令超时时间，默认 60 秒，避免在无风扇的笔记本上长时间占满机器。全局参数，会覆盖配置里的 `timeout_seconds`。
- `--json`：把回执打到标准输出，方便 Git hook 和 MCP 读取。
- `--allow-unverified`：在没有可用测试或超时时仍以退出码 `0` 结束。回执结果仍是 `unverified`，不会改写成 `pass`。
- `--cwd`：仓库目录，默认当前目录。没有 git 时也可以对普通目录工作。

`--cwd`、`--json`、`--timeout` 写在子命令前后都可以，例如 `green-slice --json verify --slice "…"`。

实现语言是 **Go**（模块路径 `github.com/green-slice/green-slice`），发布单一可执行文件，方便在 hook 里直接调用。不要再混用 Rust。除 Node、Python 之外的语言探测仍留到第一版之后。

### 退出码

hook 和 MCP 依赖这套退出码，第一版不要改名或改含义。

| 退出码 | 含义 |
| --- | --- |
| `0` | 命令本身成功：`verify` 得到 `pass`，或带了 `--allow-unverified` 的 `unverified` |
| `1` | 验收 `fail`（有命令非零退出） |
| `2` | 用法错误、内部错误，或未经 `--allow-unverified` 允许的 `unverified` |

`green-slice init` 写入一份兜底规则 `.cursor/rules/green-slice.mdc`，并在 git 仓库里询问是否安装 pre-commit。`--yes` 直接安装，`--no-hook` 只写规则。它不复制 Cursor 插件；插件由 Cursor 加载本仓库的 `cursor-plugin/`。没有 hook 时，兜底规则可以被忽略。先 `init` 再 `verify`：这条规则文件是新的未提交改动，先验收再安装会让回执因路径集合变化而过期，需要再验收一次。

### 配置文件

探测结果写在仓库根目录的 `.green-slice.yml`。手写的 `test` 和 `lint` 永远优先。`detect` 默认不覆盖这两项；`--force` 才按探测结果重建 `test`、`lint` 和 `detected`。手写的 `narrow` 不会由 `detect` 生成，即使 `--force` 也会保留。`timeout_seconds`、`allow_install`、`allow_full_build` 是使用策略，重复探测时保留。

```yaml
test: npm test
lint: npm run lint
# 可选。只在 verify --files 时用。{files} 会换成加了引号的文件列表。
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

`verify` 默认只运行 `test`（有 `--files` 且 `narrow` 含 `{files}` 时改用该模板）。加上 `--lint` 会在 test 之后再跑配置里的 `lint`；两条命令都写入回执，任一非零退出则结果为 `fail`。不加 `--lint` 时备注会提醒有 lint 可用。当 `allow_install: true` 时，若依赖看起来缺失（没有 `node_modules`，或 poetry/uv 下没有本地 venv），verify 会先跑包管理器的安装；当 `allow_full_build: true` 时，可能在 test 前跑 Node 的 `build` 脚本。这些动作都会记进 `commands` 和 `notes`。默认都是 false——不联网安装、不跑全量构建。实际执行的测试命令是 `test`；它未写时才用探测到的默认候选。Makefile 的 `test` / `check` / `lint` 只在该语言自己的脚本缺失时成为默认。

回执写到 `.green-slice/receipt.json`。命令输出截断后写到 `.green-slice/logs/`，不放进回执。这两个路径都应留在本地，根目录 `.gitignore` 已忽略 `.green-slice/`。

### Skill

Skill 教模型何时启用、如何写三行计划、何时必须调用 `verify`、失败后如何收束范围。它不能代替验收。没有 Git hook 或 MCP 时，Skill 仍然有用，但约束会变弱，说明里必须写清楚这一点。

草案见 [`skills/green-slice/SKILL.md`](skills/green-slice/SKILL.md)。

### Cursor 插件

按官方 [cursor/plugins](https://github.com/cursor/plugins) 的结构发布：目录内含 `.cursor-plugin/plugin.json`，以及 `skills/`、`rules/`。需要时再加 `mcp.json`，用 MCP 把 `detect`、`verify`、`receipt` 暴露给 Agent。可用官方的 `create-plugin` 做脚手架。

这里要说清楚能力边界：Cursor 官方插件目前主要是 Skill、规则和 MCP，并不是一套已经公开、可以拦截「Agent 结束回合」的钩子。所以在 Cursor 里，约束来自「规则要求必须调用 MCP 验收工具」加上 CLI 本身，不要虚构尚未文档化的 Stop 事件。模型仍可能忽略规则；第一版里真正能在提交前挡住未验收改动的，是可选的 Git hook。

本项目面向 Cursor，不为 Claude Code 或 Codex 提供专用 hook、插件或安装器。CLI 本身可以在终端里单独使用，但不为那些工具做适配。

### 可选 Git hook

`pre-commit` 调用 `green-slice hook pre-commit`，不自己跑测试。工作区没有未提交改动时直接放行。有未提交改动时，回执缺失、已过期或结果为 `fail` 则拒绝提交。过期指 `git_head` 与当前 `HEAD` 不同，当前改动文件的路径集合与回执 `files_changed` 不同，或这些文件的工作区内容与回执 `content_hash` 不同。两边都还没有 commit 时，`git_head` 同为 null，不算过期。没有 `content_hash` 的旧回执，只要还有未提交改动，也算过期。新鲜的 `unverified` 可以提交。这是和具体 AI 工具无关的最后一道门，默认关闭，由 `green-slice init` 按询问安装。安装位置来自 `git rev-parse --git-path hooks`。设置了 `core.hooksPath` 时写到那个目录，不写进不会生效的 `.git/hooks`。`.git` 是文件的 worktree 同样装到 git 实际使用的目录。已有别人的 pre-commit 时不覆盖。hook 里写入安装时解析到的 `green-slice` 绝对路径；解析失败时才依赖 PATH，并提示把命令加入 PATH。

## 回执格式

回执是整个系统的唯一事实来源。建议同时写到项目内的 `.green-slice/receipt.json`（可加入 `.gitignore`）以及标准输出。字段如下。

```json
{
  "schema_version": 2,
  "slice": "给登录接口加上限流",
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

`result` 只允许三个值：`pass`、`fail`、`unverified`。

`unverified_reason` 建议使用固定取值，例如：`no_test_command`、`timeout`、`language_unsupported`、`detect_failed`、`user_skipped`。

完整 JSON Schema 见 [`schemas/receipt.schema.json`](schemas/receipt.schema.json)。字段确定后，第一版不要随意改名；若要扩展，增加 `schema_version`。

## 命令探测规则

探测必须可预期，并把结果写进 `.green-slice.yml`，允许人工覆盖。第一版只做 Node 和 Python，规则如下。

**共同规则**

- 只从仓库已有文件读取，不访问网络去「猜」生态。
- 同时发现多种命令时，写入候选清单，默认选更窄、更常见的一条，并在 `detect` 输出里列出其余选项。
- 使用者在配置里写死的 `test` 和 `lint` 永远优先于自动探测。
- 除非配置显式写了 `allow_install: true` 或 `allow_full_build: true`，否则不自动运行安装或全量构建。这两项默认 false 时，缺依赖只在回执 `notes` 里提示，由使用者或模型手跑安装/构建。

**Node**

- 通过 `package-lock.json`、`pnpm-lock.yaml`、`yarn.lock`、`bun.lock` / `bun.lockb` 判断包管理器；都没有则记录为未知，不臆造。
- 读取 `package.json` 的 `scripts`。测试命令优先级：`test`、`test:unit`、`test:ci`。检查命令优先级：`lint`、`typecheck`、`types`。
- 若仓库声明了 jest 或 vitest，并且 `node_modules/.bin/` 里已经有对应的可执行文件，`verify --files` 可以改用这条本地命令。没有可执行文件时不缩窄，也不用 `npx` 去联网安装。手写的 `narrow` 模板（含 `{files}`）优先于这些规则（也包括手写的 `test`）。手写的 `test` 与探测默认不同、又没有可用的 `narrow` 时，`--files` 不替换它。命令恰好是 `pytest`，或路径最后一段是 `pytest`（例如 `.venv/bin/pytest`）时，只把文件路径追加到后面。不确定时退回默认 `test`。
- 不用全局安装的、仓库未声明的测试运行器。
- 验收命令按空白和引号拆开后直接执行，不经过 shell。不支持 `&&`、管道、环境变量前缀和 glob。需要这种写法时，把它们放进仓库自己的脚本，再让 `test` 指向那个脚本。

**Python**

- 读取 `pyproject.toml`、`pytest.ini`、`setup.cfg`、`tox.ini`。
- 若配置或依赖里能看到 pytest，默认 `pytest`。已经有可执行的 `.venv/bin/pytest` 或 `venv/bin/pytest` 时，用这个本地文件，不改成会安装依赖的 `uv run` 或 `poetry run`。没有本地文件时仍写 `pytest`，并在说明里写明没有执行安装。只认 Unix 的 `bin/pytest`，不认 Windows 虚拟环境的 `Scripts\pytest.exe`。`verify --files` 会把文件路径追加到 `pytest` 和这两种本地路径后面。
- 若 `pyproject.toml` 的 scripts 或 Makefile 里已有 `test` / `lint` / `check`，优先用项目自己的入口。
- 识别 `uv.lock`、`poetry.lock`、`Pipfile.lock` 以在回执里注明环境。只有 `allow_install: true` 且本地没有 `.venv`/`venv` 时，verify 才会跑 `poetry install` / `uv sync`。

**Makefile（两种语言都可以附加）**

- 若存在 `test`、`check`、`lint` 目标，列入候选。只有在 Node / Python 自己的脚本缺失时，才把 Makefile 作为默认。

探测失败时，`verify` 的结果是 `unverified`，原因是 `detect_failed` 或 `no_test_command`，不得返回 `pass`。

## 失败、超时与机器限制

面向一人开发、在 MacBook Air 这类无风扇机器上日常使用，必须把「跑得完」放在「跑得全」前面。

- 单条命令默认超时 60 秒，超时记为 `unverified`（`timeout`），并杀掉子进程，不要让风扇因为一次验收而持续高转。
- 不跑全量构建、Docker 镜像构建或整仓编译，除非使用者设置 `allow_full_build: true`。为 true 且 `package.json` 有 `build` 脚本时，verify 会在 test 前跑包管理器的 build，并记进回执。
- 标准输出和错误输出要截断后写入旁路日志，回执本身只保留命令、退出码和耗时，避免文件暴涨。
- Git hook 和 MCP 调用都必须设置超时，失败信息必须具体到「哪一条命令、退出码是多少」。

## 隐私与安全

- 默认不联网。除使用者自己安装 CLI 或更新插件外，运行 `detect` / `verify` 不向外部发送代码、路径或回执。
- 只读取当前仓库里与探测和验收有关的文件，以及 git 工作区状态。不读浏览器、邮件、聊天或相册。
- 回执写在本地。`.green-slice/` 应默认被 git 忽略，避免把本机绝对路径提交上去。
- 不把密钥、`.env` 内容写入回执。
- 探测到的「安装」或「发布」脚本，除非对应的 allow_* 策略为 true，否则不执行。验收命令白名单以配置为准，外加上面门控的安装/构建步骤。

## 第一版范围

要做：

- 核心 CLI：`detect`、`verify`、`receipt`、`init`
- 回执 schema 与示例
- Skill（`SKILL.md`）
- Cursor 插件包装：Skill、规则、MCP 调用 CLI
- 可选 `pre-commit`
- Node 和 Python 的命令探测
- 中文说明和一段「有它 / 没它」的演示

不做（第一版明确砍掉）：

- 云服务、账号、遥测、把代码送到远程模型做验收
- 自动拆分提交、自动改业务代码、自动补全测试（可以提示「缺少测试」，但不要替项目发明测试体系）
- 在 Cursor 里假设存在未公开的「拦截 Agent 结束」API
- 为 Claude Code 或 Codex 提供专用 hook、插件或安装器
- 默认启用本机大模型。需要给这一步起短标题时，可以后补可选的本机模型，第一版由使用者或对话里的模型提供一句描述即可
- 除 Node、Python 之外的语言（Rust、Go 等放到第一版之后，探测接口先留扩展点）
- 无超时的全量 CI 替代方案

## 建议的仓库结构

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
├── cmd/                      # CLI 入口（按所选语言调整）
├── hooks/
│   └── pre-commit
├── cursor-plugin/
│   ├── .cursor-plugin/
│   │   └── plugin.json
│   ├── skills/
│   ├── rules/
│   └── mcp.json
├── testdata/                 # 假的 Node / Python 仓库，用于探测和验收自测
└── .green-slice.yml.example
```

## 四周计划

**第一周：引擎和写法。** 写清方法论文档与回执格式；完成 CLI 的 `detect` / `verify` / `receipt`；用若干假仓库做自测。详见 [docs/week-1.md](docs/week-1.md)。

**第二周：装进日常工具。** 先处理复测 issue [#2](https://github.com/green-slice/green-slice/issues/2) 里会破坏手写优先和不联网承诺的问题，再完成 `init`、可选 Git hook，以及 Cursor 插件（Skill、规则、MCP）。详见 [docs/week-2.md](docs/week-2.md)。

**第三周：用真项目打磨。** 先补上内容哈希，堵住验收后改同一文件仍能提交的洞，详见 [docs/week-3.md](docs/week-3.md)。其余仍是在自己的真实 Node / Python 仓库里跑，专门处理命令探测错误、单文件测试缩窄失败、超时，以及 Git hook 误拦或漏拦，并补齐失败时的说明质量。

**第四周：让别人装得上。** 发布安装方式（源码编译或预编译二进制）、README 里的对比演示，以及最少三个公开示例。演示应能在一两分钟内看完：没有验收时模型提前说「做完了」，有 green-slice 时会停下并跑测试。详见 [docs/week-4.md](docs/week-4.md)。

## 怎样算真正提高了效率

不要用「生成了多少行代码」衡量。第一版可用下面这些信号判断它是否有用：

- 模型更少一次改出与当前意图无关的大范围文件
- 「声称做完但测试其实是红的」这种情况明显变少
- 失败后下一轮是在修同一小步，而不是又开一个新功能
- 使用者很少再手动输入「请跑一下测试再结束」

第三周开始，应在自己的项目里留下若干次回执和简短笔记，作为演示素材，而不是事后编造效果。

## 许可

green-slice 采用 [MIT 许可证](LICENSE)，与常见的 Cursor 插件和命令行工具一致。
