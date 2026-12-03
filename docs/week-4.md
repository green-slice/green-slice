> Process journal, kept in Chinese. For the English overview, see the [README](../README.md).

# 第四周：让别人装得上

目标是把安装方式、对比演示和公开示例补齐，让别人拿到仓库就能跑。这一周三步分别落在 [#10](https://github.com/green-slice/green-slice/pull/10)、[#11](https://github.com/green-slice/green-slice/pull/11)、[#13](https://github.com/green-slice/green-slice/pull/13)，叠在一起从下往上合并。

## 第一步：写明用 Go 1.22 从源码编译

安装路径定为源码编译，不附带预编译二进制：

```bash
go build -o green-slice ./cmd/green-slice
```

`go.mod` 写明 Go 1.22。把生成的 `green-slice` 放到 `PATH` 里，后面的命令就能直接写 `green-slice`。平台支持 macOS 与 Linux；Windows 暂不支持，进程组超时依赖 Unix 系统调用。这一版没有发布二进制，也没有上注册表。

## 第二步：三个可复制运行的公开示例

三个目录都在 green-slice 自己的仓库里，克隆后按 [docs/examples.zh-CN.md](examples.zh-CN.md) 就能跑：

- `testdata/node-pass`：`test` 脚本是 `node -e "process.exit(0)"`。`detect` 写 `test: npm test`，`verify` 结果 `pass`，退出码 0。
- `testdata/node-fail`：`test` 脚本是 `node -e "process.exit(1)"`。`verify` 结果 `fail`，退出码 1，stderr 要求只修这一小步再跑 `verify`。
- `testdata/python-pass`：没有 pytest，验收命令来自 Makefile 的 `test` 目标，实际是 `python3 -m unittest`。`detect` 写 `test: make test`，`verify` 结果 `pass`，退出码 0。

这些目录属于 green-slice 自己的 git 仓库，脏路径会带上整个工作区，所以示例页不贴一份会随工作区变化的完整回执，只写权威的 `detect` / `verify` 结果。

## 第三步：有验收和没有验收的短对比

用 `node-fail` 做一两分钟能看完的对比：

- 没有 green-slice 时，`npm test` 失败，对话仍然可以在测试是红的时候说「做完了」，没有东西拦住这句话。
- 有 green-slice 时，`verify` 结果是 `fail`、退出码 1，这一步不能结束，下一步是只修这一小步再跑 `verify`。

真实仓库上的 `pass` 回执，以及验收后只改文件内容、hook 拒绝提交，仍指向 [docs/week-3.md](week-3.md) 的「在 Click 上跑通」，不在这一页重复。

## 留档

两个留档项（`--slice=-文本`、读取 hooks 目录时的 git 超时）这一周没动。安装、示例、对比三步合并后，第四周收尾。