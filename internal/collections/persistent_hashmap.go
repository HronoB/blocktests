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

type HashMap[Key Hashable[Key], Value any] struct {
	buckets map[uint64][]Pair[Key, Value]
}

func NewHashMap[Key Hashable[Key], Value any]() HashMap[Key, Value] {
	var result HashMap[Key, Value]
	result.buckets = make(map[uint64][]Pair[Key, Value])
	return result
}

func (self *HashMap[Key, Value]) Get(key Key) (Value, bool) {
	hsh := key.Hash()
	arr, found := self.buckets[hsh]
	var val Value
	if !found {
		return val, false
	}
	for _, itE := range arr {
		if key.Equal(itE.first) == 1 {
			return itE.second, true
		}
	}
	return val, false
}

func (self *HashMap[Key, Value]) Set(key Key, val Value) {
	hsh := key.Hash()
	arr, found := self.buckets[hsh]
	if !found {
		self.buckets[hsh] = make([]Pair[Key, Value], 0)
	}
	for ix, itE := range self.buckets[hsh] {
		if key.Equal(itE.first) == 1 {
			self.buckets[hsh][ix].second = val
			return
		}
	}
	self.buckets[hsh] = append(arr, MakePair(key, val))
}

type PersistentMap[Key Hashable[Key], Value any] struct {
	previous *PersistentMap[Key, Value]
	current  HashMap[Key, Value]
}

func (self *PersistentMap[Key, Value]) Get(k Key) (Value, bool) {
	val, ok := self.current.Get(k)
	if ok {
		return val, true
	}
	if self.previous == nil {
		return val, false
	}
	return self.previous.Get(k)
}

func (self *PersistentMap[Key, Value]) Set(k Key, v Value) {
	self.current.Set(k, v)
}

func NewPersistentMap[Key Hashable[Key], Value any]() PersistentMap[Key, Value] {
	var result PersistentMap[Key, Value]
	result.current = NewHashMap[Key, Value]()
	result.previous = nil
	return result
}

func (self *PersistentMap[Key, Value]) Next() PersistentMap[Key, Value] {
	result := NewPersistentMap[Key, Value]()
	result.previous = self
	return result
}
