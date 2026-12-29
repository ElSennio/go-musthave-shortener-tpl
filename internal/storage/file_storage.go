package storage

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"sync"
)

type fileData struct {
	UUID        int    `json:"uuid"`
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

type FileStorage struct {
	URLStorage
	mu       sync.Mutex
	file     *os.File
	nextUUID int
	encoder  *json.Encoder
}

func (fs *FileStorage) Save(key string, data string) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	_, err := fs.URLStorage.Find(key)
	if err != ErrNotFound {
		return ErrURLAlreadyExist
	}

	record := fileData{
		UUID:        fs.nextUUID,
		ShortURL:    key,
		OriginalURL: data,
	}

	// кодируем и сохраняем в файл
	if err := fs.encoder.Encode(&record); err != nil {
		return err
	}

	// одновременно сохраняем и в мапу
	if err := fs.URLStorage.Save(key, data); err != nil {
		return err

	}

	fs.nextUUID++
	return nil
}

func (fs *FileStorage) Close() error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	return fs.file.Close()
}

func NewFileStorage(fileName string, storage URLStorage) (*FileStorage, error) {

	file, err := os.OpenFile(fileName, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}

	fs := &FileStorage{file: file, URLStorage: storage, encoder: json.NewEncoder(file), nextUUID: 1}
	decoder := json.NewDecoder(fs.file)
	for {
		var data fileData
		err = decoder.Decode(&data)
		if errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			_ = file.Close()
			return nil, err
		}

		// save into in-memory memory (for instance map)
		if err = storage.Save(data.ShortURL, data.OriginalURL); err != nil {
			_ = file.Close()
			return nil, err
		}

		if data.UUID >= fs.nextUUID {
			fs.nextUUID = data.UUID + 1
		}
	}
	return fs, nil

}