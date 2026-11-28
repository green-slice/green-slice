> Process journal, kept in Chinese. For the English overview, see the [README](../README.md).

# 第五周：真实项目日用台账

对应 [#17](https://github.com/jinchezuo/green-slice/issues/17)。Click 只是试跑。这一页只记真实发生的 `detect`、`verify` 和 hook，不补写没跑过的回执。

## 记法

- 一次一行。时间用香港时间。
- 仓库只写公开 remote 或占位名，不写本机绝对路径。
- `content_hash` 和 `repo_root` 用占位，不抄本机值。
- 摩擦另开 issue，这里只留链接。不在这一页里改探测规则。

## 台账

| 时间（香港） | 仓库 | 做了什么 | 结果 | 备注 |
| --- | --- | --- | --- | --- |
| 2026-11-29 01:19 | 还没有 | 开台账 | 没有试跑 | 云环境读不到手头的 JavaScript 项目。下一次记真实的 detect / verify。 |
| 2026-11-29 01:22 | [jinchezuo/dsh-interpret](https://github.com/jinchezuo/dsh-interpret) `2f0ac54` | `detect`，再 `verify --slice "在 dsh-interpret 上试跑探测到的测试"` | `pass`，退出码 0 | 浅克隆。没有改这个仓库，也没有推送。 |
| 2026-11-29 01:38 | 同上 | `verify --slice "只验收 text 这一份测试" --files test/text.test.mjs` | `pass`，退出码 0 | 命令仍是 `pnpm test`。备注写了无法缩窄。 |
| 2026-11-29 01:39 | 同上 | 验收后只改 `test/text.test.mjs` 的一行注释，再跑 `hook pre-commit` | 退出码 2 | 文案是内容与验收时不一致。注释已还原，没有提交，也没有推送。 |

`detect` 写出 `test: pnpm test`，语言 `node`，包管理器 `pnpm`。`verify` 跑的就是 `pnpm test`，15954 毫秒，退出码 0。当时的脏路径只有这次探测写出的 `.green-slice.yml`。随后 `hook pre-commit` 退出码 0：回执是新鲜的 `pass`，允许提交。

回执里的 `repo_root` 和 `content_hash` 用占位：

```json
{
  "schema_version": 2,
  "slice": "在 dsh-interpret 上试跑探测到的测试",
  "repo_root": "<dsh-interpret>",
  "created_at": "2026-11-28T17:22:49Z",
  "git_head": "2f0ac54d2265bb179daae6294c549db168b2d3ad",
  "content_hash": "<64位十六进制>",
  "files_changed": [
    { "path": ".green-slice.yml", "action": "added" }
  ],
  "commands": [
    {
      "cmd": "pnpm test",
      "cwd": ".",
      "exit_code": 0,
      "duration_ms": 15954,
      "timed_out": false
    }
  ],
  "result": "pass",
  "unverified_reason": null,
  "notes": []
}
```

第二次验收的回执（`repo_root` 和 `content_hash` 用占位）：

```json
{
  "schema_version": 2,
  "slice": "只验收 text 这一份测试",
  "repo_root": "<dsh-interpret>",
  "created_at": "2026-11-28T17:38:44Z",
  "git_head": "2f0ac54d2265bb179daae6294c549db168b2d3ad",
  "content_hash": "<64位十六进制>",
  "files_changed": [
    { "path": "test/text.test.mjs", "action": "modified" },
    { "path": ".green-slice.yml", "action": "added" }
  ],
  "commands": [
    {
      "cmd": "pnpm test",
      "cwd": ".",
      "exit_code": 0,
      "duration_ms": 14410,
      "timed_out": false
    }
  ],
  "result": "pass",
  "unverified_reason": null,
  "notes": [
    "无法可靠缩窄到单文件，已退回默认测试命令。"
  ]
}
```

`pnpm test` 会跑 `test/` 下全部 `*.test.mjs`。`--files test/text.test.mjs` 没有附到命令上，14410 毫秒跑的仍是全量。这是这次碰到的摩擦，先记在这里，不在这一页改探测规则。

把那行注释再改一次之后，`hook pre-commit` 退出码 2，原文是：

```text
回执已过期：文件内容与验收时不一致，或回执还没有内容哈希，拒绝提交。下一步：重新运行 green-slice verify --slice "只验收 text 这一份测试"
```

注释还原后，脏路径只剩 `.green-slice.yml`，和回执里的两条路径对不上。再跑一次 hook，仍是退出码 2，原文变成「HEAD 或改动文件与现在的工作区不一致」。`test/text.test.mjs` 与 `2f0ac54` 一致，`git diff` 为空。远端 `dsh-interpret` 没有新提交。

## 还没碰到

探测把测试命令认错、环境性测试失败、回执或 hook 文案看不懂。这三次都没有碰到。
