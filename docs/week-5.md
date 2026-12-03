> Process journal, kept in Chinese. For the English overview, see the [README](../README.md).

# 第五周：真实项目日用台账

对应 [#17](https://github.com/green-slice/green-slice/issues/17)。Click 只是试跑。这一页只记真实发生的 `detect`、`verify` 和 hook，不补写没跑过的回执。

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
| 2026-11-29 02:47 | 同上 | 把一条断言临时改错，再 `verify --slice "确认英文判断仍把学术句子当成英文"` | `fail`，退出码 1 | 命令仍是 `pnpm test`，14363 毫秒。断言已还原。随后 hook 因 fail 拒绝，退出码 2。 |
| 2026-11-29 02:48 | [pallets/click](https://github.com/pallets/click) `08b803c` | `verify --slice "只验收 Click 的 parser 测试" --files tests/test_parser.py` | `pass`，退出码 0 | 命令是 `.venv/bin/pytest tests/test_parser.py`，203 毫秒。浅克隆，没有推送。 |
| 2026-11-29 02:55 | [pallets/itsdangerous](https://github.com/pallets/itsdangerous) `672971d` | 只改 `tests/test_itsdangerous/test_signer.py` 的一行注释，还没有回执，就跑 `hook pre-commit` | 退出码 2 | 文案是没有回执。浅克隆，没有推送。 |
| 2026-11-29 02:55 | 同上 | `verify --slice "先验收 signer 测试" --files tests/test_itsdangerous/test_signer.py` | `pass`，退出码 0 | 命令是 `.venv/bin/pytest tests/test_itsdangerous/test_signer.py`，166 毫秒。 |
| 2026-11-29 02:55 | 同上 | 把那行注释再改一次，再 `verify --slice "注释改过后再验一轮 signer" --files tests/test_itsdangerous/test_signer.py` | `pass`，退出码 0 | 164 毫秒，命令仍是缩窄后的 pytest。注释已还原。 |
| 2026-11-29 23:23 | [unjs/ohash](https://github.com/unjs/ohash) `764b0a3` | `verify --slice "只验收 hash" --files test/hash.test.ts` | `fail`，退出码 1 | 缩窄到本地 vitest，448 毫秒。浅克隆没有 `dist`。没有推送。 |
| 2026-11-29 23:23 | 同上 | `verify --slice "只验收 utils" --files test/utils.test.ts` | `pass`，退出码 0 | 同一条缩窄命令，433 毫秒。 |
| 2026-11-29 23:23 | 同上 | `verify --slice "只验收 serialize" --files test/serialize.test.ts` | `fail`，退出码 1 | 431 毫秒。和 hash 同一个找不到包的错误。 |
| 2026-11-29 23:24 | 同上 | 本地 `pnpm build` 之后再 `verify --slice "补上 dist 后再验收 hash" --files test/hash.test.ts` | `pass`，退出码 0 | 440 毫秒。`dist` 被仓库忽略，没有提交。 |
| 2026-11-29 23:24 | 同上 | `verify --slice "补上 dist 后再验收 serialize" --files test/serialize.test.ts` | `pass`，退出码 0 | 578 毫秒。 |
| 2026-11-29 23:24 | 同上 | `verify --slice "只验收 crypto 源码" --files test/crypto.test.ts` | `pass`，退出码 0 | 451 毫秒。不依赖 `dist`。 |
| 2026-11-29 23:47 | 同上 | `verify --slice "只验收 bundle 体积" --files test/bundle.test.ts` | `pass`，退出码 0 | 457 毫秒。同一条 vitest 缩窄。脏路径只有 `.green-slice.yml`。 |
| 2026-11-29 23:47 | 同上 | 这份 `pass` 回执上跑 `hook pre-commit` | 退出码 0 | 文案是回执仍然有效，允许提交。没有推送。 |
| 2026-11-30 17:36 | [jinchezuo/dsh-interpret](https://github.com/jinchezuo/dsh-interpret) `2f0ac54` | 本地写上 `narrow: "node --test {files}"`，再 `verify --slice "only accept the text test with narrow template" --files test/text.test.mjs` | `pass`，退出码 0 | 命令是 `node --test test/text.test.mjs`，117 毫秒。备注是 Narrowed with the configured narrow template。浅克隆，没有推送。 |
| 2026-11-30 17:57 | [pallets/itsdangerous](https://github.com/pallets/itsdangerous) `672971d` | main 已合 [#42](https://github.com/green-slice/green-slice/pull/42) 后，对未忽略的 `.venv/` 跑 `detect`，再 `verify --files tests/test_itsdangerous/test_signer.py` | `pass`，退出码 0 | detect 备注提示 unignored `.venv/`。回执 `files_changed` 1034 条（1033 条 `.venv/`），命令 `.venv/bin/pytest …`，241 毫秒。浅克隆，没有推送。 |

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

`dsh-interpret` 上这次 `fail` 的回执（`repo_root` 和 `content_hash` 用占位）：

```json
{
  "schema_version": 2,
  "slice": "确认英文判断仍把学术句子当成英文",
  "repo_root": "<dsh-interpret>",
  "created_at": "2026-11-28T18:47:56Z",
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
      "exit_code": 1,
      "duration_ms": 14363,
      "timed_out": false
    }
  ],
  "result": "fail",
  "unverified_reason": null,
  "notes": []
}
```

改的是 `test/text.test.mjs` 里一条 `assert.equal`：期望从 `true` 改成 `false`。`verify` 退出码 1，stderr 是「下一步：只修这一小步，然后重新运行 green-slice verify --slice "确认英文判断仍把学术句子当成英文"」。断言已用检出还原，`git diff` 为空。回执还留在本地浅克隆里，`hook pre-commit` 退出码 2，原文是：

```text
回执结果是 fail，拒绝提交。下一步：只修这一小步，然后重新运行 green-slice verify --slice "确认英文判断仍把学术句子当成英文"
```

Click 上这次缩窄成功的回执：

```json
{
  "schema_version": 2,
  "slice": "只验收 Click 的 parser 测试",
  "repo_root": "<click>",
  "created_at": "2026-11-28T18:48:11Z",
  "git_head": "08b803cf32ceb2ae6a772c62d5da42757a897d44",
  "content_hash": "<64位十六进制>",
  "files_changed": [
    { "path": ".green-slice.yml", "action": "added" }
  ],
  "commands": [
    {
      "cmd": ".venv/bin/pytest tests/test_parser.py",
      "cwd": ".",
      "exit_code": 0,
      "duration_ms": 203,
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

`dsh-interpret` 的 `pnpm test` 仍然不能按 `--files` 缩窄。这次缩窄成功发生在 Click：本地 `.venv/bin/pytest` 被识别，`--files tests/test_parser.py` 附了上去，203 毫秒，不是全量。两个远端都没有新提交。

itsdangerous 这次换的是新仓库，提交 `672971d`。云环境的 git 凭据读不到私人的课程仓库，所以样本用的是这个公开仓库。没有推送。

没有回执时，工作区只有那一行注释是脏的。`hook pre-commit` 退出码 2，原文是：

```text
没有回执，拒绝提交。下一步：先运行 green-slice verify --slice "这一小步要做什么"
```

第一轮验收（`repo_root` 和 `content_hash` 用占位）。`files_changed` 共 1035 条，下面只留产品路径；另外 1033 条都在 `.venv/`，因为这个仓库的 `.gitignore` 没有忽略它：

```json
{
  "schema_version": 2,
  "slice": "先验收 signer 测试",
  "repo_root": "<itsdangerous>",
  "created_at": "2026-11-28T18:55:38Z",
  "git_head": "672971d66a2ef9f85151e53283113f33d642dabd",
  "content_hash": "<64位十六进制>",
  "files_changed": [
    { "path": "tests/test_itsdangerous/test_signer.py", "action": "modified" },
    { "path": ".green-slice.yml", "action": "added" },
    { "path": ".venv/…", "action": "added", "count": 1033 }
  ],
  "commands": [
    {
      "cmd": ".venv/bin/pytest tests/test_itsdangerous/test_signer.py",
      "cwd": ".",
      "exit_code": 0,
      "duration_ms": 166,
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

上面的 `count` 不是回执字段，只是这里用来省略 `.venv` 路径。

把注释改成另一句后再验一轮，结果仍是 `pass`，退出码 0。`created_at` 是 `2026-11-28T18:55:55Z`，命令相同，164 毫秒，备注相同，脏路径仍是那两个产品文件加 1033 条 `.venv`。注释已还原，`git diff` 为空。远端没有新提交。

`.venv` 被整目录算进回执，是这次碰到的摩擦。先记在这里，不改规则。

ohash 是这次换的新仓库，提交 `764b0a3`。`detect` 写出 `test: pnpm test`，语言 `node`，包管理器 `pnpm`。`--files` 没有退回全量。回执里的命令是本机绝对路径，这里写成相对形式：`node_modules/.bin/vitest run <文件>`。备注两条都是原文：「配置里有 lint（pnpm run lint）。这一版 verify 只运行 test。」「已按 --files 缩窄为本地 vitest，未使用 npx。」脏路径只有 `.green-slice.yml`，因为 `node_modules/` 和 `dist/` 都在 `.gitignore` 里。没有推送。

没构建时，hash 和 serialize 都是 `fail`，退出码 1。`verify` 的 stderr 原文是：

```text
下一步：只修这一小步，然后重新运行 green-slice verify --slice "只验收 hash"
```

serialize 那次把 slice 换成了「只验收 serialize」。失败原因不在回执 `notes` 里，在 `.green-slice/logs/latest.log`。serialize 那次日志里的错误是（本机目录用占位）：

```text
Error: Cannot find package 'ohash/crypto' imported from <ohash>/src/hash.ts
```

`src/hash.ts` 写的是 `import { digest } from "ohash/crypto"`，而 `package.json` 把 `ohash/crypto` 指到 `./dist`。浅克隆没有 `dist`。本地跑了一次 `pnpm build` 之后，同一条缩窄命令再验 hash 和 serialize，都变成 `pass`。crypto 和 utils 直接从 `src` 引入，不依赖这次构建。

utils 那次的回执（`repo_root` 和 `content_hash` 用占位，命令里的绝对路径已改成相对形式）：

```json
{
  "schema_version": 2,
  "slice": "只验收 utils",
  "repo_root": "<ohash>",
  "created_at": "2026-11-29T15:23:53Z",
  "git_head": "764b0a3203308956ef07597612af5ad59f36c791",
  "content_hash": "<64位十六进制>",
  "files_changed": [
    { "path": ".green-slice.yml", "action": "added" }
  ],
  "commands": [
    {
      "cmd": "node_modules/.bin/vitest run test/utils.test.ts",
      "cwd": ".",
      "exit_code": 0,
      "duration_ms": 433,
      "timed_out": false
    }
  ],
  "result": "pass",
  "unverified_reason": null,
  "notes": [
    "配置里有 lint（pnpm run lint）。这一版 verify 只运行 test。",
    "已按 --files 缩窄为本地 vitest，未使用 npx。"
  ]
}
```

补上 `dist` 之后连续三轮（hash、serialize、crypto）都是缩窄后的 `pass`，备注相同，没有新的摩擦。构建产物没有进 git。

2026-11-29 23:47（香港）又跑了两轮，都没有新摩擦。`verify --files test/bundle.test.ts` 是 `pass`，退出码 0，457 毫秒。命令仍是本地 `node_modules/.bin/vitest run test/bundle.test.ts`（回执里是绝对路径）。备注仍是「配置里有 lint（pnpm run lint）。这一版 verify 只运行 test。」和「已按 --files 缩窄为本地 vitest，未使用 npx。」脏路径只有 `.green-slice.yml`。接着 `hook pre-commit` 退出码 0，原文是：

```text
回执仍然有效，允许提交。
```

`git diff` 为空。远端 ohash 没有新提交。

## 用 narrow 模板再验 dsh-interpret

2026-11-30 17:36（香港）。main 已合并 [#40](https://github.com/green-slice/green-slice/pull/40)（`1479e1c`）。浅克隆仍在 `2f0ac54`。仓库里的 `scripts/test.mjs` 会自己扫 `test/*.test.mjs`，不读命令行文件参数，所以本地配置写成：

```yaml
test: pnpm test
narrow: "node --test {files}"
```

这和脚本最终调用的 `node --test …` 一致，没有改 dsh-interpret 源码，也没有推送。`verify --files test/text.test.mjs` 退出码 0。回执（`repo_root` / `content_hash` 占位）：

```json
{
  "schema_version": 2,
  "slice": "only accept the text test with narrow template",
  "repo_root": "<dsh-interpret>",
  "created_at": "2026-11-30T09:36:16Z",
  "git_head": "2f0ac54d2265bb179daae6294c549db168b2d3ad",
  "files_changed": [
    { "path": ".green-slice.yml", "action": "added" }
  ],
  "content_hash": "<64位十六进制>",
  "commands": [
    {
      "cmd": "node --test test/text.test.mjs",
      "cwd": ".",
      "exit_code": 0,
      "duration_ms": 117,
      "timed_out": false
    }
  ],
  "result": "pass",
  "unverified_reason": null,
  "notes": [
    "Narrowed with the configured narrow template."
  ]
}
```

同一仓库上，合并前 `--files` 只能退回全量 `pnpm test`（约 14 秒）。这次缩窄后 117 毫秒。[#24](https://github.com/green-slice/green-slice/issues/24) 要的真实仓库验证有了这一条。

## 用 detect 提示再验 itsdangerous 的 .venv 噪音

2026-11-30 17:57（香港）。main 已合并 [#42](https://github.com/green-slice/green-slice/pull/42)（`d41bfa0`）。浅克隆仍在 `672971d`。仓库 `.gitignore` 不忽略 `.venv/`，本机 Python 3.12 的 `.venv` 也没有内层 `.gitignore`。`git status --porcelain -uall` 共 1036 行，其中 1033 行在 `.venv/` 下。

`detect` 退出码 0。备注原文包括：

```text
Found unignored .venv/ in the work tree. Add it to .gitignore so receipts do not list thousands of environment files. green-slice does not drop those paths from the receipt.
```

随后 `verify --files tests/test_itsdangerous/test_signer.py` 退出码 0。回执（`repo_root` / `content_hash` 占位）：

```json
{
  "schema_version": 2,
  "slice": "check detect env-noise note on itsdangerous",
  "repo_root": "<itsdangerous>",
  "created_at": "2026-11-30T09:57:48Z",
  "git_head": "672971d66a2ef9f85151e53283113f33d642dabd",
  "files_changed": [
    { "path": ".green-slice.yml", "action": "added" },
    { "path": ".venv/…", "action": "added" }
  ],
  "content_hash": "<64位十六进制>",
  "commands": [
    {
      "cmd": ".venv/bin/pytest tests/test_itsdangerous/test_signer.py",
      "cwd": ".",
      "exit_code": 0,
      "duration_ms": 241,
      "timed_out": false
    }
  ],
  "result": "pass",
  "unverified_reason": null,
  "notes": [
    "Found uv.lock. Recorded the environment only. Did not install anything.",
    "Found unignored .venv/ in the work tree. Add it to .gitignore so receipts do not list thousands of environment files. green-slice does not drop those paths from the receipt.",
    "Appended --files to pytest."
  ]
}
```

`files_changed` 实际 1034 条（1033 条 `.venv/`，外加 `.green-slice.yml`）。回执没有把环境目录藏掉，只是 detect 给出了提示。[#27](https://github.com/green-slice/green-slice/issues/27) 要的真实仓库验证有了这一条。没有往 itsdangerous 推送。

## 还没碰到

探测把测试命令认错、回执或 hook 文案看不懂。收尾这两轮也没有碰到。

## 小结

第五周用四个浅克隆看日用，都没有往那些仓库推送：`dsh-interpret` `2f0ac54`、Click `08b803c`、itsdangerous `672971d`、ohash `764b0a3`。

必测场景都有真实回执：`pass`、`fail`、没有回执时 hook 拒绝、验收后改内容 hook 拒绝、`fail` 回执 hook 拒绝、pytest 单文件缩窄、vitest 单文件缩窄、验收后再验一轮、`narrow` 模板缩窄，以及未忽略 `.venv/` 时的 detect 提示。

[#24](https://github.com/green-slice/green-slice/issues/24) 已由 [#40](https://github.com/green-slice/green-slice/pull/40) 落地并在 dsh-interpret 验证。[#27](https://github.com/green-slice/green-slice/issues/27) 已由 [#42](https://github.com/green-slice/green-slice/pull/42) 落地，并在 itsdangerous 上确认 detect 会提示、回执仍如实列出上千条 `.venv/` 路径。ohash 缺 `dist` 导致的失败与 Click 分页器同类，只留在台账里。

ohash 本地构建之后，hash、serialize、crypto、bundle，再加上这份回执上的 hook，连续五轮没有新摩擦。按 [#17](https://github.com/green-slice/green-slice/issues/17) 的停止条件，日用试跑可以收在这里。
