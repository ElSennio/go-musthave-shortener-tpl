package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"fmt"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 1. Тестируем ТОЛЬКО Save и проверяем реальное содержимое файла на диске
func TestFileStorageSave(t *testing.T) {
	tempFilePath := filepath.Join(t.TempDir(), "save_test.json")

	fileStorage, err := NewFileStorage(tempFilePath, NewMemoryStorage())
	require.NoError(t, err)
	defer fileStorage.Close()

	// Сохраняем две разные ссылки
	require.NoError(t, fileStorage.Save("abc12345", "https://practicum.yandex.ru"))
	require.NoError(t, fileStorage.Save("xyz98765", "https://golang.org"))

	// Пробуем сохранить существующий ключ — ожидаем ошибку дубликата
	err = fileStorage.Save("abc12345", "https://duplicate.com")
	assert.ErrorIs(t, err, ErrURLAlreadyExist)

	// Читаем сам файл напрямую с диска и проверяем записанные JSON-строки
	rawFileBytes, err := os.ReadFile(tempFilePath)
	require.NoError(t, err)

	fileLines := strings.Split(strings.TrimSpace(string(rawFileBytes)), "\n")
	require.Len(t, fileLines, 2)

	var firstRecord, secondRecord fileData
	require.NoError(t, json.Unmarshal([]byte(fileLines[0]), &firstRecord))
	require.NoError(t, json.Unmarshal([]byte(fileLines[1]), &secondRecord))

	// делаем проверку десериализованных объектов а не строк
	assert.Equal(t, fileData{
		UUID:        1,
		ShortURL:    "abc12345",
		OriginalURL: "https://practicum.yandex.ru",
	}, firstRecord)

	assert.Equal(t, fileData{
		UUID:        2,
		ShortURL:    "xyz98765",
		OriginalURL: "https://golang.org",
	}, secondRecord)
}

// 2. Тестируем вычитку ЗАРАНЕЕ подготовленного файла и работу Find
func TestFileStorageFindFromPrepopulatedFile(t *testing.T) {
	tempFilePath := filepath.Join(t.TempDir(), "prepopulated.json")

	// Заранее кладём готовый файл на диск (обрати внимание на JSON-теги твоей fileData!)
	initialFileContent := strings.Join([]string{
		`{"uuid":1,"short_url":"short1","original_url":"https://ya.ru"}`,
		`{"uuid":5,"short_url":"short5","original_url":"https://github.com"}`,
	}, "\n") + "\n"
	fmt.Println(initialFileContent)

	err := os.WriteFile(tempFilePath, []byte(initialFileContent), 0644)
	require.NoError(t, err)

	// Открываем подготовленный файл через конструктор с чистой мапой
	fileStorage, err := NewFileStorage(tempFilePath, NewMemoryStorage())
	require.NoError(t, err)
	defer fileStorage.Close()

	// Проверяем поиск обеих ссылок
	firstOriginalURL, err := fileStorage.Find("short1")
	require.NoError(t, err)
	assert.Equal(t, "https://ya.ru", firstOriginalURL)

	secondOriginalURL, err := fileStorage.Find("short5")
	require.NoError(t, err)
	assert.Equal(t, "https://github.com", secondOriginalURL)

	// Проверяем поиск несуществующего ключа
	_, err = fileStorage.Find("unknownKey")
	assert.ErrorIs(t, err, ErrNotFound)

	// Заодно проверяем, что nextUUID подстроился под максимальный uuid из файла (5 + 1 = 6)
	assert.Equal(t, 6, fileStorage.nextUUID)
}

// 3. Тестируем ошибки конструктора
func TestNewFileStorageErrors(t *testing.T) {
	t.Run("returns error when file contains corrupted JSON", func(t *testing.T) {
		corruptedFilePath := filepath.Join(t.TempDir(), "corrupted.json")
		err := os.WriteFile(corruptedFilePath, []byte("{broken_json\n"), 0644)
		require.NoError(t, err)

		fileStorage, err := NewFileStorage(corruptedFilePath, NewMemoryStorage())
		assert.Error(t, err)
		assert.Nil(t, fileStorage)
	})

	t.Run("returns error when directory does not exist", func(t *testing.T) {
		invalidFilePath := filepath.Join(t.TempDir(), "missing_dir", "storage.json")

		fileStorage, err := NewFileStorage(invalidFilePath, NewMemoryStorage())
		assert.Error(t, err)
		assert.Nil(t, fileStorage)
	})
}