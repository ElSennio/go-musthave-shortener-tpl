package service

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ElSennio/go-musthave-shortener-tpl/internal/storage"
	"github.com/stretchr/testify/assert"
)

const testBaseURL = "http://localhost:8080"

// Creates a storage and populates it with initial test data.
func newTestStorage(t *testing.T, initialURLs map[string]string) *storage.MemoryStorage {
	t.Helper()

	storage := storage.NewMemoryStorage()

	for id, originalURL := range initialURLs {
		if err := storage.Save(id, originalURL); err != nil {
			t.Fatal(err)
		}
	}

	return storage
}

func TestGetMethod(t *testing.T) {
	type want struct {
		code        int
		contentType string
		realURL     string
	}

	tests := []struct {
		name        string
		request     string
		want        want
		initialURLs map[string]string
	}{
		{
			name:    "valid ID",
			request: "http://localhost:8080/dfaffdfg",
			want: want{
				code:        http.StatusTemporaryRedirect,
				contentType: "text/html; charset=utf-8",
				realURL:     "https://practicum.yandex.ru/",
			},
			initialURLs: map[string]string{
				"dfaffdfg": "https://practicum.yandex.ru/",
			},
		},
		{
			name:    "unknown ID",
			request: "http://localhost:8080/ddddd",
			want: want{
				code:        http.StatusNotFound,
				contentType: "text/plain; charset=utf-8",
				realURL:     "",
			},
			initialURLs: map[string]string{
				"dfaffdfg": "https://practicum.yandex.ru/",
			},
		},
		{
			name:    "empty id '/'",
			request: "http://localhost:8080/",
			want: want{
				code:        http.StatusBadRequest,
				contentType: "text/plain; charset=utf-8",
				realURL:     "",
			},
			initialURLs: map[string]string{
				"dfaffdfg": "https://practicum.yandex.ru/",
			},
		},
		{
			name:    "several segments",
			request: "http://localhost:8080/abc/def",
			want: want{
				code:        http.StatusBadRequest,
				contentType: "text/plain; charset=utf-8",
				realURL:     "",
			},
			initialURLs: map[string]string{
				"dfaffdfg": "https://practicum.yandex.ru/",
			},
		},
		{
			name:    "several items in map",
			request: "http://localhost:8080/dfaffdfg",
			want: want{
				code:        http.StatusTemporaryRedirect,
				contentType: "text/html; charset=utf-8",
				realURL:     "https://practicum.yandex.ru/",
			},
			initialURLs: map[string]string{
				"kjhkjkj":  "https://logo.com/",
				"dfaffdfg": "https://practicum.yandex.ru/",
				"dfjfja":   "https://wiki.com/",
			},
		},
		{
			name:    "query parameters",
			request: "http://localhost:8080/dfaffdfg?test=123",
			want: want{
				code:        http.StatusTemporaryRedirect,
				contentType: "text/html; charset=utf-8",
				realURL:     "https://practicum.yandex.ru/",
			},
			initialURLs: map[string]string{
				"dfaffdfg": "https://practicum.yandex.ru/",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			storage := newTestStorage(t, test.initialURLs)
			service := NewURLService(storage, testBaseURL)
			router := NewRouter(service)

			req := httptest.NewRequest(http.MethodGet, test.request, nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			res := w.Result()
			defer res.Body.Close()

			assert.Equal(t, test.want.code, res.StatusCode)
			assert.Equal(t, test.want.realURL, res.Header.Get("Location"))
			assert.Equal(t, test.want.contentType, res.Header.Get("Content-Type"))
		})
	}
}

func TestPostMethod(t *testing.T) {
	type want struct {
		code        int
		urls        map[string]string
		body        string
		contentType string
	}

	tests := []struct {
		name        string
		requestBody string
		initialURLs map[string]string
		idGenerator func() (string, error)
		want        want
	}{
		{
			name:        "add new item in map",
			requestBody: "https://practicum.yandex.ru/",
			initialURLs: map[string]string{},
			idGenerator: func() (string, error) { return "abc123", nil },
			want: want{
				code:        http.StatusCreated,
				contentType: "text/plain",
				urls: map[string]string{
					"abc123": "https://practicum.yandex.ru/",
				},
				body: "http://localhost:8080/abc123",
			},
		},
		{
			name:        "several items in map",
			requestBody: "https://practicum.yandex.ru/",
			initialURLs: map[string]string{
				"sff":   "https://logo.com/",
				"nvvnv": "https://wiki.com/",
			},
			idGenerator: func() (string, error) { return "abc123", nil },
			want: want{
				code:        http.StatusCreated,
				contentType: "text/plain",
				urls: map[string]string{
					"sff":    "https://logo.com/",
					"abc123": "https://practicum.yandex.ru/",
					"nvvnv":  "https://wiki.com/",
				},
				body: "http://localhost:8080/abc123",
			},
		},
		{
			name:        "error wrong generateID() function",
			requestBody: "https://practicum.yandex.ru/",
			initialURLs: map[string]string{},
			idGenerator: func() (string, error) {
				return "", errors.New("generation failed")
			},
			want: want{
				code:        http.StatusInternalServerError,
				contentType: "text/plain; charset=utf-8",
				urls:        map[string]string{},
				body:        "generation failed\n",
			},
		},
		{
			name:        "empty request body",
			requestBody: "",
			initialURLs: map[string]string{},
			idGenerator: func() (string, error) {
				return "abc123", nil
			},
			want: want{
				code:        http.StatusBadRequest,
				contentType: "text/plain; charset=utf-8",
				urls:        map[string]string{},
				body:        "Empty URL\n",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			storage := newTestStorage(t, test.initialURLs)
			service := NewURLService(storage, testBaseURL)
			service.idGenerator = test.idGenerator
			router := NewRouter(service)

			req := httptest.NewRequest(http.MethodPost, "http://localhost:8080/", strings.NewReader(test.requestBody))
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			res := w.Result()
			defer res.Body.Close()

			assert.Equal(t, test.want.code, res.StatusCode)
			assert.Equal(t, test.want.body, w.Body.String())
			assert.Equal(t, test.want.contentType, res.Header.Get("Content-Type"))

			wantURLs := test.want.urls
			// Check stored URLs using the public Find method, urls is a private field
			assert.Equal(t, len(wantURLs), storage.Len())
			for id, wantURL := range wantURLs {
				gotURL, err := storage.Find(id)
				if assert.NoError(t, err) {
					assert.Equal(t, wantURL, gotURL)
				}
			}
		})
	}
}

func TestInvalidRoutes(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{
			name:   "invalid path",
			method: http.MethodGet,
			path:   "http://localhost:8080/abc/def",
		},
		{
			name:   "invalid method",
			method: http.MethodDelete,
			path:   "http://localhost:8080/",
		},
		{
			name:   "invalid post test: empty body",
			method: http.MethodPost,
			path:   "http://localhost:8080/",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			storage := newTestStorage(t, nil)
			service := NewURLService(storage, testBaseURL)
			router := NewRouter(service)

			req := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			res := w.Result()
			defer res.Body.Close()

			assert.Equal(t, http.StatusBadRequest, res.StatusCode)
		})
	}
}

func TestCustomBaseURL(t *testing.T) {
	storage := newTestStorage(t, nil)
	service := NewURLService(storage, "http://localhost:9090")
	service.idGenerator = func() (string, error) { return "abc123", nil }
	router := NewRouter(service)

	req := httptest.NewRequest(http.MethodPost, "http://localhost:8080/", strings.NewReader("https://practicum.yandex.ru/"))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Equal(t, "http://localhost:9090/abc123", w.Body.String())
}

func TestPostGetMethod(t *testing.T) {
	originalURL := "https://practicum.yandex.ru/"
	hostURL := "http://localhost:8080/"

	storage := newTestStorage(t, nil)
	service := NewURLService(storage, testBaseURL)
	service.idGenerator = func() (string, error) { return "abc123", nil }
	router := NewRouter(service)

	// POST: create a short URL.
	reqPost := httptest.NewRequest(http.MethodPost, hostURL, strings.NewReader(originalURL))
	wPost := httptest.NewRecorder()

	router.ServeHTTP(wPost, reqPost)

	resPost := wPost.Result()
	defer resPost.Body.Close()

	assert.Equal(t, http.StatusCreated, resPost.StatusCode)

	savedURL, err := storage.Find("abc123")
	if assert.NoError(t, err) {
		assert.Equal(t, originalURL, savedURL)
	}

	urlFromPost := wPost.Body.String()
	assert.Equal(t, "http://localhost:8080/abc123", urlFromPost)

	// GET: follow the short URL from the POST response.
	reqGet := httptest.NewRequest(http.MethodGet, urlFromPost, nil)
	wGet := httptest.NewRecorder()

	router.ServeHTTP(wGet, reqGet)

	resGet := wGet.Result()
	defer resGet.Body.Close()

	assert.Equal(t, http.StatusTemporaryRedirect, resGet.StatusCode)
	assert.Equal(t, originalURL, resGet.Header.Get("Location"))
}

func TestShortenJSON(t *testing.T) {
	type want struct {
		code        int
		urls        map[string]string
		body        string
		contentType string
	}

	tests := []struct {
		name               string
		requestContentType string
		requestBody        string
		initialURLs        map[string]string
		idGenerator        func() (string, error)
		want               want
	}{
		{
			name:        "add new item in map",
			requestBody: `{"url": "https://practicum.yandex.ru/"}`,
			initialURLs: map[string]string{},
			idGenerator: func() (string, error) { return "abc123", nil },
			want: want{
				code:        http.StatusCreated,
				contentType: "application/json",
				urls: map[string]string{
					"abc123": "https://practicum.yandex.ru/",
				},
				body: `{"result": "http://localhost:8080/abc123"}`,
			},
		},
		{
			name:        "several items in map",
			requestBody: `{"url": "https://practicum.yandex.ru/"}`,
			initialURLs: map[string]string{
				"sff":   "https://logo.com/",
				"nvvnv": "https://wiki.com/",
			},
			idGenerator: func() (string, error) { return "abc123", nil },
			want: want{
				code:        http.StatusCreated,
				contentType: "application/json",
				urls: map[string]string{
					"sff":    "https://logo.com/",
					"abc123": "https://practicum.yandex.ru/",
					"nvvnv":  "https://wiki.com/",
				},
				body: `{"result": "http://localhost:8080/abc123"}`,
			},
		},
		{
			name:        "error wrong generateID() function",
			requestBody: `{"url": "https://practicum.yandex.ru/"}`,
			initialURLs: map[string]string{},
			idGenerator: func() (string, error) {
				return "", errors.New("generation failed")
			},
			want: want{
				code:        http.StatusInternalServerError,
				contentType: "text/plain; charset=utf-8",
				urls:        map[string]string{},
				body:        "generation failed\n",
			},
		},
		{
			name:        "empty request body",
			requestBody: "",
			initialURLs: map[string]string{},
			idGenerator: func() (string, error) {
				return "abc123", nil
			},
			want: want{
				code:        http.StatusBadRequest,
				contentType: "text/plain; charset=utf-8",
				urls:        map[string]string{},
				body:        "EOF\n",
			},
		},
		{
			name:        "empty url in json",
			requestBody: `{"url": "   "}`,
			initialURLs: map[string]string{},
			idGenerator: func() (string, error) { return "abc123", nil },
			want: want{
				code:        http.StatusBadRequest,
				contentType: "text/plain; charset=utf-8",
				urls:        map[string]string{},
				body:        "Empty URL\n",
			},
		},
		{
			name:               "unsupported content type returns 415",
			requestContentType: "text/plain",
			requestBody:        `{"url": "https://practicum.yandex.ru/"}`,
			initialURLs:        map[string]string{},
			idGenerator:        func() (string, error) { return "abc123", nil },
			want: want{
				code:        http.StatusUnsupportedMediaType,
				contentType: "text/plain; charset=utf-8",
				urls:        map[string]string{},
				body:        "Unsupported Media Type\n",
			},
		},
		{
			name:               "invalid json with valid content type returns 400",
			requestContentType: "application/json",
			requestBody:        `{"url": "https://practicum.yandex.ru/"`,
			initialURLs:        map[string]string{},
			idGenerator:        func() (string, error) { return "abc123", nil },
			want: want{
				code:        http.StatusBadRequest,
				contentType: "text/plain; charset=utf-8",
				urls:        map[string]string{},
				body:        "unexpected EOF\n",
			},
		},
	}

	for _, test := range tests {
		checker := func(t *testing.T) {
			storage := newTestStorage(t, test.initialURLs)
			service := NewURLService(storage, testBaseURL)
			service.idGenerator = test.idGenerator
			router := NewRouter(service)

			req := httptest.NewRequest(http.MethodPost, "http://localhost:8080/api/shorten", strings.NewReader(test.requestBody))
			contentType := test.requestContentType
			if contentType == "" {
				contentType = "application/json"
			}
			req.Header.Set("Content-Type", contentType)

			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			res := w.Result()

			defer res.Body.Close()

			assert.Equal(t, test.want.code, res.StatusCode)
			if strings.HasPrefix(test.want.contentType, "application/json") {
				assert.JSONEq(t, test.want.body, w.Body.String())
			} else { // in case of error inside server response
				assert.Equal(t, test.want.body, w.Body.String())
			}
			assert.Equal(t, test.want.contentType, res.Header.Get("Content-Type"))

			wantURLs := test.want.urls
			// Check stored URLs using the public Find method, urls is a private field
			assert.Equal(t, len(wantURLs), storage.Len())
			for id, wantURL := range wantURLs {
				gotURL, err := storage.Find(id)
				if assert.NoError(t, err) {
					assert.Equal(t, wantURL, gotURL)
				}
			}

		}

		t.Run(test.name, checker)
	}

}

func TestInvalidURL(t *testing.T) {
	invalidURLs := []string{"invalid url", "google.com", "https://", "12345"}
	endpoints := []string{"http://localhost:8080/", "http://localhost:8080/api/shorten"}
	toJSON := func(str string) string { return fmt.Sprintf(`{"url":"%s"}`, str) }
	tests := []struct {
		invalidURL string
		endpoint   string
	}{
		{invalidURL: invalidURLs[0], endpoint: endpoints[0]},
		{invalidURL: invalidURLs[1], endpoint: endpoints[0]},
		{invalidURL: invalidURLs[2], endpoint: endpoints[0]},
		{invalidURL: invalidURLs[3], endpoint: endpoints[0]},

		{invalidURL: toJSON(invalidURLs[0]), endpoint: endpoints[1]},
		{invalidURL: toJSON(invalidURLs[1]), endpoint: endpoints[1]},
		{invalidURL: toJSON(invalidURLs[2]), endpoint: endpoints[1]},
		{invalidURL: toJSON(invalidURLs[3]), endpoint: endpoints[1]},
	}

	for _, test := range tests {
		t.Run(test.invalidURL, func(t *testing.T) {
			storage := newTestStorage(t, nil)
			service := NewURLService(storage, testBaseURL)
			service.idGenerator = func() (string, error) { return "abc123", nil }
			router := NewRouter(service)

			req := httptest.NewRequest(http.MethodPost, test.endpoint, strings.NewReader(test.invalidURL))
			if test.endpoint == endpoints[1] {
				req.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.Equal(t, "Invalid URL\n", w.Body.String())

			_, err := storage.Find("abc123")
			assert.Error(t, err)
		})

	}
}