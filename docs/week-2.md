> Process journal, kept in Chinese. For the English overview, see the [README](../README.md).

# 第二周：装进日常工具

目标：复测里会让手写命令被换掉、或让 `npx` 联网安装的问题已经修掉。可选的 Git hook 和 Cursor 插件都只调用同一条 CLI。没有做 Stop 钩子，也没有开始跑 `lint`。

## 怎么用

```bash
go test ./...
go build -o green-slice ./cmd/green-slice
green-slice init --yes
```

`init --yes` 在 git 仓库里安装 `.git/hooks/pre-commit`，并写入 `.cursor/rules/green-slice.mdc`。`--no-hook` 只写规则。询问时回答 `n` 或直接回车，也不安装 hook。已有别人的 pre-commit 时不覆盖，退出码是 2。

先 `init`，再 `verify`。`init` 会新写 `.cursor/rules/green-slice.mdc`。如果先验收再安装，这条新文件会让路径集合和回执不一致，hook 会把回执判成过期。那时再运行一次 `verify` 即可。

插件在 `cursor-plugin/`。`mcp.json` 启动 `green-slice mcp`。工具名是 `detect`、`verify`、`receipt`。`verify` 的 `slice` 必填。

## hook 何时拒绝

有未提交改动时才看回执。拒绝这三种情况，退出码 2，错误里写下一步：

- 没有 `.green-slice/receipt.json`
- `result` 是 `fail`
- 回执过期：`git_head` 与当前 `HEAD` 不同，当前 `git status` 的路径集合与 `files_changed` 不同，或 `content_hash` 与工作区内容不同。两边都还没有 commit 时，`git_head` 同为 null，不因此拒绝第一次提交。

新鲜的 `unverified` 可以提交。工作区干净时直接放行。hook 不跑测试。git 命令超过 15 秒会失败，避免卡住提交。

验收之后如果还是那些路径、只是文件内容变了，第三周的回执会用 `content_hash` 拒绝提交。见 [week-3.md](week-3.md)。

`init` 用 `git rev-parse --git-path hooks` 决定安装目录。设置了 `core.hooksPath` 时，git 会把这个路径指到该目录，不会写进不生效的 `.git/hooks`。`.git` 是文件的 worktree 也装到 git 实际使用的 hooks 目录。

安装时把当时解析到的 `green-slice` 绝对路径写进 hook。解析失败时才调用 PATH 里的 `green-slice`，并提示把命令加入 PATH。

## 复测账里已经改的

- 配置里的 `test` 与探测默认不同，或探测根本没有默认命令时，`--files` 不替换这条命令。命令恰好是 `pytest` 时仍只追加路径。回归在 `TestVerifyKeepsHandwrittenWhenNoLockfile`。
- jest / vitest 只在 `node_modules/.bin/` 里有对应文件时才缩窄，命令指向这个本地二进制，不用 `npx`。
- `TestRunSuccess` 的超时放宽到 5 秒。
- README 写明验收命令不经过 shell，不支持 `&&`、管道、环境变量前缀和 glob。
- `--slice` 后面如果紧跟另一个参数（例如 `--json`），会报用法错误，不再把那个参数当成意图。
- `node_modules/.bin` 里的 jest 或 vitest 必须带执行位。同名但不可执行的文件不会被当成运行器。

## 这一周故意没改

- git 仓库里的 `files_changed` 仍只来自 `git status`，`--files` 不改这份列表。
- `writeAtomic` 仍使用固定的 `.tmp` 文件名。
- 命令启动失败仍是 `unverified` / `detect_failed`。加上 `--allow-unverified` 时退出码仍是 0。
- 许可和模块路径保持原样。
- `verify` 仍只跑 `test`，不跑 `lint`。
- MCP 只使用协议版本 `2024-11-05`。客户端发来别的版本时，响应仍是这个版本，不原样回声。
