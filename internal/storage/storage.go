package storage

import "errors"

var (
	ErrNotFound        = errors.New("URL not found")
	ErrURLAlreadyExist = errors.New("short URL already exists")
)

type URLStorage interface {
	Save(shortURL string, originalURL string) error
	Find(shortURL string) (string, error)
}
