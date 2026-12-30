# Go 面试与编码检查清单

面向算法面试中的 Go 实现与研发岗基础知识。它不是八股大全，而是一份可以反复勾选的自查表：写代码时、讲思路时、面试前都可以过一遍。

## 1. 算法面试的 7 步表达脚本

1. **确认题意**：输入范围、是否允许修改输入、是否保证有解、返回顺序是否重要。
2. **举例验证理解**：一个常规例、一个最小例、一个边界例。
3. **先说暴力**：时间/空间复杂度，正确性为什么显然。
4. **给出优化方向**：指出瓶颈和关键观察，再给目标复杂度与数据结构。
5. **写代码**：先定义变量语义和循环不变量，再实现；命名可读，函数短小。
6. **主动测试**：空/nil、单元素、重复、极端值、无解、全部命中；修改输入的题要检查是否污染调用方数据。
7. **总结**：复杂度、正确性理由、一个可改进点或同型变体。

卡住时的表达模板：

> 我现在知道要避免重复枚举，但还没确定用哈希还是排序。先试哈希：对每个元素查询补数，如果补数重复出现会怎样？我再验证一下重复元素的场景。

面试官通常更愿意给“有方向的推理”提示，而不是面对沉默。

## 2. Go 算法编码易错点

### 切片与数组

- `[n]int` 是数组（值类型、长度属于类型）；`[]int` 是切片（引用底层数组的 header：指针、长度、容量）。
- 切片赋值/传参只复制 header，不复制底层数组；函数内改元素会影响调用方。需要独立副本时用 `append([]int(nil), s...)` 或 `slices.Clone(s)`。
- `append` 触发扩容时会换底层数组；多个切片共享同一数组时，一个切片的追加可能不会反映到另一个上。
- `copy(dst, src)` 只复制 `min(len(dst), len(src))`；结果切片长度要预先分配或通过 append 构造。
- 二维切片每行独立分配：`make([][]int, m)` 后还要为每行 `make([]int, n)`。不要错误地以为 `make([][]int, m, n)` 会创建矩阵。
- 切片判空：`len(s) == 0` 同时适用于 nil 和空切片；不要用 `s == nil` 判断逻辑空。
- 遍历固定切片且只需要下标时，优先写 `for i := range nums`；需要元素值时可写 `for _, v := range nums` 或 `for i, v := range nums`。如果队列在循环中会 `append` 增长（BFS 按 `head < len(queue)` 推进）或下标需要跳过元素，不要机械改成 `range`，否则循环只覆盖进入循环时的快照长度。
- Go 1.22+ 允许对整数使用 `range`：`for range 500` 表示重复 500 次，需要序号时写 `for i := range n`。整数 range 的边界只求值一次，因此不要改写每轮本来会重新求值的带副作用上界，例如 `for j := 0; j < rng.Intn(6); j++`。

### map

- nil map 可读、可 range，但写入会 panic；需要写入时用 `make(map[K]V)`。
- 迭代顺序未定义；需要稳定顺序时先收集 key 再排序。
- 查询用 `v, ok := m[k]` 区分“零值”和“不存在”；计数时使用 `m[k]++` 或 `m[k] = m[k] + 1`。
- map 的 key 必须是可比较类型；切片、map、函数不能直接作为 key。字符串分组可用排序后的字符串、计数编码或 `[26]int`。
- `delete(m, k)` 删除不存在的 key 是安全的；不要依赖 map 是否缩容。
- 并发写 map 会触发运行时致命错误；并发场景使用 `sync.Mutex`/`sync.RWMutex`、分片锁或 `sync.Map`（读多写少/键集合稳定时）。

### 字符串与字符

- `len(s)` 是字节数；`len([]rune(s))` 才是 Unicode 码点数。`s[i]` 是第 i 个字节，不是第 i 个字符。
- ASCII 题意可用 `s[i]-'a'` 映射到 26 个桶；涉及中文或任意 Unicode 时先转 `[]rune`。
- 字符串不可变；频繁拼接用 `strings.Builder`（预估 `Grow`）或 `[]byte` 再转换。
- `[]byte(s)`、`string(b)` 会复制；只读遍历可以直接用索引。
- `strings.Split` 与 `strings.Fields` 对空串/连续分隔符的行为不同；写前确认。
- 子串是共享底层数组的字符串切片（与原字符串共享内存），长期持有很小的子串时要留意。

### 整数、排序与常用库

- 二分 `mid := lo + (hi-lo)/2`，避免 `lo+hi` 溢出；但本仓库多数题目数据范围不会溢出，仍需形成习惯。
- `math.MaxInt`、`math.MinInt` 比硬编码 `1<<31-1` 更清晰；注意 `MinInt` 取负会溢出。
- 除法向零截断，取模的符号与被除数相同；负数取模时先确认题意。
- `sort.Slice` 的比较函数必须构成严格弱序：不要在相等时返回 true；`sort.SliceStable` 在需要保留相等元素相对顺序时使用。
- `sort.Search(n, f)` 要求 f 在 `[0,n]` 上单调（false...false true...true）；理解它返回第一个 true 的位置。
- Go 1.21+ 有内置 `min`/`max`；在力扣/旧版本环境中若担心兼容性，可在包内定义小写 helper。
- 用 `container/heap` 时：`Len`/`Less`/`Swap` 用值接收者或指针接收者均可，但 `Push`/`Pop` 必须使用指针接收者；`heap.Push` 的参数是 `&h`；`Pop` 返回 `any`，需类型断言。
- 整数除法后取长度/中点时，明确奇偶两种情况的处理；空输入必须先返回。

### 递归、闭包与测试

- 回溯收集结果时必须拷贝路径：`append([]int(nil), path...)`；直接 `append(ans, path)` 会共享底层数组。
- 恢复现场的顺序要与修改顺序相反；多个并列选择时，确保每个分支都恢复。
- 递归层级可能很深（链表、树、网格）；Go 栈会动态增长，但极端情况下仍要考虑迭代/显式栈。
- 闭包捕获循环变量：Go 1.22 起 `for` 循环变量按迭代创建，但为了可读性和兼容旧环境，仍建议显式传参或局部拷贝。
- 表驱动测试要避免共享可变输入；每个 case 自建数据，或测试前深拷贝。
- 测试输出应包含输入、期望、实际；不要只写 `t.Fatal("wrong")`。
- 随机测试用固定 seed，并把 seed 写进失败信息；不要依赖时间。

## 3. 四个高频模板（自己默写）

### 3.1 BFS 队列（切片 + head 下标）

```go
queue := []int{start}
visited[start] = true
dist := 0
head := 0
for head < len(queue) {
    levelSize := len(queue) - head
    for i := 0; i < levelSize; i++ {
        cur := queue[head]
        head++
        if cur == target {
            return dist
        }
        for _, next := range neighbors(cur) {
            if !visited[next] {
                visited[next] = true
                queue = append(queue, next)
            }
        }
    }
    dist++
}
```

注意：这里把 `head++` 放在内层循环里，外层不再自增，避免一次取到两个元素；`levelSize` 在进入内层前固定，保证按层统计距离。选一种写法固定下来，避免边界混乱。

### 3.2 二分查找（闭区间）

```go
func lowerBound(nums []int, target int) int {
    lo, hi := 0, len(nums) // [lo, hi)
    for lo < hi {
        mid := lo + (hi-lo)/2
        if nums[mid] < target {
            lo = mid + 1
        } else {
            hi = mid
        }
    }
    return lo // 第一个 >= target 的位置，可能为 len(nums)
}
```

如果求得是“最后一个 <= target”，可转化为 `lowerBound(target+1)-1`（注意溢出），或把循环条件写成 `lo <= hi` 并手动记录答案。选择一种模板后，用空数组、单元素、全小于、全大于、全部相等验证。

### 3.3 并查集

```go
type DSU struct {
    parent []int
    rank   []int
}

func NewDSU(n int) *DSU {
    p := make([]int, n)
    for i := range p {
        p[i] = i
    }
    return &DSU{parent: p, rank: make([]int, n)}
}

func (d *DSU) Find(x int) int {
    if d.parent[x] != x {
        d.parent[x] = d.Find(d.parent[x])
    }
    return d.parent[x]
}

func (d *DSU) Union(a, b int) bool {
    ra, rb := d.Find(a), d.Find(b)
    if ra == rb {
        return false
    }
    if d.rank[ra] < d.rank[rb] {
        ra, rb = rb, ra
    }
    d.parent[rb] = ra
    if d.rank[ra] == d.rank[rb] {
        d.rank[ra]++
    }
    return true
}
```

连通分量数 = 初始 `n` 减去成功合并的次数。

### 3.4 `container/heap`（整数小根堆）

```go
type IntHeap []int

func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i] < h[j] } // 小根堆；大根堆改为 >
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *IntHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *IntHeap) Pop() any {
    old := *h
    n := len(old)
    x := old[n-1]
    *h = old[:n-1]
    return x
}
```

调用：`heap.Push(&h, v)`、`heap.Pop(&h).(int)`、`heap.Init(&h)`。自定义结构体时，Less 要比较决定优先级的字段。

## 4. Go 语言与并发面试自查

以下是研发岗常见追问方向，答案要能落到“原理 + 取舍 + 实际经验”，不要只背结论。

### 语言基础

- [ ] 数组和切片的区别？切片扩容策略大致如何？扩容后原切片会怎样？
- [ ] `append` 的常见陷阱（共享底层数组、覆盖其他切片元素）？
- [ ] map 的底层结构与扩容/迁移；为什么遍历顺序随机？map 能并发读吗？并发读写会怎样？
- [ ] 接口值何时为 nil？为什么“值为 nil 的指针装进接口”后接口不等于 nil？
- [ ] `defer` 的执行顺序、参数求值时机；return 与 defer 修改命名返回值的关系。
- [ ] `panic`/`recover` 的执行规则，为什么 recover 必须在 defer 中直接调用？
- [ ] 值接收者与指针接收者的方法集差异；何时必须用指针接收者？
- [ ] Go 的 GC 基本思路（并发标记清除、写屏障、STW 阶段）；如何减少堆分配？
- [ ] 逃逸分析的常见情形；`sync.Pool` 适合什么场景、有哪些坑？
- [ ] 结构体内存对齐与字段顺序；空结构体作为集合值的用途。

### 并发

- [ ] goroutine 与 OS 线程的区别；GMP 调度模型里 G、M、P 各是什么？
- [ ] channel 的阻塞/缓冲规则；关闭 channel 后读、写、再次关闭分别会怎样？谁负责关闭？
- [ ] `select` 的随机选择与 `default`；如何用 `context` 做取消与超时？
- [ ] `sync.Mutex`、`RWMutex`、`WaitGroup`、`Once` 的适用场景与误用；可重入吗？
- [ ] 数据竞争是什么？如何用 `go test -race` 发现？原子操作与锁的取舍？原子操作能替代锁保护多个字段吗？
- [ ] worker pool / pipeline / fan-in fan-out 的实现与退出条件；如何避免 goroutine 泄漏？
- [ ] “不要通过共享内存来通信，而要通过通信来共享内存”如何理解？channel 并非总是比锁快，如何选择？
- [ ] 如何限制并发度？有缓冲 channel 作为信号量、`errgroup.SetLimit` 的差异。

### 工程与项目

- [ ] 能讲清一个项目的业务目标、技术难点、你的个人贡献、结果指标和反思。
- [ ] 能解释一次线上问题的定位过程：现象、假设、验证、修复、回归、复盘。
- [ ] 能说明一次性能优化的测量方法与收益，而不是只说“优化了性能”。
- [ ] 能说明测试策略：单元测试、集成测试、表驱动测试、race、mock 的边界。
- [ ] 能说明你如何做代码评审、处理与产品/上游的分歧、推动跨团队合作。

## 5. 编码后的 30 秒检查

- [ ] 空输入、单元素、全相同、答案不存在都测试了吗？
- [ ] 下标边界有没有越界？循环有没有可能死循环？
- [ ] 修改输入是否影响调用方或后续测试？回溯现场恢复了吗？
- [ ] 整数会溢出吗？最大值/最小值相加/取负/除以 -1 处理了吗？
- [ ] 时间/空间复杂度和代码一致吗？我说的是平均还是最坏？
- [ ] 代码命名是否表达了意图？能否删掉重复分支？
- [ ] 是否用了 AI 代写？参考题解是否真正理解并能独立复现？

## 6. 面试前 48 小时

- 不再大量开新题。把 [PLAN.md](../PLAN.md) 的错题与高频题按“必须复习 / 已掌握”分类。
- 手写一遍：二分、BFS、单调栈、回溯、并查集、堆、LRU 链表结构；保持手感。
- 准备项目讲述与 3 个反问问题；确认面试设备、网络、摄像头和安静的场地。
- 面试中先确认题意，先讲思路再编码，主动测试；被提示时坦然接受并修正。
- 面试后立即记录被问到的题与自己的卡点，用于下一轮复盘。
