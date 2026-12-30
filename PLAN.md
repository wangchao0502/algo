# 30 天 Go 算法面试冲刺计划

> 目标：用 30 天把高频题型连成体系，能在面试中讲清思路、写出正确代码并主动验证边界。
> 适合：有开发经验、正在准备 Go 研发岗面试的工程师。每天建议投入 2–3 小时，周末保留模拟与复盘时间。
> 开始日期：____ 年 __ 月 __ 日　｜　计划完成日期：____ 年 __ 月 __ 日

## 怎么使用这份计划

1. **先做后看**：在 `practice/` 找到当天题目目录，打开 `practice/dayNN/<题号-slug>/solution.go` 的函数/类型骨架和 TODO 写实现，同目录的 `solution_test.go` 已准备好。读题只看参考 README 的「题目描述（意译）」，卡住 20–25 分钟再看讲解和参考实现。
2. **以能独立复现为准**：看懂不算完成。能在不看题解的情况下写出主解法、说出复杂度和正确性理由，再勾选题目。
3. **每天留下输出**：至少口述或写下「关键观察 → 状态/模板 → 易错点」三句话，并在复盘任务中记录错因。
4. **勾选方式**：把对应行的 `[ ]` 改成 `[x]`。计划、题目、每日打卡都分开计数，完成一项就勾一项。
5. **运行进度**：在 VS Code 任务中运行「工程: 查看刷题进度」，或在终端执行 `go run ./tools/progress`。无需联网即可统计本地勾选。
6. **题目链接说明**：每道题的「答题文件」是 `practice/` 中等待你实现的模板；「答案文件」是 `problems/` 中的参考实现；「讲解文件」是思路、多解法与易错点。建议先完成答题文件，再看答案和讲解。

> **已有刷题基础者的加速用法**：如果你能在 10 分钟内独立写出并讲清某题，仍花 5 分钟对照替代解法、复杂度与易错点后即可勾选；把省下的时间投入薄弱模块、困难题和模拟面试。本机账号同步时已有 700+ 道力扣解题记录（见 [账号快照](docs/leetcode-profile.md)），不要为了凑勾选重复抄写已经熟练的模板题。

当前题库：**70 道题**（简单 14 / 中等 42 / 困难 14），安排在 30 天中；Day 27 起不再加新题，进入错题重做与模拟面试。

## 总览

| 阶段 | 天数 | 新题 | 复盘/输出任务 | 重点 |
| --- | --- | ---: | ---: | --- |
| 第 1 周｜数组、哈希、滑动窗口与链表基础 | Day 1–7 | 18 | 17 | 把数组、哈希、滑动窗口与链表基础连成一套可复现的模板 |
| 第 2 周｜链表进阶、栈、二分与二叉树 | Day 8–14 | 19 | 16 | 掌握指针改写、单调栈、二分不变量与树上的递归 |
| 第 3 周｜树形 DP、图、回溯与动态规划 | Day 15–21 | 19 | 16 | 能在图、回溯与动态规划之间识别题型并写出状态/搜索树 |
| 第 4 周｜贪心、堆、前缀和与模拟面试 | Day 22–28 | 14 | 18 | 用贪心证明、堆结构和前缀和技巧补齐题型版图，并做错题与模拟 |
| 最后冲刺｜模拟面试与总复盘 | Day 29–30 | 0 | 9 | 限时模拟、表达训练与总复盘，保持手感直到面试 |

> 总计：70 道题、76 个复盘/输出任务、30 个每日打卡项。每道题在计划中只出现一次。

## 第 1 周｜数组、哈希、滑动窗口与链表基础

> **阶段目标**：把数组、哈希、滑动窗口与链表基础连成一套可复现的模板

### Day 1 · 环境启动：哈希与双指针

**聚焦**：先熟悉 VS Code 任务、测试与调试；用简单题建立手感。

**新题（3）**

- [ ] **1. 两数之和** · 简单 · [答题文件](practice/day01/0001-two-sum/solution.go) ｜ [答案文件](problems/01-array-two-pointers/0001-two-sum/solution.go) ｜ [讲解文件](problems/01-array-two-pointers/0001-two-sum/README.md)  <!-- problem:1 -->
- [ ] **283. 移动零** · 简单 · [答题文件](practice/day01/0283-move-zeroes/solution.go) ｜ [答案文件](problems/01-array-two-pointers/0283-move-zeroes/solution.go) ｜ [讲解文件](problems/01-array-two-pointers/0283-move-zeroes/README.md)  <!-- problem:283 -->
- [ ] **11. 盛最多水的容器** · 中等 · [答题文件](practice/day01/0011-container-with-most-water/solution.go) ｜ [答案文件](problems/01-array-two-pointers/0011-container-with-most-water/solution.go) ｜ [讲解文件](problems/01-array-two-pointers/0011-container-with-most-water/README.md)  <!-- problem:11 -->

**复盘与输出**

- [ ] 跑通当前题目的测试任务，确认能单步调试  <!-- review:1:1 -->
- [ ] 口述两数之和为什么可以用哈希表从 O(n²) 优化到 O(n)  <!-- review:1:2 -->
- [ ] **Day 1 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:1 -->

### Day 2 · 排序与双指针进阶

**聚焦**：重点掌握三数之和的去重，以及接雨水的按列贡献思维。

**新题（2）**

- [ ] **15. 三数之和** · 中等 · [答题文件](practice/day02/0015-3sum/solution.go) ｜ [答案文件](problems/01-array-two-pointers/0015-3sum/solution.go) ｜ [讲解文件](problems/01-array-two-pointers/0015-3sum/README.md)  <!-- problem:15 -->
- [ ] **42. 接雨水** · 困难 · [答题文件](practice/day02/0042-trapping-rain-water/solution.go) ｜ [答案文件](problems/01-array-two-pointers/0042-trapping-rain-water/solution.go) ｜ [讲解文件](problems/01-array-two-pointers/0042-trapping-rain-water/README.md)  <!-- problem:42 -->

**复盘与输出**

- [ ] 不看题解，手写一遍接雨水的双指针解法并说明为何移动较矮的一侧  <!-- review:2:1 -->
- [ ] **Day 2 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:2 -->

### Day 3 · 哈希表三连

**聚焦**：分组、连续序列、前缀和计数，体会前缀和与哈希表的配合。

**新题（3）**

- [ ] **49. 字母异位词分组** · 中等 · [答题文件](practice/day03/0049-group-anagrams/solution.go) ｜ [答案文件](problems/02-hash-table/0049-group-anagrams/solution.go) ｜ [讲解文件](problems/02-hash-table/0049-group-anagrams/README.md)  <!-- problem:49 -->
- [ ] **128. 最长连续序列** · 中等 · [答题文件](practice/day03/0128-longest-consecutive-sequence/solution.go) ｜ [答案文件](problems/02-hash-table/0128-longest-consecutive-sequence/solution.go) ｜ [讲解文件](problems/02-hash-table/0128-longest-consecutive-sequence/README.md)  <!-- problem:128 -->
- [ ] **560. 和为 K 的子数组** · 中等 · [答题文件](practice/day03/0560-subarray-sum-equals-k/solution.go) ｜ [答案文件](problems/02-hash-table/0560-subarray-sum-equals-k/solution.go) ｜ [讲解文件](problems/02-hash-table/0560-subarray-sum-equals-k/README.md)  <!-- problem:560 -->

**复盘与输出**

- [ ] 对比 560 和普通两数之和：为何是「先查再存」  <!-- review:3:1 -->
- [ ] **Day 3 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:3 -->

### Day 4 · 原地技巧与滑窗入门

**聚焦**：缺失的第一个正数用原地哈希；无重复字符子串建立滑窗模板。

**新题（2）**

- [ ] **41. 缺失的第一个正数** · 困难 · [答题文件](practice/day04/0041-first-missing-positive/solution.go) ｜ [答案文件](problems/02-hash-table/0041-first-missing-positive/solution.go) ｜ [讲解文件](problems/02-hash-table/0041-first-missing-positive/README.md)  <!-- problem:41 -->
- [ ] **3. 无重复字符的最长子串** · 中等 · [答题文件](practice/day04/0003-longest-substring-without-repeating-characters/solution.go) ｜ [答案文件](problems/03-sliding-window/0003-longest-substring-without-repeating-characters/solution.go) ｜ [讲解文件](problems/03-sliding-window/0003-longest-substring-without-repeating-characters/README.md)  <!-- problem:3 -->

**复盘与输出**

- [ ] 写出长度为 n 的数组，最多只有 1..n 这 n 个正整数，因此只需检查 n+1 以内的答案  <!-- review:4:1 -->
- [ ] **Day 4 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:4 -->

### Day 5 · 滑动窗口综合

**聚焦**：变长窗口、定长窗口和最小覆盖子串的状态维护。

**新题（3）**

- [ ] **209. 长度最小的子数组** · 中等 · [答题文件](practice/day05/0209-minimum-size-subarray-sum/solution.go) ｜ [答案文件](problems/03-sliding-window/0209-minimum-size-subarray-sum/solution.go) ｜ [讲解文件](problems/03-sliding-window/0209-minimum-size-subarray-sum/README.md)  <!-- problem:209 -->
- [ ] **438. 找到字符串中所有字母异位词** · 中等 · [答题文件](practice/day05/0438-find-all-anagrams-in-a-string/solution.go) ｜ [答案文件](problems/03-sliding-window/0438-find-all-anagrams-in-a-string/solution.go) ｜ [讲解文件](problems/03-sliding-window/0438-find-all-anagrams-in-a-string/README.md)  <!-- problem:438 -->
- [ ] **76. 最小覆盖子串** · 困难 · [答题文件](practice/day05/0076-minimum-window-substring/solution.go) ｜ [答案文件](problems/03-sliding-window/0076-minimum-window-substring/solution.go) ｜ [讲解文件](problems/03-sliding-window/0076-minimum-window-substring/README.md)  <!-- problem:76 -->

**复盘与输出**

- [ ] 不看题解，复写最小覆盖子串并检查 formed == required 的更新时机  <!-- review:5:1 -->
- [ ] **Day 5 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:5 -->

### Day 6 · 单调队列与链表基础

**聚焦**：滑动窗口最大值用单调队列；链表从合并与反转开始。

**新题（3）**

- [ ] **239. 滑动窗口最大值** · 困难 · [答题文件](practice/day06/0239-sliding-window-maximum/solution.go) ｜ [答案文件](problems/03-sliding-window/0239-sliding-window-maximum/solution.go) ｜ [讲解文件](problems/03-sliding-window/0239-sliding-window-maximum/README.md)  <!-- problem:239 -->
- [ ] **21. 合并两个有序链表** · 简单 · [答题文件](practice/day06/0021-merge-two-sorted-lists/solution.go) ｜ [答案文件](problems/04-linked-list/0021-merge-two-sorted-lists/solution.go) ｜ [讲解文件](problems/04-linked-list/0021-merge-two-sorted-lists/README.md)  <!-- problem:21 -->
- [ ] **206. 反转链表** · 简单 · [答题文件](practice/day06/0206-reverse-linked-list/solution.go) ｜ [答案文件](problems/04-linked-list/0206-reverse-linked-list/solution.go) ｜ [讲解文件](problems/04-linked-list/0206-reverse-linked-list/README.md)  <!-- problem:206 -->

**复盘与输出**

- [ ] 画出反转链表的每一步指针变化图  <!-- review:6:1 -->
- [ ] **Day 6 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:6 -->

### Day 7 · 第 1 周复盘：链表判环

**聚焦**：用 Floyd 判环串联 141/142，留出时间回看错题。

**新题（2）**

- [ ] **141. 环形链表** · 简单 · [答题文件](practice/day07/0141-linked-list-cycle/solution.go) ｜ [答案文件](problems/04-linked-list/0141-linked-list-cycle/solution.go) ｜ [讲解文件](problems/04-linked-list/0141-linked-list-cycle/README.md)  <!-- problem:141 -->
- [ ] **142. 环形链表 II** · 中等 · [答题文件](practice/day07/0142-linked-list-cycle-ii/solution.go) ｜ [答案文件](problems/04-linked-list/0142-linked-list-cycle-ii/solution.go) ｜ [讲解文件](problems/04-linked-list/0142-linked-list-cycle-ii/README.md)  <!-- problem:142 -->

**复盘与输出**

- [ ] 推导环形链表 II 中入环点的相遇距离公式  <!-- review:7:1 -->
- [ ] 回看第 1-6 天所有「易错点」，重做 1 道本周做错的题  <!-- review:7:2 -->
- [ ] 完成一次 45 分钟的周自测：限时 2 题，并口述复杂度  <!-- review:7:3 -->
- [ ] **Day 7 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:7 -->

## 第 2 周｜链表进阶、栈、二分与二叉树

> **阶段目标**：掌握指针改写、单调栈、二分不变量与树上的递归

### Day 8 · 链表高阶与 LRU

**聚焦**：虚拟头结点、局部反转、分组反转和双向链表设计。

**新题（3）**

- [ ] **92. 反转链表 II** · 中等 · [答题文件](practice/day08/0092-reverse-linked-list-ii/solution.go) ｜ [答案文件](problems/04-linked-list/0092-reverse-linked-list-ii/solution.go) ｜ [讲解文件](problems/04-linked-list/0092-reverse-linked-list-ii/README.md)  <!-- problem:92 -->
- [ ] **25. K 个一组翻转链表** · 困难 · [答题文件](practice/day08/0025-reverse-nodes-in-k-group/solution.go) ｜ [答案文件](problems/04-linked-list/0025-reverse-nodes-in-k-group/solution.go) ｜ [讲解文件](problems/04-linked-list/0025-reverse-nodes-in-k-group/README.md)  <!-- problem:25 -->
- [ ] **146. LRU 缓存** · 中等 · [答题文件](practice/day08/0146-lru-cache/solution.go) ｜ [答案文件](problems/04-linked-list/0146-lru-cache/solution.go) ｜ [讲解文件](problems/04-linked-list/0146-lru-cache/README.md)  <!-- problem:146 -->

**复盘与输出**

- [ ] 先白板写出 LRU 的节点结构与 Put 淘汰流程，再编码  <!-- review:8:1 -->
- [ ] **Day 8 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:8 -->

### Day 9 · 栈的基础与设计

**聚焦**：括号匹配、最小栈、字符串解码三种典型栈模型。

**新题（3）**

- [ ] **20. 有效的括号** · 简单 · [答题文件](practice/day09/0020-valid-parentheses/solution.go) ｜ [答案文件](problems/05-stack-and-queue/0020-valid-parentheses/solution.go) ｜ [讲解文件](problems/05-stack-and-queue/0020-valid-parentheses/README.md)  <!-- problem:20 -->
- [ ] **155. 最小栈** · 中等 · [答题文件](practice/day09/0155-min-stack/solution.go) ｜ [答案文件](problems/05-stack-and-queue/0155-min-stack/solution.go) ｜ [讲解文件](problems/05-stack-and-queue/0155-min-stack/README.md)  <!-- problem:155 -->
- [ ] **394. 字符串解码** · 中等 · [答题文件](practice/day09/0394-decode-string/solution.go) ｜ [答案文件](problems/05-stack-and-queue/0394-decode-string/solution.go) ｜ [讲解文件](problems/05-stack-and-queue/0394-decode-string/README.md)  <!-- problem:394 -->

**复盘与输出**

- [ ] 解释字符串解码中数字栈和字符串栈各自保存什么  <!-- review:9:1 -->
- [ ] **Day 9 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:9 -->

### Day 10 · 单调栈

**聚焦**：每日温度是单调栈模板；柱状图是左右扩展与哨兵的模板。

**新题（2）**

- [ ] **739. 每日温度** · 中等 · [答题文件](practice/day10/0739-daily-temperatures/solution.go) ｜ [答案文件](problems/05-stack-and-queue/0739-daily-temperatures/solution.go) ｜ [讲解文件](problems/05-stack-and-queue/0739-daily-temperatures/README.md)  <!-- problem:739 -->
- [ ] **84. 柱状图中最大的矩形** · 困难 · [答题文件](practice/day10/0084-largest-rectangle-in-histogram/solution.go) ｜ [答案文件](problems/05-stack-and-queue/0084-largest-rectangle-in-histogram/solution.go) ｜ [讲解文件](problems/05-stack-and-queue/0084-largest-rectangle-in-histogram/README.md)  <!-- problem:84 -->

**复盘与输出**

- [ ] 用一句话说清单调栈的「弹出条件」和「弹出后算什么」  <!-- review:10:1 -->
- [ ] **Day 10 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:10 -->

### Day 11 · 二分查找基础

**聚焦**：统一闭区间/左闭右开模板；旋转数组判断哪一半有序。

**新题（3）**

- [ ] **704. 二分查找** · 简单 · [答题文件](practice/day11/0704-binary-search/solution.go) ｜ [答案文件](problems/06-binary-search/0704-binary-search/solution.go) ｜ [讲解文件](problems/06-binary-search/0704-binary-search/README.md)  <!-- problem:704 -->
- [ ] **35. 搜索插入位置** · 简单 · [答题文件](practice/day11/0035-search-insert-position/solution.go) ｜ [答案文件](problems/06-binary-search/0035-search-insert-position/solution.go) ｜ [讲解文件](problems/06-binary-search/0035-search-insert-position/README.md)  <!-- problem:35 -->
- [ ] **33. 搜索旋转排序数组** · 中等 · [答题文件](practice/day11/0033-search-in-rotated-sorted-array/solution.go) ｜ [答案文件](problems/06-binary-search/0033-search-in-rotated-sorted-array/solution.go) ｜ [讲解文件](problems/06-binary-search/0033-search-in-rotated-sorted-array/README.md)  <!-- problem:33 -->

**复盘与输出**

- [ ] 在纸上分别写出闭区间和左闭右开两种二分的循环不变量  <!-- review:11:1 -->
- [ ] **Day 11 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:11 -->

### Day 12 · 二分进阶

**聚焦**：左右边界、旋转数组最小值和两个有序数组的中位数。

**新题（3）**

- [ ] **34. 在排序数组中查找元素的第一个和最后一个位置** · 中等 · [答题文件](practice/day12/0034-find-first-and-last-position-of-element-in-sorted-array/solution.go) ｜ [答案文件](problems/06-binary-search/0034-find-first-and-last-position-of-element-in-sorted-array/solution.go) ｜ [讲解文件](problems/06-binary-search/0034-find-first-and-last-position-of-element-in-sorted-array/README.md)  <!-- problem:34 -->
- [ ] **153. 寻找旋转排序数组中的最小值** · 中等 · [答题文件](practice/day12/0153-find-minimum-in-rotated-sorted-array/solution.go) ｜ [答案文件](problems/06-binary-search/0153-find-minimum-in-rotated-sorted-array/solution.go) ｜ [讲解文件](problems/06-binary-search/0153-find-minimum-in-rotated-sorted-array/README.md)  <!-- problem:153 -->
- [ ] **4. 寻找两个正序数组的中位数** · 困难 · [答题文件](practice/day12/0004-median-of-two-sorted-arrays/solution.go) ｜ [答案文件](problems/06-binary-search/0004-median-of-two-sorted-arrays/solution.go) ｜ [讲解文件](problems/06-binary-search/0004-median-of-two-sorted-arrays/README.md)  <!-- problem:4 -->

**复盘与输出**

- [ ] 解释第 4 题如何把问题转化为「找第 k 小」或「划分数组」  <!-- review:12:1 -->
- [ ] **Day 12 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:12 -->

### Day 13 · 二叉树遍历与 BST

**聚焦**：中序、层序、验证 BST 的递归上下界。

**新题（3）**

- [ ] **94. 二叉树的中序遍历** · 简单 · [答题文件](practice/day13/0094-binary-tree-inorder-traversal/solution.go) ｜ [答案文件](problems/07-binary-tree/0094-binary-tree-inorder-traversal/solution.go) ｜ [讲解文件](problems/07-binary-tree/0094-binary-tree-inorder-traversal/README.md)  <!-- problem:94 -->
- [ ] **102. 二叉树的层序遍历** · 中等 · [答题文件](practice/day13/0102-binary-tree-level-order-traversal/solution.go) ｜ [答案文件](problems/07-binary-tree/0102-binary-tree-level-order-traversal/solution.go) ｜ [讲解文件](problems/07-binary-tree/0102-binary-tree-level-order-traversal/README.md)  <!-- problem:102 -->
- [ ] **98. 验证二叉搜索树** · 中等 · [答题文件](practice/day13/0098-validate-binary-search-tree/solution.go) ｜ [答案文件](problems/07-binary-tree/0098-validate-binary-search-tree/solution.go) ｜ [讲解文件](problems/07-binary-tree/0098-validate-binary-search-tree/README.md)  <!-- problem:98 -->

**复盘与输出**

- [ ] 用显式栈手写中序遍历，思考 Morris 遍历的空间优化  <!-- review:13:1 -->
- [ ] **Day 13 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:13 -->

### Day 14 · 第 2 周复盘：树结构的递归

**聚焦**：还原二叉树、最近公共祖先，并回顾本周栈/二分/树。

**新题（2）**

- [ ] **105. 从前序与中序遍历序列构造二叉树** · 中等 · [答题文件](practice/day14/0105-construct-binary-tree-from-preorder-and-inorder-traversal/solution.go) ｜ [答案文件](problems/07-binary-tree/0105-construct-binary-tree-from-preorder-and-inorder-traversal/solution.go) ｜ [讲解文件](problems/07-binary-tree/0105-construct-binary-tree-from-preorder-and-inorder-traversal/README.md)  <!-- problem:105 -->
- [ ] **236. 二叉树的最近公共祖先** · 中等 · [答题文件](practice/day14/0236-lowest-common-ancestor-of-a-binary-tree/solution.go) ｜ [答案文件](problems/07-binary-tree/0236-lowest-common-ancestor-of-a-binary-tree/solution.go) ｜ [讲解文件](problems/07-binary-tree/0236-lowest-common-ancestor-of-a-binary-tree/README.md)  <!-- problem:236 -->

**复盘与输出**

- [ ] 画出从前序和中序还原二叉树的递归过程  <!-- review:14:1 -->
- [ ] 回看第 8-13 天错题，重做 1 道本周做错的题  <!-- review:14:2 -->
- [ ] 完成一次 45 分钟的周自测：限时 2 题  <!-- review:14:3 -->
- [ ] **Day 14 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:14 -->

## 第 3 周｜树形 DP、图、回溯与动态规划

> **阶段目标**：能在图、回溯与动态规划之间识别题型并写出状态/搜索树

### Day 15 · 树形 DP 与图入门

**聚焦**：最大路径和的 DFS 返回值设计；岛屿与省份的连通性。

**新题（3）**

- [ ] **124. 二叉树中的最大路径和** · 困难 · [答题文件](practice/day15/0124-binary-tree-maximum-path-sum/solution.go) ｜ [答案文件](problems/07-binary-tree/0124-binary-tree-maximum-path-sum/solution.go) ｜ [讲解文件](problems/07-binary-tree/0124-binary-tree-maximum-path-sum/README.md)  <!-- problem:124 -->
- [ ] **200. 岛屿数量** · 中等 · [答题文件](practice/day15/0200-number-of-islands/solution.go) ｜ [答案文件](problems/08-graph-search/0200-number-of-islands/solution.go) ｜ [讲解文件](problems/08-graph-search/0200-number-of-islands/README.md)  <!-- problem:200 -->
- [ ] **547. 省份数量** · 中等 · [答题文件](practice/day15/0547-number-of-provinces/solution.go) ｜ [答案文件](problems/08-graph-search/0547-number-of-provinces/solution.go) ｜ [讲解文件](problems/08-graph-search/0547-number-of-provinces/README.md)  <!-- problem:547 -->

**复盘与输出**

- [ ] 对比岛屿数量 DFS/BFS 与省份数量并查集的适用场景  <!-- review:15:1 -->
- [ ] **Day 15 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:15 -->

### Day 16 · 图搜索三连

**聚焦**：多源 BFS、拓扑排序、无权图最短路径。

**新题（3）**

- [ ] **994. 腐烂的橘子** · 中等 · [答题文件](practice/day16/0994-rotting-oranges/solution.go) ｜ [答案文件](problems/08-graph-search/0994-rotting-oranges/solution.go) ｜ [讲解文件](problems/08-graph-search/0994-rotting-oranges/README.md)  <!-- problem:994 -->
- [ ] **207. 课程表** · 中等 · [答题文件](practice/day16/0207-course-schedule/solution.go) ｜ [答案文件](problems/08-graph-search/0207-course-schedule/solution.go) ｜ [讲解文件](problems/08-graph-search/0207-course-schedule/README.md)  <!-- problem:207 -->
- [ ] **127. 单词接龙** · 困难 · [答题文件](practice/day16/0127-word-ladder/solution.go) ｜ [答案文件](problems/08-graph-search/0127-word-ladder/solution.go) ｜ [讲解文件](problems/08-graph-search/0127-word-ladder/README.md)  <!-- problem:127 -->

**复盘与输出**

- [ ] 说明课程表为何可以用入度队列判断有环；写出 BFS 层数统计方式  <!-- review:16:1 -->
- [ ] **Day 16 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:16 -->

### Day 17 · 回溯入门

**聚焦**：子集、全排列、组合总和的决策树与剪枝。

**新题（3）**

- [ ] **78. 子集** · 中等 · [答题文件](practice/day17/0078-subsets/solution.go) ｜ [答案文件](problems/09-backtracking/0078-subsets/solution.go) ｜ [讲解文件](problems/09-backtracking/0078-subsets/README.md)  <!-- problem:78 -->
- [ ] **46. 全排列** · 中等 · [答题文件](practice/day17/0046-permutations/solution.go) ｜ [答案文件](problems/09-backtracking/0046-permutations/solution.go) ｜ [讲解文件](problems/09-backtracking/0046-permutations/README.md)  <!-- problem:46 -->
- [ ] **39. 组合总和** · 中等 · [答题文件](practice/day17/0039-combination-sum/solution.go) ｜ [答案文件](problems/09-backtracking/0039-combination-sum/solution.go) ｜ [讲解文件](problems/09-backtracking/0039-combination-sum/README.md)  <!-- problem:39 -->

**复盘与输出**

- [ ] 画出全排列的决策树，标出 used 数组的状态变化  <!-- review:17:1 -->
- [ ] **Day 17 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:17 -->

### Day 18 · 回溯进阶

**聚焦**：括号生成的合法性剪枝；网格单词搜索的现场恢复。

**新题（2）**

- [ ] **22. 括号生成** · 中等 · [答题文件](practice/day18/0022-generate-parentheses/solution.go) ｜ [答案文件](problems/09-backtracking/0022-generate-parentheses/solution.go) ｜ [讲解文件](problems/09-backtracking/0022-generate-parentheses/README.md)  <!-- problem:22 -->
- [ ] **79. 单词搜索** · 中等 · [答题文件](practice/day18/0079-word-search/solution.go) ｜ [答案文件](problems/09-backtracking/0079-word-search/solution.go) ｜ [讲解文件](problems/09-backtracking/0079-word-search/README.md)  <!-- problem:79 -->

**复盘与输出**

- [ ] 尝试用 BFS 或迭代写出括号生成，比较与回溯的差异  <!-- review:18:1 -->
- [ ] **Day 18 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:18 -->

### Day 19 · N 皇后与 DP 入门

**聚焦**：N 皇后展示多维剪枝；爬楼梯和股票题建立 DP 三问。

**新题（3）**

- [ ] **51. N 皇后** · 困难 · [答题文件](practice/day19/0051-n-queens/solution.go) ｜ [答案文件](problems/09-backtracking/0051-n-queens/solution.go) ｜ [讲解文件](problems/09-backtracking/0051-n-queens/README.md)  <!-- problem:51 -->
- [ ] **70. 爬楼梯** · 简单 · [答题文件](practice/day19/0070-climbing-stairs/solution.go) ｜ [答案文件](problems/10-dynamic-programming/0070-climbing-stairs/solution.go) ｜ [讲解文件](problems/10-dynamic-programming/0070-climbing-stairs/README.md)  <!-- problem:70 -->
- [ ] **121. 买卖股票的最佳时机** · 简单 · [答题文件](practice/day19/0121-best-time-to-buy-and-sell-stock/solution.go) ｜ [答案文件](problems/10-dynamic-programming/0121-best-time-to-buy-and-sell-stock/solution.go) ｜ [讲解文件](problems/10-dynamic-programming/0121-best-time-to-buy-and-sell-stock/README.md)  <!-- problem:121 -->

**复盘与输出**

- [ ] 用 O(1) 空间写爬楼梯，并解释滚动变量的更新顺序  <!-- review:19:1 -->
- [ ] **Day 19 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:19 -->

### Day 20 · 动态规划核心

**聚焦**：打家劫舍、LIS、零钱兑换的状态定义与遍历顺序。

**新题（3）**

- [ ] **198. 打家劫舍** · 中等 · [答题文件](practice/day20/0198-house-robber/solution.go) ｜ [答案文件](problems/10-dynamic-programming/0198-house-robber/solution.go) ｜ [讲解文件](problems/10-dynamic-programming/0198-house-robber/README.md)  <!-- problem:198 -->
- [ ] **300. 最长递增子序列** · 中等 · [答题文件](practice/day20/0300-longest-increasing-subsequence/solution.go) ｜ [答案文件](problems/10-dynamic-programming/0300-longest-increasing-subsequence/solution.go) ｜ [讲解文件](problems/10-dynamic-programming/0300-longest-increasing-subsequence/README.md)  <!-- problem:300 -->
- [ ] **322. 零钱兑换** · 中等 · [答题文件](practice/day20/0322-coin-change/solution.go) ｜ [答案文件](problems/10-dynamic-programming/0322-coin-change/solution.go) ｜ [讲解文件](problems/10-dynamic-programming/0322-coin-change/README.md)  <!-- problem:322 -->

**复盘与输出**

- [ ] 对比 LIS 的 O(n²) 与 O(n log n) 做法；说明零钱兑换的遍历顺序为何是外层金额  <!-- review:20:1 -->
- [ ] **Day 20 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:20 -->

### Day 21 · 第 3 周复盘：双序列 DP

**聚焦**：LCS 与编辑距离，并回顾本周图和回溯。

**新题（2）**

- [ ] **1143. 最长公共子序列** · 中等 · [答题文件](practice/day21/1143-longest-common-subsequence/solution.go) ｜ [答案文件](problems/10-dynamic-programming/1143-longest-common-subsequence/solution.go) ｜ [讲解文件](problems/10-dynamic-programming/1143-longest-common-subsequence/README.md)  <!-- problem:1143 -->
- [ ] **72. 编辑距离** · 困难 · [答题文件](practice/day21/0072-edit-distance/solution.go) ｜ [答案文件](problems/10-dynamic-programming/0072-edit-distance/solution.go) ｜ [讲解文件](problems/10-dynamic-programming/0072-edit-distance/README.md)  <!-- problem:72 -->

**复盘与输出**

- [ ] 写出编辑距离的状态转移，并手算 word1=horse、word2=ros  <!-- review:21:1 -->
- [ ] 回看第 15-20 天错题，重做 1 道本周做错的题  <!-- review:21:2 -->
- [ ] 完成一次 60 分钟自测：限时 2 道中等或 1 道困难  <!-- review:21:3 -->
- [ ] **Day 21 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:21 -->

## 第 4 周｜贪心、堆、前缀和与模拟面试

> **阶段目标**：用贪心证明、堆结构和前缀和技巧补齐题型版图，并做错题与模拟

### Day 22 · 贪心：覆盖与区间

**聚焦**：跳跃游戏 I/II、无重叠区间，重点练习贪心证明。

**新题（3）**

- [ ] **55. 跳跃游戏** · 中等 · [答题文件](practice/day22/0055-jump-game/solution.go) ｜ [答案文件](problems/11-greedy/0055-jump-game/solution.go) ｜ [讲解文件](problems/11-greedy/0055-jump-game/README.md)  <!-- problem:55 -->
- [ ] **45. 跳跃游戏 II** · 中等 · [答题文件](practice/day22/0045-jump-game-ii/solution.go) ｜ [答案文件](problems/11-greedy/0045-jump-game-ii/solution.go) ｜ [讲解文件](problems/11-greedy/0045-jump-game-ii/README.md)  <!-- problem:45 -->
- [ ] **435. 无重叠区间** · 中等 · [答题文件](practice/day22/0435-non-overlapping-intervals/solution.go) ｜ [答案文件](problems/11-greedy/0435-non-overlapping-intervals/solution.go) ｜ [讲解文件](problems/11-greedy/0435-non-overlapping-intervals/README.md)  <!-- problem:435 -->

**复盘与输出**

- [ ] 分别用一句话证明跳跃游戏 II 与无重叠区间的贪心选择  <!-- review:22:1 -->
- [ ] **Day 22 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:22 -->

### Day 23 · 贪心：相邻与切分

**聚焦**：划分字母区间用最后出现位置；分发糖果用两次扫描。

**新题（2）**

- [ ] **763. 划分字母区间** · 中等 · [答题文件](practice/day23/0763-partition-labels/solution.go) ｜ [答案文件](problems/11-greedy/0763-partition-labels/solution.go) ｜ [讲解文件](problems/11-greedy/0763-partition-labels/README.md)  <!-- problem:763 -->
- [ ] **135. 分发糖果** · 困难 · [答题文件](practice/day23/0135-candy/solution.go) ｜ [答案文件](problems/11-greedy/0135-candy/solution.go) ｜ [讲解文件](problems/11-greedy/0135-candy/README.md)  <!-- problem:135 -->

**复盘与输出**

- [ ] 不看题解，复写分发糖果并检查相等分数线  <!-- review:23:1 -->
- [ ] **Day 23 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:23 -->

### Day 24 · 堆与 Top K

**聚焦**：第 K 大、前 K 高频、合并 K 个有序链表。

**新题（3）**

- [ ] **215. 数组中的第 K 个最大元素** · 中等 · [答题文件](practice/day24/0215-kth-largest-element-in-an-array/solution.go) ｜ [答案文件](problems/12-heap-top-k/0215-kth-largest-element-in-an-array/solution.go) ｜ [讲解文件](problems/12-heap-top-k/0215-kth-largest-element-in-an-array/README.md)  <!-- problem:215 -->
- [ ] **347. 前 K 个高频元素** · 中等 · [答题文件](practice/day24/0347-top-k-frequent-elements/solution.go) ｜ [答案文件](problems/12-heap-top-k/0347-top-k-frequent-elements/solution.go) ｜ [讲解文件](problems/12-heap-top-k/0347-top-k-frequent-elements/README.md)  <!-- problem:347 -->
- [ ] **23. 合并 K 个升序链表** · 困难 · [答题文件](practice/day24/0023-merge-k-sorted-lists/solution.go) ｜ [答案文件](problems/12-heap-top-k/0023-merge-k-sorted-lists/solution.go) ｜ [讲解文件](problems/12-heap-top-k/0023-merge-k-sorted-lists/README.md)  <!-- problem:23 -->

**复盘与输出**

- [ ] 比较快速选择与堆在平均/最坏时间上的差异，写出 heap.Interface 的四个方法  <!-- review:24:1 -->
- [ ] **Day 24 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:24 -->

### Day 25 · 对顶堆与位运算入门

**聚焦**：数据流中位数；异或消去律；一维前缀和。

**新题（3）**

- [ ] **295. 数据流的中位数** · 困难 · [答题文件](practice/day25/0295-find-median-from-data-stream/solution.go) ｜ [答案文件](problems/12-heap-top-k/0295-find-median-from-data-stream/solution.go) ｜ [讲解文件](problems/12-heap-top-k/0295-find-median-from-data-stream/README.md)  <!-- problem:295 -->
- [ ] **136. 只出现一次的数字** · 简单 · [答题文件](practice/day25/0136-single-number/solution.go) ｜ [答案文件](problems/13-prefix-sum-bit/0136-single-number/solution.go) ｜ [讲解文件](problems/13-prefix-sum-bit/0136-single-number/README.md)  <!-- problem:136 -->
- [ ] **303. 区域和检索 - 数组不可变** · 简单 · [答题文件](practice/day25/0303-range-sum-query-immutable/solution.go) ｜ [答案文件](problems/13-prefix-sum-bit/0303-range-sum-query-immutable/solution.go) ｜ [讲解文件](problems/13-prefix-sum-bit/0303-range-sum-query-immutable/README.md)  <!-- problem:303 -->

**复盘与输出**

- [ ] 为数据流中位数列出插入后的平衡与中位数计算规则  <!-- review:25:1 -->
- [ ] **Day 25 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:25 -->

### Day 26 · 前缀和与位运算收尾

**聚焦**：二维前缀和的容斥、前后缀分解、按位 DP。

**新题（3）**

- [ ] **338. 比特位计数** · 简单 · [答题文件](practice/day26/0338-counting-bits/solution.go) ｜ [答案文件](problems/13-prefix-sum-bit/0338-counting-bits/solution.go) ｜ [讲解文件](problems/13-prefix-sum-bit/0338-counting-bits/README.md)  <!-- problem:338 -->
- [ ] **238. 除自身以外数组的乘积** · 中等 · [答题文件](practice/day26/0238-product-of-array-except-self/solution.go) ｜ [答案文件](problems/13-prefix-sum-bit/0238-product-of-array-except-self/solution.go) ｜ [讲解文件](problems/13-prefix-sum-bit/0238-product-of-array-except-self/README.md)  <!-- problem:238 -->
- [ ] **304. 二维区域和检索 - 矩阵不可变** · 中等 · [答题文件](practice/day26/0304-range-sum-query-2d-immutable/solution.go) ｜ [答案文件](problems/13-prefix-sum-bit/0304-range-sum-query-2d-immutable/solution.go) ｜ [讲解文件](problems/13-prefix-sum-bit/0304-range-sum-query-2d-immutable/README.md)  <!-- problem:304 -->

**复盘与输出**

- [ ] 手写二维前缀和的查询公式并代入一个 2×2 子矩阵验证  <!-- review:26:1 -->
- [ ] **Day 26 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:26 -->

### Day 27 · 错题重做日

**聚焦**：不再做新题，针对本周与全程错题做二次复现。

**新题（0）**：今天不安排新题，专注复盘与模拟。

**复盘与输出**

- [ ] 从 Day 22-26 中挑 3 道曾经卡住的题，限时独立重做  <!-- review:27:1 -->
- [ ] 把仍然做不出的题整理成「触发条件 → 关键观察 → 模板」三行笔记  <!-- review:27:2 -->
- [ ] 运行全部测试，确认参考代码仍全部通过  <!-- review:27:3 -->
- [ ] **Day 27 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:27 -->

### Day 28 · 第二次模拟面试

**聚焦**：按面试节奏完成 1 道中等 + 1 道困难，重点练习边写边讲。

**新题（0）**：今天不安排新题，专注复盘与模拟。

**复盘与输出**

- [ ] 从图和回溯模块各选 1 题，45 分钟内完成编码与复杂度分析  <!-- review:28:1 -->
- [ ] 限时完成后对照题解，只记录思路差异，不抄代码  <!-- review:28:2 -->
- [ ] 口述 3 个 Go 并发或内存模型相关问题（参考 docs/go-interview-checklist.md）  <!-- review:28:3 -->
- [ ] **Day 28 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:28 -->

## 最后冲刺｜模拟面试与总复盘

> **阶段目标**：限时模拟、表达训练与总复盘，保持手感直到面试

### Day 29 · 第三次模拟面试

**聚焦**：按字节跳动常见风格组合：数组/DP/链表/堆，训练沟通与边界测试。

**新题（0）**：今天不安排新题，专注复盘与模拟。

**复盘与输出**

- [ ] 从数组中选 1 道双指针、从 DP 或贪心中选 1 道、从链表或堆中选 1 道，限时 75 分钟  <!-- review:29:1 -->
- [ ] 每道题先讲思路与复杂度，再开始编码；主动补充 3 类边界测试  <!-- review:29:2 -->
- [ ] 整理本轮模拟中的表达问题与追问点  <!-- review:29:3 -->
- [ ] **Day 29 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:29 -->

### Day 30 · 总复盘与面试准备

**聚焦**：收束算法模板，准备项目经历和反问问题。

**新题（0）**：今天不安排新题，专注复盘与模拟。

**复盘与输出**

- [ ] 对照 PLAN 把所有错题按「已掌握 / 需复习」标记  <!-- review:30:1 -->
- [ ] 用 3 分钟讲清一个最有代表性的项目：背景、难点、方案、结果、反思  <!-- review:30:2 -->
- [ ] 准备 3 个反问面试官的问题，并做一次 10 分钟自我介绍  <!-- review:30:3 -->
- [ ] 运行 go run ./tools/verify 与全部测试，确认工程状态  <!-- review:30:4 -->
- [ ] **Day 30 打卡完成**（新题全部能独立复现，且已记录错因）  <!-- day:30 -->

## 完成标准与调整建议

- **一刷完成**：题目复选框全部勾选只是及格线；每道题至少能口述主解法的关键观察、时间/空间复杂度和一个边界陷阱。
- **某天没完成**：不要顺延堆积。优先保住复盘与模拟日，把未完成的新题移到最近的缓冲时段，或在 Day 27 集中补齐。
- **二刷重点**：优先做错过的、超过 25 分钟才做出主解法的、以及无法解释正确性的题。二刷时遮住讲解，限时独立完成。
- **面试前 3 天**：不再大量开新题，只做高频错题与限时模拟，保持每天 30 分钟手写代码手感。
