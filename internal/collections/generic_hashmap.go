package collections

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
