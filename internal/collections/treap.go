package collections

import (
	"math/rand/v2"
	"time"
)

type OrderedFunc[T any] interface {
	Compare(other T) int
}
type TreapNode[T OrderedFunc[T]] struct {
	left, right *TreapNode[T]

	size  int //todo
	value T
	prior uint64
}

// must satisfy i : a, j : b -> i < j
func TreapMerge[T OrderedFunc[T]](first, second *TreapNode[T]) *TreapNode[T] {
	if first == nil {
		return second
	}
	if second == nil {
		return first
	}
	if first.prior >= second.prior {
		first.right = TreapMerge(first.right, second)
		return first
	} else {
		second.left = TreapMerge(first, second.left)
		return second
	}
}

func (self *TreapNode[T]) Begin() *TreapNode[T] {
	if self.left == nil {
		return self
	}
	return self.left.Begin()
}

func (self *TreapNode[T]) Find(val *T) *TreapNode[T] {
	if self == nil {
		return nil
	}
	compared := self.value.Compare(*val)
	if compared == 0 {
		return self
	}
	if compared > 0 {
		return self.left.Find(val)
	} else {
		return self.right.Find(val)
	}
}

// all i : RIGTH satisfy i >= value
func TreapSplit[T OrderedFunc[T]](tree *TreapNode[T], value T, strict bool) (*TreapNode[T], *TreapNode[T]) {
	if tree == nil {
		return nil, nil
	}
	comparison := tree.value.Compare(value)
	if comparison > 0 || (comparison == 0 && !strict) {
		shard1, shard2 := TreapSplit(tree.left, value, strict)
		tree.left = shard2
		return shard1, tree
	} else {
		shard1, shard2 := TreapSplit(tree.right, value, strict)
		tree.right = shard1
		return tree, shard2
	}
}

type Treap[T OrderedFunc[T]] struct {
	rng rand.Rand

	root *TreapNode[T]
}

func NewTreap[T OrderedFunc[T]]() Treap[T] {
	var result Treap[T]
	pcg := rand.NewPCG(uint64(time.Now().UnixNano()), uint64(time.Now().UnixNano()))
	result.rng = *rand.New(pcg)
	return result
}

func (self *Treap[T]) Insert(val T) {
	var toAdd TreapNode[T]
	toAdd.value = val
	toAdd.prior = self.rng.Uint64()
	toAdd.size = 1
	lft, rgt := TreapSplit(self.root, val, false)
	self.root = TreapMerge(lft, TreapMerge(&toAdd, rgt))
}

// removes all
func (self *Treap[T]) Remove(val T) {
	var lft, mid, rgt *TreapNode[T]
	lft, mid = TreapSplit(self.root, val, false)
	mid, rgt = TreapSplit(mid, val, true)

	if mid == nil {
		panic("No value found in map")
	}
	self.root = TreapMerge(lft, rgt)
}

func (self *Treap[T]) Empty() bool {
	return self.root == nil
}
func (self *Treap[T]) Begin() *T {
	return &self.root.Begin().value
}

func (self *Treap[T]) Find(val T) *T {
	if self.root == nil {
		return nil
	}
	result := self.root.Find(&val)
	if result == nil {
		return nil
	}
	return &result.value
}

func (self *Treap[T]) ToSlice() []T {
	result := make([]T, 0)
	for self.root != nil {
		nxt := self.root.Begin()
		result = append(result, nxt.value)
		self.Remove(nxt.value)
	}
	return result
}
