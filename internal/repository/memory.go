package repository

import (
	"errors"
)

type URLStorage interface {
	Save(key string, data string) error
	Find(key string) (string, error)
}

type MapURLStorage struct {
	urls map[string]string
}

func NewMapURLStorage() *MapURLStorage {
	return &MapURLStorage{
		urls: make(map[string]string),
	}
}

func (storage *MapURLStorage) Save(key string, data string) error {
	storage.urls[key] = data

	return nil
}

var ErrNotFound = errors.New("URL not found")

func (storage *MapURLStorage) Find(key string) (string, error) {
	data, ok := storage.urls[key]
	if !ok {
		return "", ErrNotFound
	}

	return data, nil
}
