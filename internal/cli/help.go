package cli

const rootHelp = `green-slice — 对当前仓库做小步验收

用法:
  green-slice [--cwd DIR] [--json] [--timeout SEC] <命令> [参数]

命令:
  detect     探测测试与检查命令，写入 .green-slice.yml
  verify     运行 test 并写出回执
  receipt    打印最近一次回执
  init       写入兜底规则，并可选安装 Git hook
  hook       给 pre-commit 用，检查最近一张回执
  mcp        在标准输入输出上提供 detect、verify、receipt

全局参数:
  --cwd DIR       项目根目录，默认当前目录。没有 git 也可以。
  --json          机器可读 JSON 打到标准输出
  --timeout SEC   单条命令超时。秒数（60）或时长（500ms、1m）。默认 60 秒，
                  并覆盖配置里的 timeout_seconds
  -h, --help      显示帮助

退出码:
  0  验收 pass，或带 --allow-unverified 的 unverified
  1  验收 fail
  2  用法错误、内部错误，或未经允许的 unverified

成功示例:
  green-slice detect
  green-slice verify --slice "给登录接口加上限流"

失败示例:
  green-slice verify
  # 退出码 2。下一步：加上 --slice

  green-slice verify --slice "修复计算错误"
  # 测试失败时退出码 1，回执 result 为 fail。
  # 下一步：只修这一小步，然后重新运行同一条 verify

下一步:
  在项目根目录运行 green-slice detect
`

const detectHelp = `green-slice detect — 探测当前仓库已有的测试和检查命令

用法:
  green-slice detect [--force]

参数:
  --force    重建 test、lint 和 detected。默认保留已写的 test / lint。
             timeout_seconds、allow_install、allow_full_build 都会保留。

探测只读仓库里的文件，不访问网络，也不安装依赖。
verify 只运行 test；lint 会写入配置，这一版不执行。

成功示例:
  green-slice detect
  # 打印「默认会跑什么」和「还发现了什么」，并写入 .green-slice.yml

  green-slice --json detect
  # 标准输出是 JSON，字段含 test、lint、test_candidates

失败示例:
  green-slice detect --force
  # 会覆盖你手写的 test。若不希望覆盖，去掉 --force 再跑一次。

下一步:
  看完探测结果后运行 green-slice verify --slice "这一小步要做什么"
`

const verifyHelp = `green-slice verify — 按 .green-slice.yml 运行 test，并写出回执

用法:
  green-slice verify --slice TEXT [--files A,B] [--allow-unverified]

参数:
  --slice TEXT          必填。这一小步的一句话意图。文本以 - 开头时写成 --slice=-文本
  --files A,B           逗号分隔的文件。命令是 pytest，或路径最后一段是 pytest 时追加路径。
                        jest / vitest 只在 node_modules/.bin 里已有二进制时改用本地命令，不用 npx。
                        手写 test 与探测默认不同时不替换。判断不了就跑默认 test，并在 notes 里说明
  --allow-unverified    结果仍是 unverified，但退出码为 0

成功示例:
  green-slice verify --slice "给登录接口加上限流"
  # 测试通过时退出码 0，回执 result 为 pass

  green-slice --json --timeout 30 verify --slice "给登录接口加上限流" --allow-unverified
  # 标准输出是符合 schemas/receipt.schema.json 的回执

失败示例:
  green-slice verify
  # 退出码 2。下一步：加上 --slice

  green-slice verify --slice "修复计算错误"
  # 有命令非零退出时退出码 1，result 为 fail。
  # 下一步：只修这一小步，然后重新运行同一条 verify

  green-slice verify --slice "补充一处文案修改"
  # 没有测试命令时退出码 2，result 为 unverified，unverified_reason 为 no_test_command。
  # 下一步：补上测试，或显式加上 --allow-unverified

回执写在 .green-slice/receipt.json。命令输出截断后写在 .green-slice/logs/latest.log。
`

const receiptHelp = `green-slice receipt — 打印最近一次回执

用法:
  green-slice receipt

成功示例:
  green-slice receipt
  # 打印 .green-slice/receipt.json

  green-slice --json receipt
  # 同样是这份 JSON，方便 MCP 或 hook 读取

失败示例:
  green-slice receipt
  # 还没有回执时退出码 2。
  # 下一步：先运行 green-slice verify --slice "这一小步要做什么"

下一步:
  若回执是 fail，只修这一小步后再 verify。不要扩大范围。
`

const initHelp = `green-slice init — 写入兜底规则，并可选安装 Git hook

用法:
  green-slice init [--yes | --no-hook]

不复制 Cursor 插件。插件由 Cursor 加载本仓库的 cursor-plugin/。
init 只写入 .cursor/rules/green-slice.mdc。没有 hook 时，这条规则可以被忽略。

参数:
  --yes       在 git 仓库里安装 pre-commit，不询问
  --no-hook   只写规则，不安装 hook

已有别人的 pre-commit 时不覆盖，退出码 2。

成功示例:
  green-slice init --yes
  # 写入规则，并安装会调用 green-slice hook pre-commit 的 hook

  green-slice init
  # 询问是否安装。回答 n 或直接回车：只写规则，退出码 0

失败示例:
  green-slice init --yes
  # 若 .git/hooks/pre-commit 已是别的脚本，退出码 2，文件保持原样。
  # 下一步：把 green-slice hook pre-commit 加进现有 hook，或移走该文件后再 --yes

下一步:
  改完代码后运行 green-slice verify --slice "这一小步要做什么"
`

const hookHelp = `green-slice hook pre-commit — 提交前检查最近一张回执

用法:
  green-slice hook pre-commit

有未提交改动时，下面三种情况拒绝提交，退出码 2：
  没有回执
  回执 result 是 fail
  回执过期：HEAD 变了，或改动文件集合与回执不一致

新鲜的 unverified 放行。工作区干净也放行。这个命令不跑测试。

成功示例:
  green-slice hook pre-commit
  # 回执仍然有效，退出码 0

失败示例:
  green-slice hook pre-commit
  # 没有回执时退出码 2。
  # 下一步：green-slice verify --slice "这一小步要做什么"
`

const mcpHelp = `green-slice mcp — 给 Cursor 插件用的 MCP 服务

用法:
  green-slice mcp

从标准输入读取 JSON-RPC。每条消息是一行 JSON，消息内部不能再换行。读端仍接受旧的 Content-Length 帧。
工具只有 detect、verify、receipt，内部调用同一条 CLI 逻辑，不另跑一套测试。
verify 的 slice 必填。单条命令默认 60 秒超时。

成功示例:
  green-slice mcp
  # 由 Cursor 按 mcp.json 启动。verify 返回的文本是回执 JSON

失败示例:
  green-slice mcp --cwd /tmp
  # mcp 不接受业务参数，cwd 放在工具参数里。退出码 2。
  # 下一步：运行 green-slice mcp，不要加其它参数
`
