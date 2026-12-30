# 146. LRU 缓存

| 项目 | 内容 |
| --- | --- |
| 难度 | 中等 |
| 所属模块 | [04 · 链表](../README.md) |
| 标签 | 设计、哈希表、链表、双向链表 |
| 建议用时 | 30 分钟 |
| 力扣原题 | [146. LRU 缓存](https://leetcode.cn/problems/lru-cache/) |

## 题目描述（意译）

设计一个满足 LRU（Least Recently Used，最近最少使用）约束的缓存，支持以下操作：

- `LRUCache(capacity)`：用正整数容量 `capacity` 初始化缓存；
- `get(key)`：如果 `key` 在缓存中，返回它的值，并将它标记为“最近使用”；否则返回 `-1`；
- `put(key, value)`：如果 `key` 已存在，更新它的值并把该键标记为“最近使用”；如果不存在，插入这个键值；插入后若键的数量超过容量，淘汰最久未使用的那个键。
- `get` 与 `put` 都必须以平均 `O(1)` 的时间完成。

力扣 Go 模板使用 `Constructor(capacity int) LRUCache`、`(*LRUCache).Get(key int) int`、`(*LRUCache).Put(key, value int)`，本文第一个实现沿用这套名字，第二个实现改名 `LRUCacheList`，避免同包重名。

**示例**（容量为 2）

```text
put(1, 1);   // 缓存 {1}
put(2, 2);   // 缓存 {1, 2}
get(1);      // 返回 1，键 1 变成最近使用
put(3, 3);   // 淘汰最久未使用的 2，缓存 {3, 1}
get(2);      // 返回 -1
put(4, 4);   // 淘汰最久未使用的 1，缓存 {4, 3}
get(1);      // 返回 -1
get(3);      // 返回 3
get(4);      // 返回 4
```

**关键约束**

- `1 <= capacity <= 3000`。
- `0 <= key <= 10^4`，`0 <= value <= 10^4`。
- `get` 和 `put` 的总调用次数不超过 `2 * 10^5`，因此每次操作必须接近常数时间。

## 算法知识

- **哈希表**：由 `key` 在平均 `O(1)` 时间内定位节点，是“查得到”的关键。
- **双向链表**：按最近使用顺序排列节点。要 `O(1)` 删除任意节点，必须知道它的前驱，所以每个节点需要同时保存 `prev` 与 `next`；单链表删除给定节点需要先找前驱，是 `O(n)`。
- **头部插入 / 尾部淘汰**：约定头部是最近使用，尾部是最久未使用。命中时把节点移到头部，超容量时删尾部前一个节点。
- **哨兵节点**：在头、尾各放一个不存数据的节点，插入、删除时就不必单独判断 `nil`。
- **标准库 `container/list`**：Go 自带的双向链表实现，提供 `PushFront`、`MoveToFront`、`Back`、`Remove` 等 `O(1)` 操作。

## 解题思路

只用一个 `map` 不够：`get` 很快，但要找出“最久未使用”的键需要遍历全部键，`O(n)`。用堆或时间戳可以做到 `O(log n)`，仍达不到题目要求的 `O(1)`。

正确做法是让两种结构各司其职：

- **哈希表 `map[key]*node`**：负责“给定 key 找到节点”；
- **双向链表**：负责维护顺序。靠近头部的是最近使用，靠近尾部的是最久未使用。

三个核心动作都是 `O(1)`：

1. **命中并刷新**：拿到节点后，把它从当前位置摘下，插到头部；
2. **写入新键**：新建节点插到头部，同时写入 map；
3. **淘汰**：节点数超过容量时，把尾部前一个节点摘下，同时从 map 中删掉它的 key。

`get` 命中也要刷新顺序，这是 LRU 与普通缓存的区别；`put` 更新已有 key 同样要刷新，但不能触发淘汰，否则容量为 1 或缓存已满时会把刚更新的键误删。

### 解法一的设计细节

手写双向链表时使用 `lruNode{key, value, prev, next}`。链表节点要保存 `key`，因为淘汰时只有节点指针，必须靠它从 map 中删除对应项。`head`、`tail` 两个哨兵让 `addToFront` 和 `remove` 不需要判空：`head.next`、`tail.prev` 永远有效。

约定不变式：

- map 中的每个 key 恰好对应链表中一个节点，反之亦然；
- 链表从 `head` 到 `tail` 按“最近使用 → 最久未使用”排列；
- 节点数量不超过 `capacity`。

`Get` 命中时把节点移到头部，保持顺序不变式；未命中不改任何结构。`Put` 已有 key 时更新值并移到头部；新 key 时插入头部，若超容量则删除 `tail.prev` 并从 map 删除其 key。所有操作都维护了上述不变式，且被淘汰的节点正是最久未使用的那一个，因此语义正确。

### 解法二的设计细节

`container/list` 的 `list.Element` 没有 `Key` 字段，淘汰时需要知道自己删除的是哪个 key，所以在元素里保存 `lruEntry{key, value}`，通过 `el.Value.(*lruEntry)` 取回。map 的值是 `*list.Element`；`MoveToFront` 直接复用链表中的元素，不会重新分配节点。

## 解法一：手写双向链表 + map

```go
package lc0146

// lruNode 是手工双向链表的节点。
type lruNode struct {
	key, value int
	prev, next *lruNode
}

// LRUCache 用哈希表定位节点，用带哨兵的双向链表维护最近使用顺序。
// 链表头部（head 一侧）是最近使用的节点，尾部（tail 一侧）是最久未使用的节点。
type LRUCache struct {
	capacity   int
	items      map[int]*lruNode
	head, tail *lruNode
}

// Constructor 创建一个容量为 capacity 的 LRU 缓存。
func Constructor(capacity int) LRUCache {
	head, tail := &lruNode{}, &lruNode{}
	head.next = tail
	tail.prev = head
	return LRUCache{
		capacity: capacity,
		items:    make(map[int]*lruNode),
		head:     head,
		tail:     tail,
	}
}

// Get 返回 key 对应的值；不存在时返回 -1。命中会把该节点移到链表头部。
func (c *LRUCache) Get(key int) int {
	node, ok := c.items[key]
	if !ok {
		return -1
	}
	c.moveToFront(node)
	return node.value
}

// Put 写入或更新 key；若超出容量，淘汰链表尾部的节点。
func (c *LRUCache) Put(key int, value int) {
	if c.capacity <= 0 {
		return
	}
	if node, ok := c.items[key]; ok {
		node.value = value
		c.moveToFront(node)
		return
	}
	node := &lruNode{key: key, value: value}
	c.items[key] = node
	c.addToFront(node)
	if len(c.items) > c.capacity {
		victim := c.tail.prev
		c.remove(victim)
		delete(c.items, victim.key)
	}
}

// addToFront 把节点插入到哨兵 head 之后。
func (c *LRUCache) addToFront(node *lruNode) {
	node.prev = c.head
	node.next = c.head.next
	c.head.next.prev = node
	c.head.next = node
}

// remove 把节点从链表中摘除，并清空它自己的指针。
func (c *LRUCache) remove(node *lruNode) {
	node.prev.next = node.next
	node.next.prev = node.prev
	node.prev, node.next = nil, nil
}

// moveToFront 把已在链表中的节点移动到最近使用的位置。
func (c *LRUCache) moveToFront(node *lruNode) {
	c.remove(node)
	c.addToFront(node)
}
```

- 时间复杂度：`Get`、`Put` 均为平均 `O(1)`（map 均摊 `O(1)`，链表摘除、插入、判长都是 `O(1)`）。
- 空间复杂度：`O(capacity)`，每个存在的键对应一个链表节点，map 也最多保存 `capacity` 项。
- 正确性：由链表顺序不变式与 map 一一对应不变式保证；`Get` 只刷新顺序，`Put` 正确区分更新与插入，淘汰的始终是 `tail.prev`（最久未使用）。

## 解法二：`container/list` + map

用标准库双向链表代替手写节点。元素里保存 key 与 value，map 保存 key 到元素的映射。

```go
package lc0146

import "container/list"

// lruEntry 是 container/list 中保存的键值对。
type lruEntry struct {
	key, value int
}

// LRUCacheList 使用标准库 container/list 维护顺序，用 map 定位元素。
// 它与 LRUCache 接口相同，只是双向链表交给标准库实现。
type LRUCacheList struct {
	capacity int
	entries  map[int]*list.Element
	order    *list.List
}

// ConstructorList 创建一个容量为 capacity 的 LRU 缓存。
func ConstructorList(capacity int) LRUCacheList {
	return LRUCacheList{
		capacity: capacity,
		entries:  make(map[int]*list.Element),
		order:    list.New(),
	}
}

// Get 返回 key 对应的值；不存在时返回 -1。命中会把元素移到链表头部。
func (c *LRUCacheList) Get(key int) int {
	el, ok := c.entries[key]
	if !ok {
		return -1
	}
	c.order.MoveToFront(el)
	return el.Value.(*lruEntry).value
}

// Put 写入或更新 key；若超出容量，淘汰链表尾部的元素。
func (c *LRUCacheList) Put(key int, value int) {
	if c.capacity <= 0 {
		return
	}
	if el, ok := c.entries[key]; ok {
		el.Value.(*lruEntry).value = value
		c.order.MoveToFront(el)
		return
	}
	el := c.order.PushFront(&lruEntry{key: key, value: value})
	c.entries[key] = el
	if c.order.Len() > c.capacity {
		oldest := c.order.Back()
		c.order.Remove(oldest)
		delete(c.entries, oldest.Value.(*lruEntry).key)
	}
}
```

- 时间复杂度：`Get`、`Put` 均为平均 `O(1)`；`PushFront`、`MoveToFront`、`Back`、`Remove`、`Len` 都是 `O(1)`。
- 空间复杂度：`O(capacity)`。每个元素额外有一个 `list.Element` 外壳与接口装箱开销，常数比手写版大。
- 正确性：与解法一相同的不变式；`list.List` 保证顺序操作的正确性，元素中保存 key 确保淘汰时能同步清理 map。

## 解法对比

| 维度 | 解法一：手写双向链表 + map | 解法二：`container/list` + map |
| --- | --- | --- |
| `Get` / `Put` 时间 | 平均 `O(1)` | 平均 `O(1)` |
| 额外空间 | `O(capacity)` | `O(capacity)`，有接口装箱与 `Element` 开销 |
| 实现难度 | 中：要写对四条指针的更新 | 低：标准库封装了链表 |
| 适用场景 | 面试手写、需要控制常数与内存布局 | 业务原型、追求更少的指针出错风险 |

## 易错点与边界

1. **`Get` 命中忘记刷新顺序**：只返回 `node.value` 而不移动节点，淘汰的就会错。示例中 `get(1)` 之后再插入键 3，必须淘汰 2 而不是 1。
2. **`Put` 更新已有 key 时错误地触发淘汰**：应先更新值并移到头部，然后直接返回；不要走“新建节点 + 判超容量”的路径。
3. **淘汰时只从链表删、不从 map 删**（或反之中漏删）：map 与链表必须同步，否则后续 `Get` 会拿到已被淘汰的节点。
4. **节点里不保存 key**：淘汰时只有节点指针，无法知道该从 map 里删除哪个键；必须在链表中存 key。
5. **容量为 1**：先插入新节点，再淘汰 `tail.prev`（旧节点）。如果淘汰的是 `head.next`，会把刚插入的节点删掉；测试必须覆盖这一情况。
6. **`-1` 与合法值混淆**：键值可以取 `0`，所以返回值不能用 `0` 表示未命中；题目规定未命中返回 `-1`。
7. **空缓存 `Get`**：`items` 为空时直接返回 `-1`，不要解引用 `nil` 节点。
8. **`container/list` 中丢掉 key**：`list.Element.Value` 只放 value 时无法从 map 删除被淘汰的键；必须把 key 一起打包进 `lruEntry`。

## 同型变体

- [142. 环形链表 II](../0142-linked-list-cycle-ii/README.md)：同样是“哈希 + 链表”的组合。142 用哈希集合避免重复访问节点，LRU 用哈希表定位节点并用双向链表维护顺序；两者都依赖节点指针的唯一身份。
- [25. K 个一组翻转链表](../0025-reverse-nodes-in-k-group/README.md)：同样在链表上做原地重排并处理边界。25 题维护组的前驱与后继来拼接，LRU 的 `remove` / `addToFront` 也是在已知前驱、后继时改写指针；都要先保存要用的指针再覆盖。

## 自测清单

- [ ] 能画图说明 map 与双向链表如何配合，并明确头、尾哪一侧是最近使用。
- [ ] 能不看书写出 `Get`、`Put` 的三种分支（未命中、更新已有、插入新键）。
- [ ] 能解释 `Put` 为什么要在插入后淘汰 `tail.prev`，以及容量为 1 时为何仍正确。
- [ ] 能写出 `container/list` 版本，并说明为什么元素里必须保存 key。
- [ ] 能在 5 分钟内手写一遍手写链表版本且不发生空指针或断链。

## 参考资料

- [力扣原题：146. LRU 缓存](https://leetcode.cn/problems/lru-cache/)
- 同模块题单：[04 · 链表](../README.md)
