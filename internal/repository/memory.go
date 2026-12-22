package repository

import (
	"encoding/json"
	"errors"
	"io"
	"os"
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

var nextUUID int = 1

type FileData struct {
	UUID        int    `json:"uuid"`
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

type FileURLDecorator struct {
	file    *os.File
	storage URLStorage
}

func (dec *FileURLDecorator) WriteFileData(data *FileData) error {
	return json.NewEncoder(dec.file).Encode(data)
}


var ErrTry2SaveExistedShortenUrl = errors.New("try to save existed shorten URL")

func (dec *FileURLDecorator) Save(key string, data string) error {

	_, err := dec.storage.Find(key)
	if err != ErrNotFound {
		return ErrTry2SaveExistedShortenUrl
	}

	var result FileData

	result.UUID = nextUUID
	nextUUID++
	result.ShortURL = key
	result.OriginalURL = data

	err = dec.WriteFileData(&result)
	if err != nil {
		return err
	}
	return dec.storage.Save(key, data)
}

func (dec *FileURLDecorator) Find(key string) (string, error) {
	return dec.storage.Find(key)
}
func (dec *FileURLDecorator) Close() error{
	return dec.file.Close()
}

func NewFileURLDecorator(fileName string, storage URLStorage) (*FileURLDecorator, error) {

	file, err := os.OpenFile(fileName, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}

	dec := &FileURLDecorator{file: file, storage: storage}
	decoder := json.NewDecoder(dec.file)
	for {
		var data FileData
		err = decoder.Decode(&data)
		if errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, err
		}

		storage.Save(data.ShortURL, data.OriginalURL)
	}
	return dec, nil

}

