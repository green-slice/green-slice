> Process journal, kept in Chinese. For the English overview, see the [README](../README.md).

# 第一周任务拆分

目标：到第一周末，仓库里有一份稳定的方法说明、冻结的回执格式，以及一个可在本机运行的 `green-slice` CLI。它要能对示例 Node 仓库和示例 Python 仓库做 `detect` 与 `verify`，并写出符合 schema 的回执。这一周还不安 Cursor 插件，也不装 Git hook，避免在引擎未稳时同时改几条线。

完成标准：

- 在 `testdata/node-pass`、`testdata/node-fail`、`testdata/python-pass`、`testdata/python-empty` 四个示例仓库上，CLI 行为与本文预期一致
- `verify --json` 的输出能通过 `schemas/receipt.schema.json` 校验
- `README.md` 中关于探测规则和回执字段的说明与实现一致
- 在 MacBook Air 上，对示例仓库的 `verify` 能在超时限制内结束，超时进程会被杀掉

## 任务 1：冻结文档和格式（第 1 天）

- 保留根目录 `README.md` 作为对外说明，本周若改探测规则或字段，必须同步改 README，不要两处各写各的。
- 冻结 `schemas/receipt.schema.json`：`result` 只允许 `pass` / `fail` / `unverified`；为 `unverified_reason` 列出枚举。
- 补一份示例回执，分别覆盖通过、失败、无测试三种情况。
- 决定 CLI 用 Go 还是 Rust，并在 README 里写死，后续不要混用。
- 把 `.green-slice/` 和回执文件加入示例 `.gitignore`。

交付：schema、三份示例回执、技术选型说明（可就写在 README 对应小节）。

## 任务 2：搭出 CLI 骨架（第 1–2 天）

- 实现 `green-slice --help` 以及子命令入口：`detect`、`verify`、`receipt`。`init` 这一周只需打印「第二周实现」，或返回明确的未实现错误，不要空壳假装已安装 hook。
- 统一退出码：`0` 表示命令自身成功（`verify` 得到 `pass` 或经过允许的 `unverified`）；`1` 表示验收 `fail`；`2` 表示 CLI 用法或内部错误。hook 以后会依赖这套退出码，本周就不要改来改去。
- 支持全局参数：`--cwd`、`--json`、`--timeout`。
- 没有 git 仓库时，也能对一个普通目录工作；有 git 时，写入 `git_head` 和 `files_changed`。

交付：可编译的二进制，在空目录和示例目录都能启动。

## 任务 3：实现探测（第 2–3 天）

按 README 里的探测规则实现，不要额外发挥。

- Node：识别 lockfile 与 `package.json` scripts，排出测试和检查命令候选。
- Python：识别 `pyproject.toml` / `pytest.ini` 等，排出 `pytest` 或项目自带入口。
- 若存在 Makefile 的 `test` / `check` / `lint`，列入候选；仅在语言自己的脚本缺失时作为默认。
- 把结果写到 `.green-slice.yml`。已有配置时，默认不覆盖人工改过的字段，可提供 `--force` 重建。
- `detect` 的人类可读输出要列出「默认会跑什么」以及「还发现了什么」。

自测用例至少包括：

- 只有 `npm test` 的 Node 仓库
- 同时有 `test` 和 `lint` 的 Node 仓库
- 使用 pytest 的 Python 仓库
- 什么测试都没有的 Python 仓库（应得到 `no_test_command`）
- 配置文件里手写了测试命令、与自动探测不一致（应以手写为准）

交付：`detect` 在上述例子中输出稳定、可断言。

## 任务 4：实现验收（第 3–4 天）

- `verify` 读取配置，按顺序运行测试（如有 lint / typecheck，第一周可先只跑 `test`，但要把 lint 留在配置里，避免第二周改格式）。
- 记录每条命令的退出码、耗时、是否超时。超时必须杀掉子进程及其子进程。
- 工作区有 git 时，自动收集本小步改动的文件；也可接受 `--files`。第一周对 Node / Python 的「缩窄到单文件测试」能做就做，不能可靠判断时退回默认测试命令，并在 `notes` 里说明。
- 按结果写回执：全部成功为 `pass`，任一条非零退出为 `fail`，没有命令或超时为 `unverified`。
- `receipt` 读取最近一次回执；没有则给出明确错误。

自测用例至少包括：

- 测试会通过的最小 Node 仓库 → `pass`，退出码 0
- 测试会失败的最小 Node 仓库 → `fail`，退出码 1
- 没有测试命令的仓库 → `unverified` + `no_test_command`
- 用一个故意 sleep 过久的脚本验证超时 → `unverified` + `timeout`，且进程已退出
- `--json` 输出能通过 schema 校验

交付：`verify` 与 `receipt`，以及这些自测。

## 任务 5：准备 testdata 并钉住行为（第 4–5 天）

- 在 `testdata/` 下放真实能跑的最小仓库，不要只写模拟对象。每个例子都要能在无网络的环境下运行（依赖事先说明，或只用标准库 / 极小的本地测试脚本）。
- 为 CLI 写集成测试：对每个 testdata 调用二进制，断言退出码、`result` 和关键字段。
- 若某条探测规则在实现时发现必须修改，先改 README 和 schema，再改代码，保持说明和实现同一份事实。

交付：testdata + 集成测试在本机一条命令能跑完。

## 任务 6：收束，不提前做第二周的事（第 5–7 天，含缓冲）

- 补 CLI 的 `--help` 示例，使其符合「命令行要让 Agent 也容易用」：有子命令帮助、有成功和失败例子、错误信息里说明下一步。
- 检查超时和日志截断在 Air 上是否表现正常。
- 列出第二周开始时要用的接口：`verify --json` 的字段、退出码、配置文件路径。这份接口就是 Cursor MCP 和可选 Git hook 的合同，本周结束后视为冻结。
- 明确不做：Cursor 插件清单、Git hook、真实大仓库全量测试。也不做 Claude Code 或 Codex 的专用集成。

交付：一段简短的本周说明（可写在 `docs/week-1.md` 末尾的「完成记录」），记录：二进制怎么编译、测试怎么跑、相对文档有没有已知偏差。

## 建议顺序

先冻结格式，再做 CLI 骨架，再做 `detect`，再做 `verify`，最后用 testdata 把行为钉死。不要先写 hook。探测规则如果拿不准，选更保守的分支：宁可不缩窄、标 `unverified`，也不要臆造命令或把失败报成 `pass`。

## 完成记录

CLI 用 Go 实现，模块路径是 `github.com/green-slice/green-slice`。

编译和测试：

```bash
go build -o green-slice ./cmd/green-slice
go test ./...
```

`go test ./...` 会编译二进制，对 `testdata/node-pass`、`testdata/node-fail`、`testdata/python-pass`、`testdata/python-empty` 做集成测试，并用 `schemas/receipt.schema.json` 校验 `verify --json`。超时用例在临时目录里跑，断言子进程已被杀掉。

### 冻结接口

第二周的 MCP 和 Git hook 只依赖这些，不要改名：

- 配置：仓库根目录 `.green-slice.yml`。手写的 `test` / `lint` 优先；`detect --force` 才重建这两项和 `detected`。`timeout_seconds`、`allow_install`、`allow_full_build` 重复探测时保留。
- 回执：`.green-slice/receipt.json`。截断日志：`.green-slice/logs/latest.log`，不进回执。
- `verify --json` 的字段就是 schema 里的那一组：`schema_version`、`slice`、`repo_root`、`created_at`、`git_head`、`files_changed`、`commands`（`cmd`、`cwd`、`exit_code`、`duration_ms`、`timed_out`）、`result`、`unverified_reason`、`notes`。
- 退出码：`0` 是 `pass`，或带了 `--allow-unverified` 的 `unverified`；`1` 是 `fail`；`2` 是用法错误、内部错误，或未经允许的 `unverified`。
- `verify` 必填 `--slice`。第一周只跑 `test`，不跑 `lint`。
- 第一周结束时 `init` 仍是未实现。第二周的实际行为见 [week-2.md](week-2.md)。

### 已知偏差

- 单文件缩窄只在命令恰好是 `pytest` 时追加路径。仓库声明了 jest 或 vitest，且 `node_modules/.bin` 里有对应二进制、`test` 也没有被改成另一条手写命令时，才改用本地二进制。不用 `npx`。`pytest -q` 这种带参数的命令不缩窄，退回默认命令并写进 `notes`。
- 没有 lockfile 时不会把 Node 脚本猜成 `npm test`。
- `detect` 会重写 `.green-slice.yml`，不保留原来的注释。
- schema 里的 `language_unsupported` 和 `user_skipped` 第一周不会写出。空目录且没有手写 `test` 时用 `detect_failed`；语言能识别但没有命令时用 `no_test_command`。
- 超时后杀掉进程组的行为已在 Linux 测试和 MacBook 复测里通过。
- 没有做 Cursor 插件、Git hook，也没有对真实大仓库做全量测试。

### 复测账

MacBook 复测确认第一周完成标准已经达到。复测里新发现的问题记在 [#2](https://github.com/green-slice/green-slice/issues/2)。后续任何工作开工前先读这张 issue，并按下面的顺序核查，不要直接开始第二周功能：

1. 先修问题 1 和问题 2。`--files` 在探测不到默认命令时会覆盖手写 `test`；缩窄后的 `npx jest` / `npx vitest run` 可能联网安装。
2. 接着处理问题 3 和问题 4。`TestRunSuccess` 的 1 秒超时在本机首跑偶发失败；命令不经 shell，不支持 `&&`、管道、环境变量前缀和 glob，这一点还没写进 README。
3. issue 里的其余记录项（参数吞值、`--files` 与 `files_changed`、许可和模块路径、并发写 `.tmp`、缺二进制时的 `detect_failed`）先核对是否仍成立，再决定改不改。

问题 1 到 4 的处理记在 [week-2.md](week-2.md)。这张 GitHub issue 仍由人工关闭。
