// Package lc0146 实现「LRU 缓存」的两种等价写法。
package lc0146

import "container/list"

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
