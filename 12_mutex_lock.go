package main

import (
	"crypto/sha1"
	"log"
	"sync"
)

// struct of the Shard
type Shard struct {
	mutex sync.RWMutex
	data map[string]any
} 

// struct for the shard slice
type ShardMap []*Shard


// method to create the N number of shards and return the slice with the N numbers of shards created.
func newShardMap(n int) ShardMap {
	shards := make([]*Shard, n)

	for i := 0; i < n; i++ {
		shards[i] = &Shard{data: make(map[string]any)}
	}

	return shards
}

func (m ShardMap) getShardIndex(key string) int { 
	checksum := sha1.Sum([]byte(key))
	hash := int(checksum[0])

	return hash % len(m)
}

func (m ShardMap) getShard(key string) *Shard {
	i := m.getShardIndex(key)
	return m[i]
}

func (m ShardMap) get(key string) (any, bool) {
	shard := m.getShard(key)

	shard.mutex.RLock()
	defer shard.mutex.RUnlock()

	val := shard.data[key]
	return val, val != nil
}

func (m ShardMap) set(key string, val any) { 
	shard := m.getShard(key)

	shard.mutex.Lock()
	defer shard.mutex.Unlock()

	shard.data[key] = val
}

func (m ShardMap) delete(key string) {
	shard := m.getShard(key)

	shard.mutex.Lock()
	defer shard.mutex.Unlock()

	delete(shard.data, key)
}

func (m ShardMap) contains(key string) bool {
	shard := m.getShard(key)
	if shard == nil {
		return false
	}

	shard.mutex.RLock()
	defer shard.mutex.RUnlock()

	val := shard.data[key]
	return val != nil
}


func (m ShardMap) keys() []string{ 
	keys := make([]string, 0)
	mutex := sync.Mutex{}
	wg := sync.WaitGroup{}

	wg.Add(len(m))

	for _, shard :=range m { 
		go func(s *Shard) {
			s.mutex.RLock()

			for k := range s.data {
				mutex.Lock()
				keys = append(keys, k)
				mutex.Unlock()
			}

			s.mutex.RUnlock()
			wg.Done()
		}(shard)
	}

	return keys
}

func runCacheExample() {
	sm := newShardMap(3)

	sm.set("a", 1)
	sm.set("b", 2)
	sm.set("c", 3)

	keys := sm.keys()
	for k := range keys {
		log.Printf("Key: %v", k)
	}

	a, _ := sm.get("a")
	log.Printf("a: %v", a)

	b, _ := sm.get("b")
	log.Printf("b: %v", b)

	z, _ := sm.get("z")
	log.Printf("z: %v", z)

	sm.delete("a")
	sm.delete("z")

	a, exists := sm.get("a")
	log.Printf("a: %v, exists: %v", a, exists)

	keys = sm.keys()
	for k := range keys {
		log.Printf("Key: %v", k)
	}

}
