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

## 还没碰到

探测不准、缩窄误判、环境性测试失败、回执或 hook 文案不清。这次没有碰到，不改代码。
