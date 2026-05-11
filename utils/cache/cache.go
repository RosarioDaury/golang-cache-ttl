package cache

import (
	"errors"
	"log"
	"sync"
	"time"
)

var defaultList *CacheList

type Cache struct {
	Id        int
	Key       string
	Val       string
	CreatedAt time.Time
	UpdatedAt time.Time
	ttl       time.Time
}

type CacheList struct {
	cacheList map[string]Cache
	mu        sync.RWMutex
}

func NewCacheList() *CacheList {
	if defaultList != nil {
		return defaultList
	}
	c := &CacheList{
		cacheList: make(map[string]Cache),
	}
	defaultList = c
	go StartCleanUp()
	return c
}

// SetCache stores key/val with ttl seconds. Uses the list from NewCacheList().
func SetCache(data Cache, ttl int) error {
	if defaultList == nil {
		return errors.New("cache not initialized")
	}

	log.Println("SetCache: setting cache for", data)

	defaultList.mu.Lock()
	defer defaultList.mu.Unlock()

	ttlTime := time.Now().Add(time.Duration(ttl) * time.Second)
	entry := Cache{
		Id:        data.Id,
		Key:       data.Key,
		Val:       data.Val,
		CreatedAt: data.CreatedAt,
		UpdatedAt: data.UpdatedAt,
		ttl:       ttlTime,
	}

	defaultList.cacheList[data.Key] = entry
	return nil
}

func GetCache(key string) (Cache, error) {
	if defaultList == nil {
		return Cache{}, errors.New("cache not initialized")
	}

	defaultList.mu.RLock()
	defer defaultList.mu.RUnlock()

	v, ok := defaultList.cacheList[key]
	log.Println("GetCache: getting cache for", key, "result", v, "ok", ok)
	if !ok {
		return Cache{}, errors.New("value not found")
	}

	data := Cache{
		Id:        v.Id,
		Key:       v.Key,
		Val:       v.Val,
		CreatedAt: v.CreatedAt,
		UpdatedAt: v.UpdatedAt,
	}
	log.Println("GetCache: data", data)
	return data, nil
}

func DeleteCache(key string) error {
	if defaultList == nil {
		return errors.New("cache not initialized")
	}

	defaultList.mu.Lock()
	defer defaultList.mu.Unlock()

	delete(defaultList.cacheList, key)
	return nil
}

func CleanUp() error {
	if defaultList == nil {
		return errors.New("cache not initialized")
	}

	defaultList.mu.Lock()
	defer defaultList.mu.Unlock()

	count := 0
	for key, entry := range defaultList.cacheList {
		if entry.ttl.Before(time.Now()) {
			delete(defaultList.cacheList, key)
			count++
		}
	}

	return nil
}

func StartCleanUp() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		CleanUp()
	}
}
