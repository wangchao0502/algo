// lcsync 通过力扣中国站公开 GraphQL 读取账号解题统计，生成 docs/leetcode-profile.md。
//
// 该工具只读取公开数据，不需要也不保存密码、验证码或 Cookie。
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"algo/internal/repodata"
)

const progressQuery = `query userProfileUserQuestionProgressV2($userSlug: String!) {
  userProfileUserQuestionProgressV2(userSlug: $userSlug) {
    numAcceptedQuestions { difficulty count }
    numFailedQuestions { difficulty count }
    numUntouchedQuestions { difficulty count }
  }
}`

type config struct {
	Username   string `json:"username"`
	ProfileURL string `json:"profileUrl"`
	Proxy      string `json:"proxy"`
}

type difficultyCount struct {
	Difficulty string `json:"difficulty"`
	Count      int    `json:"count"`
}

type graphQLResponse struct {
	Data struct {
		Progress struct {
			Accepted  []difficultyCount `json:"numAcceptedQuestions"`
			Failed    []difficultyCount `json:"numFailedQuestions"`
			Untouched []difficultyCount `json:"numUntouchedQuestions"`
		} `json:"userProfileUserQuestionProgressV2"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

func main() {
	root, err := repodata.FindRoot(".")
	if err != nil {
		fail(err)
	}
	var cfg config
	if err := readJSON(filepath.Join(root, "leetcode.json"), &cfg); err != nil {
		fail(err)
	}
	user := flag.String("user", cfg.Username, "力扣用户名（个人主页 /u/<username>）")
	proxyFlag := flag.String("proxy", cfg.Proxy, "HTTP 代理，例如 http://127.0.0.1:7897；置空则直连")
	outFlag := flag.String("out", "docs/leetcode-profile.md", "输出文件（相对工程根目录）")
	flag.Parse()
	if strings.TrimSpace(*user) == "" {
		fail(fmt.Errorf("leetcode.json 缺少 username"))
	}

	stats, err := fetchStats(*user, *proxyFlag)
	if err != nil {
		fail(err)
	}
	outPath := *outFlag
	if !filepath.IsAbs(outPath) {
		outPath = filepath.Join(root, filepath.FromSlash(outPath))
	}
	profileURL := cfg.ProfileURL
	if *user != cfg.Username || profileURL == "" {
		profileURL = "https://leetcode.cn/u/" + url.PathEscape(*user) + "/"
	}
	content := render(stats, *user, profileURL)
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		fail(err)
	}
	if err := os.WriteFile(outPath, []byte(content), 0o644); err != nil {
		fail(err)
	}
	fmt.Printf("已同步 %s 的力扣公开解题统计：简单 %d、中等 %d、困难 %d，共 %d 题。\n",
		*user, stats.accepted["EASY"], stats.accepted["MEDIUM"], stats.accepted["HARD"], stats.totalAccepted())
	fmt.Printf("已写入 %s（仅公开数据，不包含 Cookie 或登录凭证）。\n", outPath)
}

type stats struct {
	accepted, failed, untouched map[string]int
}

func (s stats) totalAccepted() int {
	return s.accepted["EASY"] + s.accepted["MEDIUM"] + s.accepted["HARD"]
}

func fetchStats(user, proxyAddr string) (stats, error) {
	payload := map[string]any{
		"query":     progressQuery,
		"variables": map[string]string{"userSlug": user},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return stats{}, err
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if strings.TrimSpace(proxyAddr) != "" {
		proxyURL, err := url.Parse(proxyAddr)
		if err != nil {
			return stats{}, fmt.Errorf("解析代理地址 %q：%w", proxyAddr, err)
		}
		transport.Proxy = http.ProxyURL(proxyURL)
	}
	client := &http.Client{Timeout: 25 * time.Second, Transport: transport}
	req, err := http.NewRequest(http.MethodPost, "https://leetcode.cn/graphql/", bytes.NewReader(body))
	if err != nil {
		return stats{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
	req.Header.Set("Referer", "https://leetcode.cn/u/"+url.PathEscape(user)+"/")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) algo-lcsync/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return stats{}, fmt.Errorf("请求力扣失败（检查代理 %s 与网络）：%w", proxyAddr, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return stats{}, fmt.Errorf("读取力扣响应：%w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return stats{}, fmt.Errorf("力扣返回 HTTP %d：%s", resp.StatusCode, snippet(raw))
	}
	var gql graphQLResponse
	if err := json.Unmarshal(raw, &gql); err != nil {
		return stats{}, fmt.Errorf("解析力扣响应：%w；原文：%s", err, snippet(raw))
	}
	if len(gql.Errors) > 0 {
		return stats{}, fmt.Errorf("力扣 GraphQL 返回错误：%s", gql.Errors[0].Message)
	}
	p := gql.Data.Progress
	if len(p.Accepted)+len(p.Failed)+len(p.Untouched) == 0 {
		return stats{}, fmt.Errorf("力扣响应中没有解题统计（用户名 %q 是否正确？接口是否变化？）：%s", user, snippet(raw))
	}
	out := stats{
		accepted:  map[string]int{},
		failed:    map[string]int{},
		untouched: map[string]int{},
	}
	for _, x := range p.Accepted {
		out.accepted[x.Difficulty] = x.Count
	}
	for _, x := range p.Failed {
		out.failed[x.Difficulty] = x.Count
	}
	for _, x := range p.Untouched {
		out.untouched[x.Difficulty] = x.Count
	}
	return out, nil
}

func render(s stats, user, profileURL string) string {
	now := time.Now().In(time.FixedZone("Asia/Shanghai", 8*60*60)).Format("2006-01-02 15:04 MST")
	levels := []struct {
		key, label string
	}{
		{"EASY", "简单"},
		{"MEDIUM", "中等"},
		{"HARD", "困难"},
	}
	var b strings.Builder
	b.WriteString("# 力扣账号联动与公开数据快照\n\n")
	fmt.Fprintf(&b, "- **账号**：[%s](%s)\n", user, profileURL)
	fmt.Fprintf(&b, "- **同步时间**：%s\n", now)
	b.WriteString("- **数据来源**：力扣中国站公开 GraphQL（`userProfileUserQuestionProgressV2`），只读公开统计\n")
	b.WriteString("- **凭证**：本工具不使用、不保存密码、验证码、Cookie 或 Token\n")
	b.WriteString("- **同步命令**：`go run ./tools/lcsync`（配置见根目录 `leetcode.json`）\n\n")
	b.WriteString("## 全站解题统计\n\n")
	b.WriteString("| 难度 | 已解决 | 尝试未通过 | 未开始 | 题库合计 | 已解决占比 |\n| --- | ---: | ---: | ---: | ---: | ---: |\n")
	totalAccepted, totalQuestions := 0, 0
	acceptedByLabel := map[string]int{}
	for _, lv := range levels {
		a, f, u := s.accepted[lv.key], s.failed[lv.key], s.untouched[lv.key]
		total := a + f + u
		rate := 0.0
		if total > 0 {
			rate = float64(a) * 100 / float64(total)
		}
		totalAccepted += a
		totalQuestions += total
		acceptedByLabel[lv.label] = a
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %d | %.1f%% |\n", lv.label, a, f, u, total, rate)
	}
	overallRate := 0.0
	if totalQuestions > 0 {
		overallRate = float64(totalAccepted) * 100 / float64(totalQuestions)
	}
	fmt.Fprintf(&b, "| **合计** | **%d** | **%d** | **%d** | **%d** | **%.1f%%** |\n\n",
		totalAccepted, s.failed["EASY"]+s.failed["MEDIUM"]+s.failed["HARD"],
		s.untouched["EASY"]+s.untouched["MEDIUM"]+s.untouched["HARD"], totalQuestions, overallRate)
	fmt.Fprintf(&b, "当前账号已经解决 **%d** 道题：简单 %d、中等 %d、困难 %d。\n\n",
		totalAccepted, acceptedByLabel["简单"], acceptedByLabel["中等"], acceptedByLabel["困难"])
	b.WriteString("> 说明：「已解决」是力扣账号的全站历史数据，不等于本工程的 30 天计划进度，也不代表这些题都还需要重刷。结合自己的薄弱题型，优先完成 `PLAN.md` 中的安排和错题复盘。\n\n")
	b.WriteString("## 本地如何联动\n\n")
	b.WriteString("1. **本工程进度**：在 VS Code 中打开 [30 天计划](../PLAN.md)，完成一项就把 `[ ]` 改为 `[x]`；运行 `go run ./tools/progress` 统计本地刷题进度。\n")
	b.WriteString("2. **公开数据同步**：在工程根目录运行 `go run ./tools/lcsync` 或 VS Code 任务「工程: 同步力扣账号数据」，即可刷新本页统计。\n")
	b.WriteString("3. **在线拉题、测试与提交**：本机 VS Code 已安装 `LeetCode.vscode-leetcode`，端点设为 `leetcode-cn`（中国站）、默认语言为 `golang`。首次使用请在 VS Code 命令面板执行 `LeetCode: Sign In`，按插件提示由本人完成登录；然后使用 LeetCode 侧边栏或命令面板拉题、Test、Submit。详细步骤与注意事项见 [力扣插件联动说明](leetcode-integration.md)。\n")
	b.WriteString("4. **数据边界**：插件登录状态保存在你本机的 VS Code 中，在线提交与账号服务协议由力扣提供；本工程不会代你登录或自动提交。\n\n")
	b.WriteString("## 如果同步失败\n\n")
	b.WriteString("- 确认本地代理（默认 `http://127.0.0.1:7897`）正在运行；可临时指定：`go run ./tools/lcsync -proxy http://127.0.0.1:7897`。\n")
	b.WriteString("- 如果公开接口字段变化，工具会保留上一次成功的本页内容。此时仍可手动查看 [力扣个人主页](https://leetcode.cn/u/" + user + "/)。\n")
	return b.String()
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("读取 %s：%w", path, err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("解析 %s：%w", path, err)
	}
	return nil
}

func snippet(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 300 {
		return s[:300] + "…"
	}
	return s
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "lcsync:", err)
	os.Exit(1)
}
