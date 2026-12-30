// gencurriculum 根据 curriculum.json 与 plan.json 生成题库索引、模块首页、30 天计划和练习区说明。
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"algo/internal/repodata"
)

type weekSpec struct {
	start int
	end   int
	title string
}

var weeks = []weekSpec{
	{1, 7, "第 1 周｜数组、哈希、滑动窗口与链表基础"},
	{8, 14, "第 2 周｜链表进阶、栈、二分与二叉树"},
	{15, 21, "第 3 周｜树形 DP、图、回溯与动态规划"},
	{22, 28, "第 4 周｜贪心、堆、前缀和与模拟面试"},
	{29, 30, "最后冲刺｜模拟面试与总复盘"},
}

var (
	checkStatePattern = regexp.MustCompile(`^\s*-\s*\[([ xX])\]\s+.*<!--\s*(problem:\d+|day:\d+|review:\d+:\d+)\s*-->\s*$`)
	checkMarker       = regexp.MustCompile(`<!--\s*(problem:\d+|day:\d+|review:\d+:\d+)\s*-->`)
)

func main() {
	root, err := repodata.FindRoot(".")
	if err != nil {
		fail(err)
	}
	c, p, err := repodata.Load(root)
	if err != nil {
		fail(err)
	}

	planPath := filepath.Join(root, "PLAN.md")
	states := loadCheckStates(planPath)
	if err := writeFile(planPath, restoreCheckStates(renderPlan(c, p), states)); err != nil {
		fail(err)
	}
	if err := writeFile(filepath.Join(root, "README.md"), renderRoot(c, p)); err != nil {
		fail(err)
	}
	if err := writeFile(filepath.Join(root, "docs", "problem-index.md"), renderIndex(c, p)); err != nil {
		fail(err)
	}
	if err := writeFile(filepath.Join(root, "practice", "README.md"), renderPractice(c, p)); err != nil {
		fail(err)
	}
	for _, m := range c.Modules {
		path := filepath.Join(root, "problems", m.ID, "README.md")
		if err := writeFile(path, renderModule(c, p, m)); err != nil {
			fail(err)
		}
	}
	fmt.Printf("已生成 PLAN.md、README.md、docs/problem-index.md、practice/README.md 与 %d 个模块首页。\n", len(c.Modules))
}

func renderPlan(c *repodata.Curriculum, p *repodata.Plan) string {
	var b strings.Builder
	dcounts := repodata.DifficultyCounts(c.Problems)
	reviewTotal := 0
	for _, d := range p.Days {
		reviewTotal += len(d.Reviews) + 1
	}
	fmt.Fprintf(&b, "# %s\n\n", p.Title)
	b.WriteString("> 目标：用 30 天把高频题型连成体系，能在面试中讲清思路、写出正确代码并主动验证边界。\n")
	b.WriteString("> 适合：有开发经验、正在准备 Go 研发岗面试的工程师。每天建议投入 2–3 小时，周末保留模拟与复盘时间。\n")
	b.WriteString("> 开始日期：____ 年 __ 月 __ 日　｜　计划完成日期：____ 年 __ 月 __ 日\n\n")
	b.WriteString("## 怎么使用这份计划\n\n")
	b.WriteString("1. **先做后看**：在 `practice/` 找到当天题目目录，打开 `practice/dayNN/<题号-slug>/solution.go` 的函数/类型骨架和 TODO 写实现，同目录的 `solution_test.go` 已准备好。读题只看参考 README 的「题目描述（意译）」，卡住 20–25 分钟再看讲解和参考实现。\n")
	b.WriteString("2. **以能独立复现为准**：看懂不算完成。能在不看题解的情况下写出主解法、说出复杂度和正确性理由，再勾选题目。\n")
	b.WriteString("3. **每天留下输出**：至少口述或写下「关键观察 → 状态/模板 → 易错点」三句话，并在复盘任务中记录错因。\n")
	b.WriteString("4. **勾选方式**：把对应行的 `[ ]` 改成 `[x]`。计划、题目、每日打卡都分开计数，完成一项就勾一项。\n")
	b.WriteString("5. **运行进度**：在 VS Code 任务中运行「工程: 查看刷题进度」，或在终端执行 `go run ./tools/progress`。无需联网即可统计本地勾选。\n")
	b.WriteString("6. **题目链接说明**：每道题的「答题文件」是 `practice/` 中等待你实现的模板；「答案文件」是 `problems/` 中的参考实现；「讲解文件」是思路、多解法与易错点。建议先完成答题文件，再看答案和讲解。\n\n")
	b.WriteString("> **已有刷题基础者的加速用法**：如果你能在 10 分钟内独立写出并讲清某题，仍花 5 分钟对照替代解法、复杂度与易错点后即可勾选；把省下的时间投入薄弱模块、困难题和模拟面试。本机账号同步时已有 700+ 道力扣解题记录（见 [账号快照](docs/leetcode-profile.md)），不要为了凑勾选重复抄写已经熟练的模板题。\n\n")
	fmt.Fprintf(&b, "当前题库：**%d 道题**（简单 %d / 中等 %d / 困难 %d），安排在 30 天中；Day 27 起不再加新题，进入错题重做与模拟面试。\n\n",
		len(c.Problems), dcounts["简单"], dcounts["中等"], dcounts["困难"])

	b.WriteString("## 总览\n\n")
	b.WriteString("| 阶段 | 天数 | 新题 | 复盘/输出任务 | 重点 |\n| --- | --- | ---: | ---: | --- |\n")
	for _, w := range weeks {
		newCount, taskCount := 0, 0
		for _, d := range p.Days {
			if d.Day >= w.start && d.Day <= w.end {
				newCount += len(d.Problems)
				taskCount += len(d.Reviews) + 1
			}
		}
		fmt.Fprintf(&b, "| %s | Day %d–%d | %d | %d | %s |\n", w.title, w.start, w.end, newCount, taskCount, weekFocus(w))
	}
	fmt.Fprintf(&b, "\n> 总计：%d 道题、%d 个复盘/输出任务、30 个每日打卡项。每道题在计划中只出现一次。\n\n", len(c.Problems), reviewTotal)

	for _, w := range weeks {
		fmt.Fprintf(&b, "## %s\n\n", w.title)
		b.WriteString("> **阶段目标**：" + weekFocus(w) + "\n\n")
		for _, d := range p.Days {
			if d.Day < w.start || d.Day > w.end {
				continue
			}
			fmt.Fprintf(&b, "### Day %d · %s\n\n", d.Day, d.Theme)
			fmt.Fprintf(&b, "**聚焦**：%s\n\n", d.Focus)
			if len(d.Problems) == 0 {
				b.WriteString("**新题（0）**：今天不安排新题，专注复盘与模拟。\n\n")
			} else {
				fmt.Fprintf(&b, "**新题（%d）**\n\n", len(d.Problems))
				for _, id := range d.Problems {
					q := problemByID(c, id)
					fmt.Fprintf(&b, "- [ ] **%d. %s** · %s · [答题文件](practice/%s/solution.go) ｜ [答案文件](%s) ｜ [讲解文件](%s)  <!-- problem:%d -->\n",
						q.ID, q.Title, q.Difficulty, practiceDir(q, d.Day), repodata.ProblemDirSlash(q)+"/solution.go", repodata.ReadmePath(q), q.ID)
				}
				b.WriteString("\n")
			}
			b.WriteString("**复盘与输出**\n\n")
			for i, review := range d.Reviews {
				fmt.Fprintf(&b, "- [ ] %s  <!-- review:%d:%d -->\n", review, d.Day, i+1)
			}
			fmt.Fprintf(&b, "- [ ] **Day %d 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:%d -->\n\n", d.Day, d.Day)
		}
	}

	b.WriteString("## 完成标准与调整建议\n\n")
	b.WriteString("- **一刷完成**：题目复选框全部勾选只是及格线；每道题至少能口述主解法的关键观察、时间/空间复杂度和一个边界陷阱。\n")
	b.WriteString("- **某天没完成**：不要顺延堆积。优先保住复盘与模拟日，把未完成的新题移到最近的缓冲时段，或在 Day 27 集中补齐。\n")
	b.WriteString("- **二刷重点**：优先做错过的、超过 25 分钟才做出主解法的、以及无法解释正确性的题。二刷时遮住讲解，限时独立完成。\n")
	b.WriteString("- **面试前 3 天**：不再大量开新题，只做高频错题与限时模拟，保持每天 30 分钟手写代码手感。\n")
	return b.String()
}

func renderModule(c *repodata.Curriculum, p *repodata.Plan, m repodata.Module) string {
	var b strings.Builder
	number := strings.SplitN(m.ID, "-", 2)[0]
	fmt.Fprintf(&b, "# %s · %s\n\n", number, m.Title)
	fmt.Fprintf(&b, "> %s\n\n", m.Subtitle)
	b.WriteString(m.Intro + "\n\n")
	b.WriteString("## 核心套路\n\n")
	for _, item := range m.CorePatterns {
		b.WriteString("- " + item + "\n")
	}
	b.WriteString("\n## 易错点\n\n")
	for _, item := range m.Pitfalls {
		b.WriteString("- " + item + "\n")
	}
	questions := repodata.ProblemsByModule(c, m.ID)
	counts := repodata.DifficultyCounts(questions)
	fmt.Fprintf(&b, "\n## 题目清单（%d 道）\n\n", len(questions))
	fmt.Fprintf(&b, "难度分布：简单 %d / 中等 %d / 困难 %d。\n\n", counts["简单"], counts["中等"], counts["困难"])
	b.WriteString("| 顺序 | 题目 | 难度 | 考点 | 计划日 |\n| ---: | --- | --- | --- | --- |\n")
	for i, q := range questions {
		fmt.Fprintf(&b, "| %d | [%d. %s](%04d-%s/README.md) | %s | %s | [Day %d](../../PLAN.md) |\n",
			i+1, q.ID, q.Title, q.ID, q.Slug, q.Difficulty, repodata.JoinTags(q.Tags), repodata.DayForProblem(p, q.ID))
	}
	b.WriteString("\n## 学习建议\n\n")
	b.WriteString("- 按表中顺序刷：同模块的题通常由浅入深，前一题的模板会在后一题复用。\n")
	b.WriteString("- 每题先看 [题目内容规范](../../docs/content-guide.md) 的「先做后看」流程，再对照多种解法；不要只抄最优解。\n")
	b.WriteString("- 完成后回到 [30 天计划](../../PLAN.md) 勾选对应题目与每日复盘任务。\n")
	b.WriteString("- 返回 [题库总览](../../README.md) 或查看 [完整题目索引](../../docs/problem-index.md)。\n")
	return b.String()
}

func practiceDir(q repodata.Problem, day int) string {
	return fmt.Sprintf("day%02d/%04d-%s", day, q.ID, q.Slug)
}

func renderPractice(c *repodata.Curriculum, p *repodata.Plan) string {
	var b strings.Builder
	b.WriteString("# 练习区：在这里写你的解答\n\n")
	b.WriteString("> `practice/` 是你自己的答题区；[题目总索引](../docs/problem-index.md) 指向的 `problems/` 是教材与参考答案；`playground/` 是力扣扩展在线拉题区。练习区是独立 Go 模块 `algo-practice`，未完成的 TODO 不会影响主工程 `go test ./...`。\n\n")
	b.WriteString("## 三步开始\n\n")
	b.WriteString("1. 打开 [30 天计划](../PLAN.md)，找到当天的题目。\n")
	b.WriteString("2. 进入 `practice/dayNN/<题号-slug>/`，打开 [示例：两数之和的练习模板](day01/0001-two-sum/solution.go)。`solution.go` 里只有函数/类型签名和 `TODO`；把自己的实现写在 TODO 处。\n")
	b.WriteString("3. 保持当前文件在编辑器里，按 `Ctrl+Shift+P` → `Tasks: Run Task` → 「Go: 测试当前题目」；或在题目目录终端运行 `go test -v -count=1 .`。测试通过后再回到 PLAN 勾选。\n\n")
	b.WriteString("## 练习规则\n\n")
	b.WriteString("- 每道题的 `solution.go` 是独立包（`package practice`），模板只保留主接口。只修改函数/方法体；需要字段、私有类型或辅助函数时自行添加，不要改包名。\n")
	b.WriteString("- `solution_test.go` 已写好，只测试主接口；不要修改测试断言来“通过”。如果确认测试本身有误，再修测试并在提交说明里写明原因。\n")
	b.WriteString("- 链表/树的 `ListNode`、`TreeNode` 已在模板中给出；LRU、最小栈、中位数、前缀和等设计题的结构体是空的，需要你自己补字段。\n")
	b.WriteString("- 初始测试会因 `panic(\"TODO: ...\")` 失败，这是预期行为。卡住 20–25 分钟后，才点开「做完再看的参考」阅读讲解和参考实现。\n")
	b.WriteString("- 一次运行全部练习：在 VS Code 运行任务「练习: 全部练习测试」，或在 `practice` 目录执行 `go test -count=1 ./...`。未完成的题会失败；全部完成后应全部通过。\n")
	b.WriteString("- 主工程的「Go: 全部测试」只验证参考实现和工具，不包含练习区；练习区用上一条命令单独验证。\n\n")
	b.WriteString("## 按天索引\n\n")
	b.WriteString("| 计划日 | 当日主题 | 练习入口 | 做完再看的参考 |\n| --- | --- | --- | --- |\n")
	for _, d := range p.Days {
		for _, id := range d.Problems {
			q := problemByID(c, id)
			fmt.Fprintf(&b, "| Day %d | %s | [%d. %s](%s/solution.go) | [题解](../%s) |\n",
				d.Day, d.Theme, q.ID, q.Title, practiceDir(q, d.Day), repodata.ReadmePath(q))
		}
	}
	b.WriteString("\n> Day 27–30 没有新题，用于错题重做与模拟面试，具体安排见 [PLAN.md](../PLAN.md)。每道题只出现一次，题目顺序与 30 天计划一致。\n")
	return b.String()
}

func renderRoot(c *repodata.Curriculum, p *repodata.Plan) string {
	var b strings.Builder
	dcounts := repodata.DifficultyCounts(c.Problems)
	fmt.Fprintf(&b, "# Go 算法面试刷题工程（字节跳动研发岗方向）\n\n")
	fmt.Fprintf(&b, "> **%d 道高频经典题 · %d 个题型模块 · 30 天可勾选计划 · 每题多种解法 · 本地可编译可测试可调试**\n\n",
		len(c.Problems), len(c.Modules))
	b.WriteString("这份工程为准备研发岗算法面试而整理：用 Go 刷题，不依赖 AI 辅助，在 VS Code 中完成读题 → 编码 → 编译 → 测试 → 调试。题目按题型组织，既有同型变体，也覆盖简单、中等、困难三个难度。\n\n")
	b.WriteString("> 题目清单参考公开高频题型与常见面试考点整理，不代表字节跳动官方题库，也不承诺押题命中。题目版权归力扣及原作者所有；这里的题面为意译概述，讲解、代码与测试为本工程原创。\n\n")
	b.WriteString("## 从这里开始\n\n")
	b.WriteString("1. 打开 [30 天刷题计划](PLAN.md)，在每完成一项后把 `[ ]` 改成 `[x]`。\n")
	b.WriteString("2. 按计划日的安排进入 [练习区](practice/README.md)：在 `practice/dayNN/<题号-slug>/solution.go` 里只有函数/类型签名和 TODO，直接填写自己的实现；同目录的 `solution_test.go` 已经准备好。\n")
	b.WriteString("3. 在 VS Code 中按 `Ctrl+Shift+P` → `Tasks: Run Task`，运行「Go: 测试当前题目」验证你的实现；全部练完后可运行「练习: 全部练习测试」。\n")
	b.WriteString("4. 卡住或做完后，再读 [题目总索引](docs/problem-index.md) 对应题目 README，对比多种解法和易错点；最后不看题解独立复现。\n")
	b.WriteString("5. 用「工程: 查看刷题进度」或 `go run ./tools/progress` 查看本计划的完成情况。\n\n")
	b.WriteString("## 题目地图\n\n")
	b.WriteString("| 模块 | 题量 | 简单 / 中等 / 困难 | 入口 |\n| --- | ---: | --- | --- |\n")
	for _, m := range c.Modules {
		qs := repodata.ProblemsByModule(c, m.ID)
		mc := repodata.DifficultyCounts(qs)
		fmt.Fprintf(&b, "| %s | %d | %d / %d / %d | [进入模块](problems/%s/README.md) |\n",
			m.Title, len(qs), mc["简单"], mc["中等"], mc["困难"], m.ID)
	}
	fmt.Fprintf(&b, "\n**难度分布**：简单 %d 道、中等 %d 道、困难 %d 道，共 %d 道。\n\n",
		dcounts["简单"], dcounts["中等"], dcounts["困难"], len(c.Problems))
	b.WriteString("## 工程结构\n\n")
	b.WriteString("```text\n")
	b.WriteString("algo/\n")
	b.WriteString("├── README.md                     # 你正在看的入口\n")
	b.WriteString("├── PLAN.md                       # 30 天可勾选刷题计划（建议从这里开始）\n")
	b.WriteString("├── curriculum.json               # 模块、题目元数据（单一数据源）\n")
	b.WriteString("├── plan.json                     # 30 天任务数据\n")
	b.WriteString("├── leetcode.json                 # 力扣公开数据同步的账号与代理配置\n")
	b.WriteString("├── problems/\n")
	b.WriteString("│   ├── <题型模块>/\n")
	b.WriteString("│   │   ├── README.md             # 模块知识地图与题目清单\n")
	b.WriteString("│   │   └── <题号-slug>/\n")
	b.WriteString("│   │       ├── README.md         # 题目讲解、多解法与变体\n")
	b.WriteString("│   │       ├── solution.go       # 可编译的 Go 参考实现\n")
	b.WriteString("│   │       └── solution_test.go  # 表驱动测试与边界测试\n")
	b.WriteString("├── practice/                     # 你自己的答题区（独立 Go 模块 algo-practice）\n")
	b.WriteString("│   ├── go.mod\n")
	b.WriteString("│   ├── README.md                 # 练习说明与按天索引\n")
	b.WriteString("│   └── dayNN/<题号-slug>/\n")
	b.WriteString("│       ├── solution.go           # 只有函数/类型签名与 TODO\n")
	b.WriteString("│       └── solution_test.go      # 已准备好的验证测试（只测主接口）\n")
	b.WriteString("├── docs/\n")
	b.WriteString("│   ├── study-guide.md            # 刷题方法与复盘模板\n")
	b.WriteString("│   ├── go-interview-checklist.md # Go 面试与编码表达检查清单\n")
	b.WriteString("│   ├── leetcode-integration.md   # LeetCode 插件、账号同步与提交流程\n")
	b.WriteString("│   ├── leetcode-profile.md       # 账号公开数据快照（由工具生成）\n")
	b.WriteString("│   ├── content-guide.md          # 题目目录与写作规范\n")
	b.WriteString("│   └── problem-index.md          # 完整题目索引（由工具生成）\n")
	b.WriteString("├── internal/repodata/            # 数据加载与校验\n")
	b.WriteString("├── tools/                        # 生成索引、统计进度、校验、同步力扣公开数据\n")
	b.WriteString("├── templates/problem/            # 新题模板\n")
	b.WriteString("├── playground/                   # 力扣扩展在线拉题的独立 Go 模块\n")
	b.WriteString("├── .vscode/                      # 推荐插件、设置、任务与调试配置\n")
	b.WriteString("└── go.mod\n")
	b.WriteString("```\n\n")
	b.WriteString("## 每题怎么学\n\n")
	b.WriteString("1. **读题**：只读「题目描述（意译）」，把输入输出、约束和边界抄在纸上或注释里。\n")
	b.WriteString("2. **先写暴力**：先保证正确，再分析瓶颈；不要一开始就追求最优。\n")
	b.WriteString("3. **优化**：说出你利用了哪个性质（单调性、可排除性、重复子问题、局部最优等）。\n")
	b.WriteString("4. **测试**：表格测试覆盖常规、最小、最大、重复、空/不存在等边界；对多个解法做差分验证。\n")
	b.WriteString("5. **复述**：关掉题解，3 分钟内讲清关键观察、主解法、复杂度、易错点和同型变体。\n\n")
	b.WriteString("详细方法见 [刷题与复盘指南](docs/study-guide.md)，Go 语言表达见 [Go 面试与编码检查清单](docs/go-interview-checklist.md)。\n\n")
	b.WriteString("## 常用命令\n\n")
	b.WriteString("```powershell\n")
	b.WriteString("# 全部测试（首次编译会稍慢）\n")
	b.WriteString("go test -count=1 ./...\n\n")
	b.WriteString("# 只测某道题（在题目目录执行，或在 VS Code 中直接运行任务）\n")
	b.WriteString("go test -v -count=1 .\n\n")
	b.WriteString("# 练习区全部测试（在 practice 独立模块执行；未完成的 TODO 会失败）\n")
	b.WriteString("Push-Location practice; go test -count=1 ./...; Pop-Location\n\n")
	b.WriteString("# 静态检查与工程校验\n")
	b.WriteString("go vet ./...\n")
	b.WriteString("go run ./tools/verify\n\n")
	b.WriteString("# 查看计划完成度\n")
	b.WriteString("go run ./tools/progress\n\n")
	b.WriteString("# 重新生成计划、模块首页与索引（保留 PLAN.md 已有的勾选状态）\n")
	b.WriteString("go run ./tools/gencurriculum\n\n")
	b.WriteString("# 同步力扣账号公开解题统计到 docs/leetcode-profile.md\n")
	b.WriteString("go run ./tools/lcsync\n")
	b.WriteString("```\n\n")
	b.WriteString("## VS Code 工作流\n\n")
	b.WriteString("- 打开 `practice/dayNN/.../solution.go`（自己的练习）或 `problems/.../solution.go`（参考），按 `Ctrl+Shift+P` → `Tasks: Run Task`：\n")
	b.WriteString("  - 「Go: 测试当前题目」：运行当前题目目录下全部测试（详细输出）。\n")
	b.WriteString("  - 「Go: 编译当前题目」：只编译测试、不执行用例，用来快速检查语法和类型。\n")
	b.WriteString("  - 「Go: 全部测试」：运行全仓库测试，提交前回归。\n")
	b.WriteString("  - 「练习: 全部练习测试」：在 `practice/` 独立模块运行全部练习测试；全部完成后应通过。\n")
	b.WriteString("  - 「Go: 静态检查」：运行 `go vet ./...`。\n")
	b.WriteString("  - 「工程: 校验题库与计划」/「工程: 查看刷题进度」/「工程: 同步力扣账号数据」：维护与进度工具。\n")
	b.WriteString("- 调试：打开测试文件，在左侧行号旁打断点，选择「调试当前题目测试」配置后按 `F5`。\n")
	b.WriteString("- 保存时自动格式化；已安装官方 Go 扩展与 LeetCode 扩展，推荐列表见 [.vscode/extensions.json](.vscode/extensions.json)。\n")
	b.WriteString("- 本工程没有推荐任何 AI 编程/自动补全扩展；请先独立完成，再查看题解。\n\n")
	b.WriteString("## LeetCode 联动\n\n")
	b.WriteString("- 本机已配置 `leetcode.endpoint = leetcode-cn`（中国站）、`leetcode.defaultLanguage = golang`，并在 [力扣联动说明](docs/leetcode-integration.md) 中给出插件登录、拉题、测试/提交的步骤。\n")
	b.WriteString("- 已关联力扣账号：[raphael-wang](https://leetcode.cn/u/raphael-wang/)。运行 `go run ./tools/lcsync` 会通过本机代理读取账号公开解题统计并写入 [账号快照](docs/leetcode-profile.md)。\n")
	b.WriteString("- 账号总解题统计与本计划进度是两套数据：前者来自力扣公开主页，后者来自你手动勾选的 `PLAN.md`。\n")
	b.WriteString("- 插件登录和在线提交需要你本人在 VS Code 中完成；本工程不会保存你的密码、验证码或 Cookie。\n\n")
	b.WriteString("## 约束与建议\n\n")
	b.WriteString("- **先自己写，再看参考**：同一道题至少独立写出主解法，再对比其他解法。\n")
	b.WriteString("- **不要只刷简单题**：本工程简单题用于建立模板，中等题是训练主体，困难题用于训练拆分与边界；如果某题耗时过长，先掌握主解法再二刷。\n")
	b.WriteString("- **重视表达**：面试不仅看代码是否正确，还看能否沟通假设、分析复杂度、主动测试。用 [Go 面试与编码检查清单](docs/go-interview-checklist.md) 自查。\n")
	b.WriteString("- **保持工程可运行**：每次改完代码都跑全量测试与 `go run ./tools/verify`；不要提交测不过的参考实现。\n")
	return b.String()
}

func renderIndex(c *repodata.Curriculum, p *repodata.Plan) string {
	var b strings.Builder
	b.WriteString("# 完整题目索引\n\n")
	b.WriteString("> 题目按题型模块与建议学习顺序排列。点击题目标题进入对应讲解；「计划日」链接到 30 天计划。\n\n")
	b.WriteString("| 模块 | 题号 | 题目 | 难度 | 考点 | 计划日 |\n| --- | ---: | --- | --- | --- | --- |\n")
	for _, m := range c.Modules {
		for _, q := range repodata.ProblemsByModule(c, m.ID) {
			fmt.Fprintf(&b, "| %s | %d | [%s](%s) | %s | %s | [Day %d](../PLAN.md) |\n",
				m.Title, q.ID, q.Title, "../"+repodata.ReadmePath(q), q.Difficulty, repodata.JoinTags(q.Tags), repodata.DayForProblem(p, q.ID))
		}
	}
	counts := repodata.DifficultyCounts(c.Problems)
	fmt.Fprintf(&b, "\n共 %d 道：简单 %d、中等 %d、困难 %d。\n", len(c.Problems), counts["简单"], counts["中等"], counts["困难"])
	return b.String()
}

func weekFocus(w weekSpec) string {
	switch w.start {
	case 1:
		return "把数组、哈希、滑动窗口与链表基础连成一套可复现的模板"
	case 8:
		return "掌握指针改写、单调栈、二分不变量与树上的递归"
	case 15:
		return "能在图、回溯与动态规划之间识别题型并写出状态/搜索树"
	case 22:
		return "用贪心证明、堆结构和前缀和技巧补齐题型版图，并做错题与模拟"
	default:
		return "限时模拟、表达训练与总复盘，保持手感直到面试"
	}
}

func problemByID(c *repodata.Curriculum, id int) repodata.Problem {
	for _, q := range c.Problems {
		if q.ID == id {
			return q
		}
	}
	panic(fmt.Sprintf("题目 %d 不存在（数据应在加载时已校验）", id))
}

func writeFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("写入 %s：%w", path, err)
	}
	return nil
}

// loadCheckStates 读取旧 PLAN.md 的勾选状态，键为 problem:<id>、day:<day> 或 review:<day>:<index>。
// 用唯一标记而不是行号匹配，这样增改题库后重建计划也不会丢失打卡记录。
func loadCheckStates(path string) map[string]bool {
	states := make(map[string]bool)
	b, err := os.ReadFile(path)
	if err != nil {
		return states
	}
	for _, line := range strings.Split(string(b), "\n") {
		if m := checkStatePattern.FindStringSubmatch(line); m != nil {
			states[m[2]] = m[1] == "x" || m[1] == "X"
		}
	}
	return states
}

func restoreCheckStates(content string, states map[string]bool) string {
	if len(states) == 0 {
		return content
	}
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		m := checkMarker.FindStringSubmatch(line)
		if m == nil || !states[m[1]] {
			continue
		}
		lines[i] = strings.Replace(line, "[ ]", "[x]", 1)
	}
	return strings.Join(lines, "\n")
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "gencurriculum:", err)
	os.Exit(1)
}
