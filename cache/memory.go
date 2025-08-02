package cache

import (
	"sync"
)

var (
	memoryCache = make(map[string][]byte)
	cacheMutex  = sync.RWMutex{}
)

func Get(key string) ([]byte, bool) {
	cacheMutex.RLock()
	defer cacheMutex.RUnlock()
	data, ok := memoryCache[key]
	return data, ok
}

func Set(key string, data []byte) {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()
	memoryCache[key] = data
}

func ClearCache() {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()
	memoryCache = make(map[string][]byte)
}
