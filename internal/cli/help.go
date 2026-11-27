package cli

const rootHelp = `green-slice — 对当前仓库做小步验收

用法:
  green-slice [--cwd DIR] [--json] [--timeout SEC] <命令> [参数]

命令:
  detect     探测测试与检查命令，写入 .green-slice.yml
  verify     运行 test 并写出回执
  receipt    打印最近一次回执
  init       安装 Git hook（第二周实现）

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
第一周 verify 只运行 test；lint 会写入配置，留给第二周。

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
  --slice TEXT          必填。这一小步的一句话意图
  --files A,B           逗号分隔的文件。能缩窄才缩窄：命令恰好是 pytest 时追加路径；
                        仓库声明了 jest 或 vitest 时改用对应的单文件命令。
                        判断不了就跑默认 test，并在回执 notes 里说明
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

const initHelp = `green-slice init — 安装可选 Git hook（第二周实现）

用法:
  green-slice init

第一周不会安装 hook，也不会写 Cursor 插件文件。
调用它会说明「第二周实现」并以退出码 2 结束，避免看起来像已经装好。

成功示例:
  （第二周才会有。）

失败示例:
  green-slice init
  # 退出码 2。下一步：本周直接使用 detect、verify、receipt

下一步:
  green-slice detect
`
