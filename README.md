# Go 算法面试刷题工程（字节跳动研发岗方向）

> **70 道高频经典题 · 13 个题型模块 · 30 天可勾选计划 · 每题多种解法 · 本地可编译可测试可调试**

这份工程为准备研发岗算法面试而整理：用 Go 刷题，不依赖 AI 辅助，在 VS Code 中完成读题 → 编码 → 编译 → 测试 → 调试。题目按题型组织，既有同型变体，也覆盖简单、中等、困难三个难度。

> 题目清单参考公开高频题型与常见面试考点整理，不代表字节跳动官方题库，也不承诺押题命中。题目版权归力扣及原作者所有；这里的题面为意译概述，讲解、代码与测试为本工程原创。

## 从这里开始

1. 打开 [30 天刷题计划](PLAN.md)，在每完成一项后把 `[ ]` 改成 `[x]`。
2. 按计划日的安排进入 [练习区](practice/README.md)：在 `practice/dayNN/<题号-slug>/solution.go` 里只有函数/类型签名和 TODO，直接填写自己的实现；同目录的 `solution_test.go` 已经准备好。
3. 在 VS Code 中按 `Ctrl+Shift+P` → `Tasks: Run Task`，运行「Go: 测试当前题目」验证你的实现；全部练完后可运行「练习: 全部练习测试」。
4. 卡住或做完后，再读 [题目总索引](docs/problem-index.md) 对应题目 README，对比多种解法和易错点；最后不看题解独立复现。
5. 用「工程: 查看刷题进度」或 `go run ./tools/progress` 查看本计划的完成情况。

## 题目地图

| 模块 | 题量 | 简单 / 中等 / 困难 | 入口 |
| --- | ---: | --- | --- |
| 数组与双指针 | 5 | 2 / 2 / 1 | [进入模块](problems/01-array-two-pointers/README.md) |
| 哈希表与前缀思想 | 4 | 0 / 3 / 1 | [进入模块](problems/02-hash-table/README.md) |
| 滑动窗口与单调队列 | 5 | 0 / 3 / 2 | [进入模块](problems/03-sliding-window/README.md) |
| 链表 | 7 | 3 / 3 / 1 | [进入模块](problems/04-linked-list/README.md) |
| 栈与单调栈 | 5 | 1 / 3 / 1 | [进入模块](problems/05-stack-and-queue/README.md) |
| 二分查找 | 6 | 2 / 3 / 1 | [进入模块](problems/06-binary-search/README.md) |
| 二叉树与搜索树 | 6 | 1 / 4 / 1 | [进入模块](problems/07-binary-tree/README.md) |
| 图论基础：搜索、拓扑与连通性 | 5 | 0 / 4 / 1 | [进入模块](problems/08-graph-search/README.md) |
| 回溯与搜索剪枝 | 6 | 0 / 5 / 1 | [进入模块](problems/09-backtracking/README.md) |
| 动态规划 | 7 | 2 / 4 / 1 | [进入模块](problems/10-dynamic-programming/README.md) |
| 贪心算法 | 5 | 0 / 4 / 1 | [进入模块](problems/11-greedy/README.md) |
| 堆与 Top K | 4 | 0 / 2 / 2 | [进入模块](problems/12-heap-top-k/README.md) |
| 前缀和、差分与位运算 | 5 | 3 / 2 / 0 | [进入模块](problems/13-prefix-sum-bit/README.md) |

**难度分布**：简单 14 道、中等 42 道、困难 14 道，共 70 道。

## 工程结构

```text
algo/
├── README.md                     # 你正在看的入口
├── PLAN.md                       # 30 天可勾选刷题计划（建议从这里开始）
├── curriculum.json               # 模块、题目元数据（单一数据源）
├── plan.json                     # 30 天任务数据
├── leetcode.json                 # 力扣公开数据同步的账号与代理配置
├── problems/
│   ├── <题型模块>/
│   │   ├── README.md             # 模块知识地图与题目清单
│   │   └── <题号-slug>/
│   │       ├── README.md         # 题目讲解、多解法与变体
│   │       ├── solution.go       # 可编译的 Go 参考实现
│   │       └── solution_test.go  # 表驱动测试与边界测试
├── practice/                     # 你自己的答题区（独立 Go 模块 algo-practice）
│   ├── go.mod
│   ├── README.md                 # 练习说明与按天索引
│   └── dayNN/<题号-slug>/
│       ├── solution.go           # 只有函数/类型签名与 TODO
│       └── solution_test.go      # 已准备好的验证测试（只测主接口）
├── docs/
│   ├── study-guide.md            # 刷题方法与复盘模板
│   ├── go-interview-checklist.md # Go 面试与编码表达检查清单
│   ├── leetcode-integration.md   # LeetCode 插件、账号同步与提交流程
│   ├── leetcode-profile.md       # 账号公开数据快照（由工具生成）
│   ├── content-guide.md          # 题目目录与写作规范
│   └── problem-index.md          # 完整题目索引（由工具生成）
├── internal/repodata/            # 数据加载与校验
├── tools/                        # 生成索引、统计进度、校验、同步力扣公开数据
├── templates/problem/            # 新题模板
├── playground/                   # 力扣扩展在线拉题的独立 Go 模块
├── .vscode/                      # 推荐插件、设置、任务与调试配置
└── go.mod
```

## 每题怎么学

1. **读题**：只读「题目描述（意译）」，把输入输出、约束和边界抄在纸上或注释里。
2. **先写暴力**：先保证正确，再分析瓶颈；不要一开始就追求最优。
3. **优化**：说出你利用了哪个性质（单调性、可排除性、重复子问题、局部最优等）。
4. **测试**：表格测试覆盖常规、最小、最大、重复、空/不存在等边界；对多个解法做差分验证。
5. **复述**：关掉题解，3 分钟内讲清关键观察、主解法、复杂度、易错点和同型变体。

详细方法见 [刷题与复盘指南](docs/study-guide.md)，Go 语言表达见 [Go 面试与编码检查清单](docs/go-interview-checklist.md)。

## 常用命令

```powershell
# 全部测试（首次编译会稍慢）
go test -count=1 ./...

# 只测某道题（在题目目录执行，或在 VS Code 中直接运行任务）
go test -v -count=1 .

# 练习区全部测试（在 practice 独立模块执行；未完成的 TODO 会失败）
Push-Location practice; go test -count=1 ./...; Pop-Location

# 静态检查与工程校验
go vet ./...
go run ./tools/verify

# 查看计划完成度
go run ./tools/progress

# 重新生成计划、模块首页与索引（保留 PLAN.md 已有的勾选状态）
go run ./tools/gencurriculum

# 同步力扣账号公开解题统计到 docs/leetcode-profile.md
go run ./tools/lcsync
```

## VS Code 工作流

- 打开 `practice/dayNN/.../solution.go`（自己的练习）或 `problems/.../solution.go`（参考），按 `Ctrl+Shift+P` → `Tasks: Run Task`：
  - 「Go: 测试当前题目」：运行当前题目目录下全部测试（详细输出）。
  - 「Go: 编译当前题目」：只编译测试、不执行用例，用来快速检查语法和类型。
  - 「Go: 全部测试」：运行全仓库测试，提交前回归。
  - 「练习: 全部练习测试」：在 `practice/` 独立模块运行全部练习测试；全部完成后应通过。
  - 「Go: 静态检查」：运行 `go vet ./...`。
  - 「工程: 校验题库与计划」/「工程: 查看刷题进度」/「工程: 同步力扣账号数据」：维护与进度工具。
- 调试：打开测试文件，在左侧行号旁打断点，选择「调试当前题目测试」配置后按 `F5`。
- 保存时自动格式化；已安装官方 Go 扩展与 LeetCode 扩展，推荐列表见 [.vscode/extensions.json](.vscode/extensions.json)。
- 本工程没有推荐任何 AI 编程/自动补全扩展；请先独立完成，再查看题解。

## LeetCode 联动

- 本机已配置 `leetcode.endpoint = leetcode-cn`（中国站）、`leetcode.defaultLanguage = golang`，并在 [力扣联动说明](docs/leetcode-integration.md) 中给出插件登录、拉题、测试/提交的步骤。
- 已关联力扣账号：[raphael-wang](https://leetcode.cn/u/raphael-wang/)。运行 `go run ./tools/lcsync` 会通过本机代理读取账号公开解题统计并写入 [账号快照](docs/leetcode-profile.md)。
- 账号总解题统计与本计划进度是两套数据：前者来自力扣公开主页，后者来自你手动勾选的 `PLAN.md`。
- 插件登录和在线提交需要你本人在 VS Code 中完成；本工程不会保存你的密码、验证码或 Cookie。

## 约束与建议

- **先自己写，再看参考**：同一道题至少独立写出主解法，再对比其他解法。
- **不要只刷简单题**：本工程简单题用于建立模板，中等题是训练主体，困难题用于训练拆分与边界；如果某题耗时过长，先掌握主解法再二刷。
- **重视表达**：面试不仅看代码是否正确，还看能否沟通假设、分析复杂度、主动测试。用 [Go 面试与编码检查清单](docs/go-interview-checklist.md) 自查。
- **保持工程可运行**：每次改完代码都跑全量测试与 `go run ./tools/verify`；不要提交测不过的参考实现。
