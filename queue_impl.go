package main

import "slices"

type Queue[T any] struct {
	first  []T
	second []T
}

func (que *Queue[T]) Length() int {
	return len(que.first) + len(que.second)
}

func (que *Queue[T]) Push(val T) {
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

func (que *Queue[T]) Pop(val T) T {
	que.Pour_()
	n := len(que.second) - 1
	result := que.second[n]
	que.second = que.second[:n]
	return result
}
