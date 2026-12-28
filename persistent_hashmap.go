package main

type PersistentMap[Key comparable, Value any] struct {
	previous *PersistentMap[Key, Value]
	current  map[Key]Value
}

func (self *PersistentMap[Key, Value]) Get(k Key) (Value, bool) {
	val, ok := self.current[k]
	if ok {
		return val, true
	}
	if self.previous == nil {
		return val, false
	}
	return self.previous.Get(k)
}

func (self *PersistentMap[Key, Value]) Set(k Key, v Value) {
	self.current[k] = v
}

func NewPersistentMap[Key comparable, Value any]() PersistentMap[Key, Value] {
	var result PersistentMap[Key, Value]
	result.current = make(map[Key]Value)
	result.previous = nil
	return result
}

func (self *PersistentMap[Key, Value]) Next(k Key) PersistentMap[Key, Value] {
	result := NewPersistentMap[Key, Value]()
	result.previous = self
	return result
}
