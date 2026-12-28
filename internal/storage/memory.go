package storage

import "sync"

type MemoryStorage struct {
	mu   sync.RWMutex
	urls map[string]string
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		urls: make(map[string]string),
	}
}

func (storage *MemoryStorage) Save(key string, data string) error {
	storage.mu.Lock()
	defer storage.mu.Unlock()

	if _, exists := storage.urls[key]; exists {
		return ErrURLAlreadyExist
	}

	storage.urls[key] = data

	return nil
}

func (storage *MemoryStorage) Find(key string) (string, error) {
	storage.mu.RLock()
	defer storage.mu.RUnlock()

	data, ok := storage.urls[key]
	if !ok {
		return "", ErrNotFound
	}

	return data, nil
}

func (storage *MemoryStorage) Len() int {
	storage.mu.RLock()
	defer storage.mu.RUnlock()

	return len(storage.urls)
}