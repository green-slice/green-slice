# 示例回执

以下三份与 `schemas/receipt.schema.json` 对齐，供实现时对照。`repo_root` 只是示例路径。

## 通过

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

## 失败

```json
{
  "schema_version": 2,
  "slice": "给登录接口加上限流",
  "repo_root": "/path/to/repo",
  "created_at": "2026-11-27T16:05:00+08:00",
  "git_head": "abc1234",
  "files_changed": [
    { "path": "src/auth/login.ts", "action": "modified" }
  ],
  "content_hash": "0000000000000000000000000000000000000000000000000000000000000000",
  "commands": [
    {
      "cmd": "npm test -- src/auth/login.test.ts",
      "cwd": ".",
      "exit_code": 1,
      "duration_ms": 3800,
      "timed_out": false
    }
  ],
  "result": "fail",
  "unverified_reason": null,
  "notes": []
}
```

## 无测试命令

```json
{
  "schema_version": 2,
  "slice": "补充一处文案修改",
  "repo_root": "/path/to/repo",
  "created_at": "2026-11-27T16:10:00+08:00",
  "git_head": "abc1234",
  "files_changed": [
    { "path": "README.md", "action": "modified" }
  ],
  "content_hash": "0000000000000000000000000000000000000000000000000000000000000000",
  "commands": [],
  "result": "unverified",
  "unverified_reason": "no_test_command",
  "notes": ["未在 package.json、pyproject.toml 或 Makefile 中发现可用的测试命令。"]
}
```
