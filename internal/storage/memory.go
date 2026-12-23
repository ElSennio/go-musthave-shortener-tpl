package storage

import (
	"errors"
)

type URLStorage interface {
	Save(key string, data string) error
	Find(key string) (string, error)
}

type MemoryStorage struct {
	urls map[string]string
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		urls: make(map[string]string),
	}
}

func (storage *MemoryStorage) Save(key string, data string) error {
	storage.urls[key] = data

	return nil
}

var ErrNotFound = errors.New("URL not found")

func (storage *MemoryStorage) Find(key string) (string, error) {
	data, ok := storage.urls[key]
	if !ok {
		return "", ErrNotFound
	}

	return data, nil
}

func (storage *MemoryStorage) Len() int {
	return len(storage.urls)
}
