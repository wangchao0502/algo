# 在线判题练习区（独立 Go 模块）

这个目录用于 `LeetCode.vscode-leetcode` 扩展拉取的题目代码，与主工程的 70 道题分开：

- 主工程：`problems/`，用于本地读题、编码、编译、测试和调试；运行 `go test ./...` 会测试这里。
- 练习区：`playground/leetcode-cn/<题目编号>/`，由 LeetCode 扩展生成，用于在线 Test / Submit。

`playground/go.mod` 让这个目录成为独立的 Go 模块，因此主工程的全量测试不会误编译扩展生成的模板代码。

使用步骤见 [力扣插件联动说明](../docs/leetcode-integration.md)。不要把 Cookies、Token 或账号登录文件放进这个目录。
