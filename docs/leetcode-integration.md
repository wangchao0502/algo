# 力扣插件联动说明

本工程已经把本机可配置的联动准备好：VS Code 安装了官方 Go 扩展和力扣扩展，工作区设置为中国站、Go 语言，并把插件的拉题文件隔离到独立练习目录。账号的公开解题统计也已接入。下面说明已配置了什么、你还需要亲手做哪一步，以及数据边界。

## 1. 已安装与已配置

| 项目 | 当前值 |
| --- | --- |
| 浏览器账号 | Chrome 已登录 `https://leetcode.cn/`，个人主页为 [raphael-wang](https://leetcode.cn/u/raphael-wang/) |
| VS Code Go 扩展 | `golang.go` v0.60.0 |
| VS Code 力扣扩展 | `LeetCode.vscode-leetcode` v0.18.4（扩展 ID 在扩展列表中显示为 `leetcode.vscode-leetcode`） |
| Go 工具链 | Go 1.27.5，`C:\Users\Raphael\Tools\go`；`gopls` v0.25.0、`dlv` v1.28.0 已安装 |
| 力扣端点 | `leetcode.endpoint = leetcode-cn`（扩展枚举值，对应 `https://leetcode.cn/`） |
| 默认语言 | `leetcode.defaultLanguage = golang` |
| 拉题目录 | `D:\projects\algo\playground\leetcode-cn`，独立 Go 模块，不干扰主工程测试 |
| 拉题文件 | 每题一个目录 `<题号>/solution.go`；其他语言使用 `<题号>/<题号>-<slug>.<ext>` |
| 账号公开统计 | `go run ./tools/lcsync` 读取公开 GraphQL，生成 [力扣账号快照](leetcode-profile.md) |

设置文件见 [.vscode/settings.json](../.vscode/settings.json)，任务见 [.vscode/tasks.json](../.vscode/tasks.json)。工作区还禁用了 GitHub Copilot 及内置 AI 功能，避免在练习时触发自动补全；基础语法提示和 gopls 补全仍然保留。

## 2. 你在 VS Code 中只需完成一次登录

扩展的账号登录态只能由你本人在本机完成。请按下面步骤操作：

1. 打开一个 VS Code 窗口并打开工程目录 `D:\projects\algo`。
2. 左侧活动栏会出现 **LeetCode** 图标。若没有出现，按 `Ctrl+Shift+P` 执行 `Developer: Reload Window`。
3. 按 `Ctrl+Shift+P` 输入 `LeetCode: Sign In` 并回车。
4. 选择 `Web Authorization`。浏览器会打开力扣中国站的授权页；你的 Chrome 已经登录 `raphael-wang`，确认是本人账号后按页面提示授权，回到 VS Code。
5. 若 Web Authorization 没有反应或提示失败，重新执行 `LeetCode: Sign In` 并选择 `LeetCode Cookie`。可在 Chrome 开发者工具的「网络」面板中查看任意 `leetcode.cn` 请求的 `Cookie` 请求头，整段复制到 VS Code 的隐藏输入框。不要截图、粘贴到对话中或写入工程文件。
6. 登录成功后，VS Code 状态栏/LeetCode 侧边栏会显示账号状态。之后在 LeetCode 侧边栏选择题目，双击即可拉到 `playground/leetcode-cn/<题号>/solution.go`。

> 说明：作者的浏览器会话与 VS Code 扩展的登录态是两套独立存储。本工程不会读取你的 Chrome Cookie、密码或验证码来替你登录；上面的授权或 Cookie 登录必须由本人完成。扩展 v0.18.4 较旧，力扣网页端的登录/判题接口可能随版本变化；若 Web 登录失败，Cookie 方式通常更可靠，但仍以扩展实际提示为准。

## 3. 在线拉题、测试与提交

- 在 LeetCode 侧边栏打开题目后，编辑器代码上方会出现 `Test`、`Submit` 等 CodeLens；也可以使用命令面板中的 `LeetCode: Test Solution`、`LeetCode: Submit Solution`。测试与提交会把 `playground/leetcode-cn/<题号>/solution.go` 发送到力扣，属于在线操作。
- `playground/` 有自己的 `go.mod`，因此主工程 `go test ./...` 不会编译扩展生成的模板。
- `practice/dayNN/<题号-slug>/` 是你的**本地练习区**：`solution.go` 只有主接口签名和 TODO，`solution_test.go` 已写好；它也是独立 Go 模块，填自己的答案不会覆盖参考实现，也不会影响主工程测试。具体入口见 [practice/README.md](../practice/README.md)。
- 本工程 `problems/` 下的 70 道题是**本地教材与参考答案**：每道题有独立讲解、多个解法和测试，函数包名统一为 `lcNNNN`。它不会自动同步到力扣题库编辑器；如果你要在力扣平台提交，请使用扩展拉取的 `playground` 文件，或手动把解法按力扣模板适配后提交。
- 在线判题可能要求 `package main`、特定函数签名与输入输出处理；本地包 `lcNNNN` 是为离线测试设计的，不能直接原样粘贴到力扣提交框。
- 在线 Test/Submit 会消耗力扣的提交记录并可能受平台频率限制；本工程不会自动提交。

## 4. 账号公开数据同步（已经可用）

在工程根目录执行：

```powershell
go run ./tools/lcsync
```

或在 VS Code 运行任务「工程: 同步力扣账号数据」。

- 工具读取 `leetcode.json`（用户名 `raphael-wang`、主页地址、代理 `http://127.0.0.1:7897`）。
- 使用 `HTTPS_PROXY` 同一用途的显式代理连接力扣公开 GraphQL；只查询 `userProfileUserQuestionProgressV2` 的公开已解决/尝试未通过/未开始数量。
- 输出 [docs/leetcode-profile.md](leetcode-profile.md)，包含同步时间、分难度统计和合计。
- 不需要登录凭证，也不会写入任何 Cookie、Token 或密码。
- 如果代理端口改变，可临时运行：`go run ./tools/lcsync -proxy http://127.0.0.1:端口`，或修改 `leetcode.json`。

### 三种“进度”的区别

| 数据 | 来源 | 是否自动 |
| --- | --- | --- |
| 本地计划进度 | 你在 [PLAN.md](../PLAN.md) 中勾选的复选框 | 手动勾选，`go run ./tools/progress` 统计 |
| 力扣账号公开统计 | `tools/lcsync` 读取公开主页统计 | 运行工具后刷新；只是全站解题总数 |
| 力扣在线提交记录 | 力扣扩展或网页在线 Test/Submit | 需要你本人登录并操作，本工程不自动同步单题通过状态 |

本工程不会根据力扣历史解题记录自动勾选本地计划：一方面单题通过状态需要登录态数据，另一方面你早已解决 734 题，历史通过不等于当前仍能限时复现。把勾选当作“这次刷题计划中我已掌握”的记录，而不是力扣账号的历史复刻。

## 5. 常见问题

**LeetCode 侧边栏没有题目/网络错误？**

- 确认 `leetcode.endpoint` 是 `leetcode-cn`；确认本地代理 `127.0.0.1:7897` 正在运行。
- VS Code 的网络代理设置可能需要配置 `http.proxy`。扩展本次没有强制写入 `http.proxy`，避免影响你的其他工作；如果扩展请求超时，可在设置中加入 `"http.proxy": "http://127.0.0.1:7897"` 后重载窗口。
- 先测试公开同步：`go run ./tools/lcsync`。如果它成功，说明网络和代理可用，问题更可能在扩展登录态或接口兼容性。

**Cookie 登录后扩展仍显示失败？**

- 确认端点是中国站，且 Cookie 来自当前浏览器会话；Cookie 会过期，重新从浏览器复制即可。
- 不要把 Cookie 写进 `settings.json`、`leetcode.json`、README 或聊天中。

**插件拉取的文件、`practice/` 和 `problems/` 是什么关系？**

- 三者独立：`practice/` 用于自己填写和本地验证；`problems/` 用于阅读讲解、对照参考实现；`playground/` 用于扩展在线判题。先在 `practice/` 本地独立完成，再按需用插件在力扣平台提交。

## 6. 安全与隐私提醒

- 本工程只保存力扣公开账号名和公开主页地址；不保存密码、验证码、Cookie、Token。
- `.gitignore` 已排除 `.leetcode/`、cookie/session 文件和 `playground/leetcode-cn/` 下的拉题文件。
- 如果要在公共仓库分享这个工程，请先确认不要提交本机的 `leetcode.json` 中的代理或账号信息（如不需要公开可自行移除）。
- 在线测试/提交的账号行为由你本人完成；不要在他人电脑或不可信的 VS Code 工作区中粘贴登录 Cookie。
