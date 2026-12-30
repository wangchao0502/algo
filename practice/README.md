# 练习区：在这里写你的解答

> `practice/` 是你自己的答题区；[题目总索引](../docs/problem-index.md) 指向的 `problems/` 是教材与参考答案；`playground/` 是力扣扩展在线拉题区。练习区是独立 Go 模块 `algo-practice`，未完成的 TODO 不会影响主工程 `go test ./...`。

## 三步开始

1. 打开 [30 天计划](../PLAN.md)，找到当天的题目。
2. 进入 `practice/dayNN/<题号-slug>/`，打开 [示例：两数之和的练习模板](day01/0001-two-sum/solution.go)。`solution.go` 里只有函数/类型签名和 `TODO`；把自己的实现写在 TODO 处。
3. 保持当前文件在编辑器里，按 `Ctrl+Shift+P` → `Tasks: Run Task` → 「Go: 测试当前题目」；或在题目目录终端运行 `go test -v -count=1 .`。测试通过后再回到 PLAN 勾选。

## 练习规则

- 每道题的 `solution.go` 是独立包（`package practice`），模板只保留主接口。只修改函数/方法体；需要字段、私有类型或辅助函数时自行添加，不要改包名。
- `solution_test.go` 已写好，只测试主接口；不要修改测试断言来“通过”。如果确认测试本身有误，再修测试并在提交说明里写明原因。
- 链表/树的 `ListNode`、`TreeNode` 已在模板中给出；LRU、最小栈、中位数、前缀和等设计题的结构体是空的，需要你自己补字段。
- 初始测试会因 `panic("TODO: ...")` 失败，这是预期行为。卡住 20–25 分钟后，才点开「做完再看的参考」阅读讲解和参考实现。
- 一次运行全部练习：在 VS Code 运行任务「练习: 全部练习测试」，或在 `practice` 目录执行 `go test -count=1 ./...`。未完成的题会失败；全部完成后应全部通过。
- 主工程的「Go: 全部测试」只验证参考实现和工具，不包含练习区；练习区用上一条命令单独验证。

## 按天索引

| 计划日 | 当日主题 | 练习入口 | 做完再看的参考 |
| --- | --- | --- | --- |
| Day 1 | 环境启动：哈希与双指针 | [1. 两数之和](day01/0001-two-sum/solution.go) | [题解](../problems/01-array-two-pointers/0001-two-sum/README.md) |
| Day 1 | 环境启动：哈希与双指针 | [283. 移动零](day01/0283-move-zeroes/solution.go) | [题解](../problems/01-array-two-pointers/0283-move-zeroes/README.md) |
| Day 1 | 环境启动：哈希与双指针 | [11. 盛最多水的容器](day01/0011-container-with-most-water/solution.go) | [题解](../problems/01-array-two-pointers/0011-container-with-most-water/README.md) |
| Day 2 | 排序与双指针进阶 | [15. 三数之和](day02/0015-3sum/solution.go) | [题解](../problems/01-array-two-pointers/0015-3sum/README.md) |
| Day 2 | 排序与双指针进阶 | [42. 接雨水](day02/0042-trapping-rain-water/solution.go) | [题解](../problems/01-array-two-pointers/0042-trapping-rain-water/README.md) |
| Day 3 | 哈希表三连 | [49. 字母异位词分组](day03/0049-group-anagrams/solution.go) | [题解](../problems/02-hash-table/0049-group-anagrams/README.md) |
| Day 3 | 哈希表三连 | [128. 最长连续序列](day03/0128-longest-consecutive-sequence/solution.go) | [题解](../problems/02-hash-table/0128-longest-consecutive-sequence/README.md) |
| Day 3 | 哈希表三连 | [560. 和为 K 的子数组](day03/0560-subarray-sum-equals-k/solution.go) | [题解](../problems/02-hash-table/0560-subarray-sum-equals-k/README.md) |
| Day 4 | 原地技巧与滑窗入门 | [41. 缺失的第一个正数](day04/0041-first-missing-positive/solution.go) | [题解](../problems/02-hash-table/0041-first-missing-positive/README.md) |
| Day 4 | 原地技巧与滑窗入门 | [3. 无重复字符的最长子串](day04/0003-longest-substring-without-repeating-characters/solution.go) | [题解](../problems/03-sliding-window/0003-longest-substring-without-repeating-characters/README.md) |
| Day 5 | 滑动窗口综合 | [209. 长度最小的子数组](day05/0209-minimum-size-subarray-sum/solution.go) | [题解](../problems/03-sliding-window/0209-minimum-size-subarray-sum/README.md) |
| Day 5 | 滑动窗口综合 | [438. 找到字符串中所有字母异位词](day05/0438-find-all-anagrams-in-a-string/solution.go) | [题解](../problems/03-sliding-window/0438-find-all-anagrams-in-a-string/README.md) |
| Day 5 | 滑动窗口综合 | [76. 最小覆盖子串](day05/0076-minimum-window-substring/solution.go) | [题解](../problems/03-sliding-window/0076-minimum-window-substring/README.md) |
| Day 6 | 单调队列与链表基础 | [239. 滑动窗口最大值](day06/0239-sliding-window-maximum/solution.go) | [题解](../problems/03-sliding-window/0239-sliding-window-maximum/README.md) |
| Day 6 | 单调队列与链表基础 | [21. 合并两个有序链表](day06/0021-merge-two-sorted-lists/solution.go) | [题解](../problems/04-linked-list/0021-merge-two-sorted-lists/README.md) |
| Day 6 | 单调队列与链表基础 | [206. 反转链表](day06/0206-reverse-linked-list/solution.go) | [题解](../problems/04-linked-list/0206-reverse-linked-list/README.md) |
| Day 7 | 第 1 周复盘：链表判环 | [141. 环形链表](day07/0141-linked-list-cycle/solution.go) | [题解](../problems/04-linked-list/0141-linked-list-cycle/README.md) |
| Day 7 | 第 1 周复盘：链表判环 | [142. 环形链表 II](day07/0142-linked-list-cycle-ii/solution.go) | [题解](../problems/04-linked-list/0142-linked-list-cycle-ii/README.md) |
| Day 8 | 链表高阶与 LRU | [92. 反转链表 II](day08/0092-reverse-linked-list-ii/solution.go) | [题解](../problems/04-linked-list/0092-reverse-linked-list-ii/README.md) |
| Day 8 | 链表高阶与 LRU | [25. K 个一组翻转链表](day08/0025-reverse-nodes-in-k-group/solution.go) | [题解](../problems/04-linked-list/0025-reverse-nodes-in-k-group/README.md) |
| Day 8 | 链表高阶与 LRU | [146. LRU 缓存](day08/0146-lru-cache/solution.go) | [题解](../problems/04-linked-list/0146-lru-cache/README.md) |
| Day 9 | 栈的基础与设计 | [20. 有效的括号](day09/0020-valid-parentheses/solution.go) | [题解](../problems/05-stack-and-queue/0020-valid-parentheses/README.md) |
| Day 9 | 栈的基础与设计 | [155. 最小栈](day09/0155-min-stack/solution.go) | [题解](../problems/05-stack-and-queue/0155-min-stack/README.md) |
| Day 9 | 栈的基础与设计 | [394. 字符串解码](day09/0394-decode-string/solution.go) | [题解](../problems/05-stack-and-queue/0394-decode-string/README.md) |
| Day 10 | 单调栈 | [739. 每日温度](day10/0739-daily-temperatures/solution.go) | [题解](../problems/05-stack-and-queue/0739-daily-temperatures/README.md) |
| Day 10 | 单调栈 | [84. 柱状图中最大的矩形](day10/0084-largest-rectangle-in-histogram/solution.go) | [题解](../problems/05-stack-and-queue/0084-largest-rectangle-in-histogram/README.md) |
| Day 11 | 二分查找基础 | [704. 二分查找](day11/0704-binary-search/solution.go) | [题解](../problems/06-binary-search/0704-binary-search/README.md) |
| Day 11 | 二分查找基础 | [35. 搜索插入位置](day11/0035-search-insert-position/solution.go) | [题解](../problems/06-binary-search/0035-search-insert-position/README.md) |
| Day 11 | 二分查找基础 | [33. 搜索旋转排序数组](day11/0033-search-in-rotated-sorted-array/solution.go) | [题解](../problems/06-binary-search/0033-search-in-rotated-sorted-array/README.md) |
| Day 12 | 二分进阶 | [34. 在排序数组中查找元素的第一个和最后一个位置](day12/0034-find-first-and-last-position-of-element-in-sorted-array/solution.go) | [题解](../problems/06-binary-search/0034-find-first-and-last-position-of-element-in-sorted-array/README.md) |
| Day 12 | 二分进阶 | [153. 寻找旋转排序数组中的最小值](day12/0153-find-minimum-in-rotated-sorted-array/solution.go) | [题解](../problems/06-binary-search/0153-find-minimum-in-rotated-sorted-array/README.md) |
| Day 12 | 二分进阶 | [4. 寻找两个正序数组的中位数](day12/0004-median-of-two-sorted-arrays/solution.go) | [题解](../problems/06-binary-search/0004-median-of-two-sorted-arrays/README.md) |
| Day 13 | 二叉树遍历与 BST | [94. 二叉树的中序遍历](day13/0094-binary-tree-inorder-traversal/solution.go) | [题解](../problems/07-binary-tree/0094-binary-tree-inorder-traversal/README.md) |
| Day 13 | 二叉树遍历与 BST | [102. 二叉树的层序遍历](day13/0102-binary-tree-level-order-traversal/solution.go) | [题解](../problems/07-binary-tree/0102-binary-tree-level-order-traversal/README.md) |
| Day 13 | 二叉树遍历与 BST | [98. 验证二叉搜索树](day13/0098-validate-binary-search-tree/solution.go) | [题解](../problems/07-binary-tree/0098-validate-binary-search-tree/README.md) |
| Day 14 | 第 2 周复盘：树结构的递归 | [105. 从前序与中序遍历序列构造二叉树](day14/0105-construct-binary-tree-from-preorder-and-inorder-traversal/solution.go) | [题解](../problems/07-binary-tree/0105-construct-binary-tree-from-preorder-and-inorder-traversal/README.md) |
| Day 14 | 第 2 周复盘：树结构的递归 | [236. 二叉树的最近公共祖先](day14/0236-lowest-common-ancestor-of-a-binary-tree/solution.go) | [题解](../problems/07-binary-tree/0236-lowest-common-ancestor-of-a-binary-tree/README.md) |
| Day 15 | 树形 DP 与图入门 | [124. 二叉树中的最大路径和](day15/0124-binary-tree-maximum-path-sum/solution.go) | [题解](../problems/07-binary-tree/0124-binary-tree-maximum-path-sum/README.md) |
| Day 15 | 树形 DP 与图入门 | [200. 岛屿数量](day15/0200-number-of-islands/solution.go) | [题解](../problems/08-graph-search/0200-number-of-islands/README.md) |
| Day 15 | 树形 DP 与图入门 | [547. 省份数量](day15/0547-number-of-provinces/solution.go) | [题解](../problems/08-graph-search/0547-number-of-provinces/README.md) |
| Day 16 | 图搜索三连 | [994. 腐烂的橘子](day16/0994-rotting-oranges/solution.go) | [题解](../problems/08-graph-search/0994-rotting-oranges/README.md) |
| Day 16 | 图搜索三连 | [207. 课程表](day16/0207-course-schedule/solution.go) | [题解](../problems/08-graph-search/0207-course-schedule/README.md) |
| Day 16 | 图搜索三连 | [127. 单词接龙](day16/0127-word-ladder/solution.go) | [题解](../problems/08-graph-search/0127-word-ladder/README.md) |
| Day 17 | 回溯入门 | [78. 子集](day17/0078-subsets/solution.go) | [题解](../problems/09-backtracking/0078-subsets/README.md) |
| Day 17 | 回溯入门 | [46. 全排列](day17/0046-permutations/solution.go) | [题解](../problems/09-backtracking/0046-permutations/README.md) |
| Day 17 | 回溯入门 | [39. 组合总和](day17/0039-combination-sum/solution.go) | [题解](../problems/09-backtracking/0039-combination-sum/README.md) |
| Day 18 | 回溯进阶 | [22. 括号生成](day18/0022-generate-parentheses/solution.go) | [题解](../problems/09-backtracking/0022-generate-parentheses/README.md) |
| Day 18 | 回溯进阶 | [79. 单词搜索](day18/0079-word-search/solution.go) | [题解](../problems/09-backtracking/0079-word-search/README.md) |
| Day 19 | N 皇后与 DP 入门 | [51. N 皇后](day19/0051-n-queens/solution.go) | [题解](../problems/09-backtracking/0051-n-queens/README.md) |
| Day 19 | N 皇后与 DP 入门 | [70. 爬楼梯](day19/0070-climbing-stairs/solution.go) | [题解](../problems/10-dynamic-programming/0070-climbing-stairs/README.md) |
| Day 19 | N 皇后与 DP 入门 | [121. 买卖股票的最佳时机](day19/0121-best-time-to-buy-and-sell-stock/solution.go) | [题解](../problems/10-dynamic-programming/0121-best-time-to-buy-and-sell-stock/README.md) |
| Day 20 | 动态规划核心 | [198. 打家劫舍](day20/0198-house-robber/solution.go) | [题解](../problems/10-dynamic-programming/0198-house-robber/README.md) |
| Day 20 | 动态规划核心 | [300. 最长递增子序列](day20/0300-longest-increasing-subsequence/solution.go) | [题解](../problems/10-dynamic-programming/0300-longest-increasing-subsequence/README.md) |
| Day 20 | 动态规划核心 | [322. 零钱兑换](day20/0322-coin-change/solution.go) | [题解](../problems/10-dynamic-programming/0322-coin-change/README.md) |
| Day 21 | 第 3 周复盘：双序列 DP | [1143. 最长公共子序列](day21/1143-longest-common-subsequence/solution.go) | [题解](../problems/10-dynamic-programming/1143-longest-common-subsequence/README.md) |
| Day 21 | 第 3 周复盘：双序列 DP | [72. 编辑距离](day21/0072-edit-distance/solution.go) | [题解](../problems/10-dynamic-programming/0072-edit-distance/README.md) |
| Day 22 | 贪心：覆盖与区间 | [55. 跳跃游戏](day22/0055-jump-game/solution.go) | [题解](../problems/11-greedy/0055-jump-game/README.md) |
| Day 22 | 贪心：覆盖与区间 | [45. 跳跃游戏 II](day22/0045-jump-game-ii/solution.go) | [题解](../problems/11-greedy/0045-jump-game-ii/README.md) |
| Day 22 | 贪心：覆盖与区间 | [435. 无重叠区间](day22/0435-non-overlapping-intervals/solution.go) | [题解](../problems/11-greedy/0435-non-overlapping-intervals/README.md) |
| Day 23 | 贪心：相邻与切分 | [763. 划分字母区间](day23/0763-partition-labels/solution.go) | [题解](../problems/11-greedy/0763-partition-labels/README.md) |
| Day 23 | 贪心：相邻与切分 | [135. 分发糖果](day23/0135-candy/solution.go) | [题解](../problems/11-greedy/0135-candy/README.md) |
| Day 24 | 堆与 Top K | [215. 数组中的第 K 个最大元素](day24/0215-kth-largest-element-in-an-array/solution.go) | [题解](../problems/12-heap-top-k/0215-kth-largest-element-in-an-array/README.md) |
| Day 24 | 堆与 Top K | [347. 前 K 个高频元素](day24/0347-top-k-frequent-elements/solution.go) | [题解](../problems/12-heap-top-k/0347-top-k-frequent-elements/README.md) |
| Day 24 | 堆与 Top K | [23. 合并 K 个升序链表](day24/0023-merge-k-sorted-lists/solution.go) | [题解](../problems/12-heap-top-k/0023-merge-k-sorted-lists/README.md) |
| Day 25 | 对顶堆与位运算入门 | [295. 数据流的中位数](day25/0295-find-median-from-data-stream/solution.go) | [题解](../problems/12-heap-top-k/0295-find-median-from-data-stream/README.md) |
| Day 25 | 对顶堆与位运算入门 | [136. 只出现一次的数字](day25/0136-single-number/solution.go) | [题解](../problems/13-prefix-sum-bit/0136-single-number/README.md) |
| Day 25 | 对顶堆与位运算入门 | [303. 区域和检索 - 数组不可变](day25/0303-range-sum-query-immutable/solution.go) | [题解](../problems/13-prefix-sum-bit/0303-range-sum-query-immutable/README.md) |
| Day 26 | 前缀和与位运算收尾 | [338. 比特位计数](day26/0338-counting-bits/solution.go) | [题解](../problems/13-prefix-sum-bit/0338-counting-bits/README.md) |
| Day 26 | 前缀和与位运算收尾 | [238. 除自身以外数组的乘积](day26/0238-product-of-array-except-self/solution.go) | [题解](../problems/13-prefix-sum-bit/0238-product-of-array-except-self/README.md) |
| Day 26 | 前缀和与位运算收尾 | [304. 二维区域和检索 - 矩阵不可变](day26/0304-range-sum-query-2d-immutable/solution.go) | [题解](../problems/13-prefix-sum-bit/0304-range-sum-query-2d-immutable/README.md) |

> Day 27–30 没有新题，用于错题重做与模拟面试，具体安排见 [PLAN.md](../PLAN.md)。每道题只出现一次，题目顺序与 30 天计划一致。
