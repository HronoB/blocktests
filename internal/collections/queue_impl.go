package collections

import (
	"slices"
)

type Queue[T any] struct {
	first  []T
	second []T
}

func (que *Queue[T]) Length() int {
	return len(que.first) + len(que.second)
}

func (que *Queue[T]) PushBack(val T) {
	que.second = append(que.second, val)
}
func (que *Queue[T]) PushFront(val T) {
	que.first = append(que.first, val)
}

func (que *Queue[T]) Pour_() {
	if len(que.second) != 0 {
		return
	}
	if len(que.first) == 0 {
		panic("Addressing empty queue")
	}
	que.first, que.second = que.second, que.first
	slices.Reverse(que.second)
}

func (que *Queue[T]) PopBack() T {
	que.Pour_()
	n := len(que.second) - 1
	result := que.second[n]
	que.second = que.second[:n]
	return result
}

func (que *Queue[T]) Back() *T {
	que.Pour_()
	return &que.second[len(que.second)-1]
}

func NewQueue[T any]() Queue[T] {
	var result Queue[T]
	result.first = make([]T, 0)
	result.second = make([]T, 0)
	return result
}

func NewUnorderedQueue[T any](hash func(T) int64) UnorderedQueue[T] {
	var result UnorderedQueue[T]
	result.que = NewQueue[T]()
	result.set = make(map[int64]*struct{})
	result.hash = hash
	return result
}

type UnorderedQueue[T any] struct {
	hash func(T) int64
	que  Queue[T]
	set  map[int64]*struct{}
}

func (self *UnorderedQueue[T]) Pour_() {
	for self.que.Length() > 0 {
		hsh := self.hash(*self.que.Back())
		if _, ex := self.set[hsh]; ex {
			return
		}
		self.que.PopBack()
		delete(self.set, hsh)
	}
}

func (self *UnorderedQueue[T]) PushBack(val T) {
	self.que.PushBack(val)
	self.set[self.hash(val)] = nil
}

func (self *UnorderedQueue[T]) PushFront(val T) {
	self.que.PushFront(val)
	self.set[self.hash(val)] = nil
}

func (self *UnorderedQueue[T]) PopBack() T {
	self.Pour_()
	result := self.que.PopBack()
	delete(self.set, self.hash(result))
	return result
}

func (self *UnorderedQueue[T]) Empty() bool {
	self.Pour_()
	return self.que.Length() == 0
}
