package storage

type MemoryStorage struct {
	urls map[string]string
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		urls: make(map[string]string),
	}
}

func (storage *MemoryStorage) Save(key string, data string) error {

	if _, exists := storage.urls[key]; exists {
		return ErrURLAlreadyExist
	}

	storage.urls[key] = data

	return nil
}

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
