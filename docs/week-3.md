> Process journal, kept in Chinese. For the English overview, see the [README](../README.md).

# 第三周第一步：内容哈希

目标：验收之后如果还是那些路径、只改了文件内容，hook 不再放行。这一步不跑真仓库，也不改 `--slice=-文本` 和读取 hooks 目录时的 git 超时。

## 回执

`schema_version` 现在是 2。新增必填字段 `content_hash`，是 64 位小写十六进制。它是脏路径清单的 SHA-256，不是 `git diff` 的文本。

清单在测试命令结束之后才计算，所以测试自己写入的快照或生成文件算进回执。路径相对仓库根：从子目录运行时用 `git rev-parse --show-toplevel` 拼接，不相对当前目录。

清单按路径排序。每一条记下路径、动作、文件模式和内容哈希：

- 普通文件哈希工作区里的字节。模式用完整权限位，所以 `0644` 改成 `0664` 也会变哈希；git 本身只关心可执行位。
- 符号链接哈希链接目标，不跟随到目标文件。
- 子模块是目录。哈希它的 `HEAD`，再对里面的脏文件用同一套字节算法递归计算。进入子仓库时去掉继承的 `GIT_INDEX_FILE`、`GIT_DIR`、`GIT_WORK_TREE` 和 `GIT_COMMON_DIR`，避免 `git commit` 的 pre-commit 环境把父仓库的 index 带进子模块。
- 已删除的路径用固定标记 `deleted`。
- `.green-slice/` 仍不进入清单，所以写回执不会把自己算进去。

没有 git 的目录，对 `--files` 列出的文件用同一算法。

## hook

有未提交改动时，除了原来的 `HEAD` 和路径集合，还要比 `content_hash`。不一致、或回执仍是没有这个字段的第 1 版，退出码都是 2，并要求重新运行 `green-slice verify --slice "..."`。内容没变时，两边 `git_head` 都是 null 的空仓库仍可以第一次提交。

工作区干净时不看回执，直接放行。

`verify` 和 hook 都在所给目录下读写 `.green-slice/receipt.json`。在子目录里验收会把回执写到那个子目录，仓库根的 hook 读不到。在仓库根运行，或用 `--cwd` 指向仓库根。

## 在 Click 上试跑

本机 `~/Projects/click` 的 remote 是 `https://github.com/pallets/click.git`。云环境读不到那份工作区，试跑用的是这个 remote 的浅克隆，提交 `08b803cf32ceb2ae6a772c62d5da42757a897d44`。没有改 Click 自己的代码。

`detect` 认出 Python、`uv` 和 `pytest`。仓库里没有 `.venv`，`PATH` 里也没有 `pytest`。`verify` 的结果是 `unverified` / `detect_failed`，退出码 2。命令没有启动，所以没有碰到单文件缩窄或超时。随后 `hook pre-commit` 退出码 0：回执是新鲜的 `unverified`，按现有规则放行，不是漏拦。`--slice=-文本` 和 hooks 目录的 git 超时这次也没碰到。

这次补上的说明：有 `uv.lock`、`poetry.lock` 或 `Pipfile.lock`，但没有可执行的 `.venv/bin/pytest` 或 `venv/bin/pytest` 时，仍不安装依赖，并写明没有改成 `uv run` 或 `poetry run`。本地虚拟环境里已经有可执行的 pytest 时，默认命令改成这个文件。只认 Unix 的 `bin/pytest`，不认 Windows 虚拟环境的 `Scripts\pytest.exe`。`verify --files` 会把文件路径追加到 `pytest`、`.venv/bin/pytest` 和 `venv/bin/pytest` 后面；带参数的命令仍不缩窄。

回执里的 `repo_root` 换成了占位路径：

```json
{
  "schema_version": 2,
  "slice": "在 Click 仓库上试跑探测到的测试",
  "repo_root": "<click>",
  "created_at": "2026-11-28T11:32:25Z",
  "git_head": "08b803cf32ceb2ae6a772c62d5da42757a897d44",
  "content_hash": "<64位十六进制>",
  "files_changed": [
    { "path": ".green-slice.yml", "action": "added" }
  ],
  "commands": [
    {
      "cmd": "pytest",
      "cwd": ".",
      "exit_code": null,
      "duration_ms": 0,
      "timed_out": false
    }
  ],
  "result": "unverified",
  "unverified_reason": "detect_failed",
  "notes": [
    "发现 uv.lock，只记录环境，不执行安装。",
    "默认测试命令是 pytest，但没有可执行的 .venv/bin/pytest 或 venv/bin/pytest。没有执行安装，也没有改成会安装依赖的 uv run 或 poetry run。",
    "无法启动命令 \"pytest\"：exec: \"pytest\": executable file not found in $PATH。下一步：确认命令存在，或在 .green-slice.yml 里改掉 test。"
  ]
}
```

`content_hash` 跟那次工作区绑定，换一台机器会不同，上面用占位符，不要照抄。

## 在 Click 上跑通

同一份浅克隆上另外建了 `.venv`，并装上 Click 和 pytest。这一步是试跑前的环境，不是 green-slice 执行的安装。`detect` 的默认命令是 `.venv/bin/pytest`。

`verify --slice "试跑 Click 的一个测试" --files tests/test_parser.py` 退出码 0，结果 `pass`。命令是 `.venv/bin/pytest tests/test_parser.py`，174 毫秒，退出码 0。为了让测试文件先进入脏路径，验收前在 `tests/test_parser.py` 末尾加了一行注释；这只存在于这次克隆里。

回执里的 `repo_root` 和 `content_hash` 仍是占位：

```json
{
  "schema_version": 2,
  "slice": "试跑 Click 的一个测试",
  "repo_root": "<click>",
  "created_at": "2026-11-28T11:48:15Z",
  "git_head": "08b803cf32ceb2ae6a772c62d5da42757a897d44",
  "content_hash": "<64位十六进制>",
  "files_changed": [
    { "path": "tests/test_parser.py", "action": "modified" },
    { "path": ".green-slice.yml", "action": "added" }
  ],
  "commands": [
    {
      "cmd": ".venv/bin/pytest tests/test_parser.py",
      "cwd": ".",
      "exit_code": 0,
      "duration_ms": 174,
      "timed_out": false
    }
  ],
  "result": "pass",
  "unverified_reason": null,
  "notes": [
    "发现 uv.lock，只记录环境，不执行安装。",
    "已把 --files 附加到 pytest。"
  ]
}
```

随后只改了那行注释的文字，路径集合没变。`hook pre-commit` 退出码 2：

```text
回执已过期：文件内容与验收时不一致，或回执还没有内容哈希，拒绝提交。下一步：重新运行 green-slice verify --slice "试跑 Click 的一个测试"
```

同一环境下不带 `--files` 的 pytest 约 3.6 秒结束：2604 通过，24 个失败都在 `tests/test_utils/test_echo_via_pager.py`，是分页器环境，不是探测或缩窄错误。没有因此改 green-slice。`--slice=-文本` 和 hooks 目录的 git 超时这次仍没碰到。
