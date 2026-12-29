package collections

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

func (self *PersistentMap[Key, Value]) Compress(
	ignore *PersistentMap[Key, Value]) PersistentMap[Key, Value] {

	layerPtr := self
	for layerPtr.previous != ignore {
		for _, arr := range layerPtr.current.buckets {
			for _, pr := range arr {
				layerPtr.previous.Set(pr.first, pr.second)
			}
		}
		layerPtr = layerPtr.previous
	}
	return *layerPtr
}
