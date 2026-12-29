package collections

type Hashable[T any] interface {
	Hash() uint64
	Equal(other T) int
}

type Pair[F any, S any] struct {
	first  F
	second S
}

func MakePair[F any, S any](first F, second S) Pair[F, S] {
	var result Pair[F, S]
	result.first = first
	result.second = second
	return result
}
