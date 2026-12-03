[English](troubleshooting.md) | 简体中文

# 排错与常见问题

这些是从真实仓库（Click、itsdangerous、ohash、dsh-interpret）上跑 green-slice 提炼出来的实用笔记。面向用户的 CLI、hook、MCP、Skill 和 Cursor 规则文案已是英文。中文文档与 week 留档仍是中文；留档引用的是当天跑出来的原文。[#20](https://github.com/green-slice/green-slice/issues/20) 覆盖了这项工作。方法本身见 [README](../README.zh-CN.md)，可跑的示例见 [docs/examples.zh-CN.md](examples.zh-CN.md)。

## 探测出来的命令不是我想要的

`detect` 只读仓库里已经有的东西，不会安装任何依赖。

- **Python。** 有可执行的 `.venv/bin/pytest` 或 `venv/bin/pytest` 时，用这个本地文件，不改成会安装依赖的 `uv run` 或 `poetry run`。没有本地文件时仍写 `pytest`，并在说明里写明没有执行安装。只认 Unix 的 `bin/pytest`，不认 Windows 的 `Scripts\pytest.exe`。
- **Node。** `detect` 读 `package.json` 里的 `test` 脚本。像 `node scripts/test.mjs` 这样的自定义脚本会原样记下（`pnpm test` / `npm test`），green-slice 不会去猜里面用的是哪个测试器。
- **手写命令永远优先。** 你自己在 `.green-slice.yml` 里写了 `test:`，`detect` 就保留它，除非你加 `--force`。

探测看起来不对时，直接改 `.green-slice.yml`。回执里记的是真正跑过的命令，随时能核对到底执行了什么。

## 测试失败了，但看起来是环境问题

`fail` 回执表示测试命令以非零码退出。这不一定是你这次改动引入的回归——有时是环境没备齐。两个真实例子：

- **Click 的分页器测试。** 全量 `pytest` 跑完是 2604 通过、24 失败，全部在 `tests/test_utils/test_echo_via_pager.py`。失败来自分页器环境，不是探测或缩窄错误。没有因此改 green-slice。
- **ohash 缺 `dist`。** 浅克隆没有构建产物。`src/hash.ts` 从包名 `ohash/crypto` 导入，`package.json` 把它指到 `./dist`，所以 `hash` 和 `serialize` 测试报 `Cannot find package 'ohash/crypto'`。本机 `pnpm build` 之后，同一条缩窄命令就通过了。在 `.green-slice.yml` 里设 `allow_full_build: true` 后，verify 会在 test 前跑包管理器的 build 并记进回执——这条可选策略下不必再手记那次构建。

怎么从回执读这件事：

- 失败细节**不在**回执的 `notes` 里，而在测试日志 `.green-slice/logs/latest.log`。`notes` 只放探测/缩窄的备注。
- 回执仍然如实写 `result: fail` 和命令真实的 `exit_code`。green-slice 不会把环境性失败软化成 pass——由你决定是修环境（构建、装缺的工具）再跑 `verify`，还是当成已知的环境限制记下来。
- 用 `--files` 缩窄有助于判断失败到底在你改的文件里，还是在套件别处。

## 安装与构建策略

`allow_install` 和 `allow_full_build` 默认 false。verify 不会臆造包管理器。`allow_install: true` 时：

- Node（`npm` / `pnpm` / `yarn` / `bun`）：只有缺少 `node_modules/` 才跑 `{pm} install`。
- Python 的 `poetry` / `uv`：只有既没有 `.venv/` 也没有 `venv/` 时才跑 `poetry install` 或 `uv sync`。

`allow_full_build: true` 且 `package.json` 有 `build` 脚本时，verify 在 test 前跑 `{pm} run build`（或 `yarn build` / `bun run build`）。两步都进 `commands` 并写备注。schema 仍是 2。打开这些开关可能为安装联网——这正是显式 opt-in 的含义。

## 跑 lint

`verify` 默认仍然只跑 `test`。配置（或探测）里有 `lint` 时，回执备注会提示可用。加上 `--lint`（或 MCP 的 `lint: true`）会在 test 之后再跑这条命令。两条命令都进回执；任一非零退出则 `result` 为 `fail`。加了 `--lint` 却没有 lint 命令时，退出码 2、不写回执——先 `detect` 或手写 `lint:`。schema 仍是 2：lint 只是既有 `commands` 数组里的又一条。

## `--files` 缩窄到底支持什么

`verify --files <路径>` 会尽量只跑相关测试，而不是整套。它刻意保守：

- **配置里的 `narrow` 模板**（优先级最高）：在 `.green-slice.yml` 写 `narrow:`，并用 `{files}` 占位，例如 `narrow: node scripts/test.mjs {files}`。有 `--files` 时，`{files}` 换成空格分隔、已加引号的文件列表。备注：`Narrowed with the configured narrow template.` `detect` 不会自动生成这个键；`--force` 会保留手写的 `narrow`。没有 `{files}` 时忽略模板，继续用下面的规则。
- **pytest**（含 `.venv/bin/pytest` / `venv/bin/pytest`）：把文件路径追加到命令后面。备注：`Appended --files to pytest.`
- **jest / vitest**：本机 `node_modules/.bin/jest` 或 `node_modules/.bin/vitest` 可执行时，缩窄到它。备注：`Narrowed to the local vitest binary from --files. Did not use npx.` 回执里记的是这个二进制的**绝对路径**；台账为了好读写成相对形式。
- **其余一律安全退回。** 没有 `narrow` 模板时，自定义 Node 测试脚本（`node scripts/test.mjs`）没法可靠缩到单文件，于是保留默认命令，并备注 `Could not reliably narrow to one file. Fell back to the default test command.`

不能缩窄时，全量命令照样跑，验收仍然诚实，只是没有提速。

## 回执里列了几百个 `.venv/` 文件

`files_changed` 覆盖仓库里所有脏路径，包括未跟踪文件。如果目标仓库的 `.gitignore` 没有忽略 `.venv/`，新建的虚拟环境可能给回执（以及内容哈希）加上上千条。

- 这是正确行为——未跟踪文件就是真实改动——只是很吵。见 [#27](https://github.com/green-slice/green-slice/issues/27)。
- **Python ≥ 3.13** 会自动写一个内容为 `*` 的 `.venv/.gitignore`，git 于是忽略整个目录，问题消失。较老的 Python 或部分 `uv` 版本不会生成这个文件。
- 处理：把 `.venv/`（或你的环境目录）加进仓库的 `.gitignore`。green-slice 不会悄悄排除未跟踪目录，因为那会把真实的未跟踪文件从回执里藏掉。
- `detect`（以及 `verify` 从探测抄来的备注）会在 `.venv/`、`venv/` 或 `node_modules/` 存在且未被忽略时提示：`Found unignored .venv/ in the work tree. Add it to .gitignore…`

另外，`.green-slice/` 本身永远不进脏路径，所以写回执不会把自己算进去。

## hook 为什么拒绝了我的提交？

`hook pre-commit` 拿回执和当前工作区比对。退出码 2 表示拒绝，文案会告诉你是哪一项没过：

| 文案 | 含义 | 下一步 |
| --- | --- | --- |
| `No receipt. Commit rejected.` | 还没有回执 | 先运行 `green-slice verify --slice "…"` |
| `Receipt result is fail. Commit rejected.` | 回执是 `fail` | 只修这一小步，再跑 `verify` |
| `Receipt is stale: file contents differ from verification` | 验收之后内容变了，或回执没有内容哈希 | 重新跑 `verify` |
| `Receipt is stale: HEAD or the changed files do not match` | HEAD 或脏路径集合变了 | 重新跑 `verify` |

工作区匹配的新鲜 `pass`（或新鲜 `unverified`）回执会打印 `The receipt is still valid. Commit allowed.`，退出码 0。工作区干净（没有未提交改动）时不看回执，直接放行。`fail` 检查排在过期检查之前，所以即使你已经把失败的改动还原，`fail` 回执仍会被拒。

## hook 找不到我的回执

`verify` 和 hook 都在所给目录下读写 `.green-slice/receipt.json`。在子目录里验收会把回执写到那里，仓库根的 hook 读不到。在仓库根运行，或用 `--cwd` 指向仓库根。

## 接下来看哪里

- 真实的 `pass`/`fail` 回执和 hook 拒绝：[docs/week-3.md](week-3.md) 与 [docs/week-5.md](week-5.md)（中文台账）。
- 日用摩擦里已有代码修复的：[#27](https://github.com/green-slice/green-slice/issues/27)（`.venv` 脏路径噪音——detect 会提示；回执仍如实列出路径）。