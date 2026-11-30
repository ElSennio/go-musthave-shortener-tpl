package services

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ElSennio/go-musthave-shortener-tpl/internal/config"
	"github.com/stretchr/testify/assert"
)

func TestGetMethod(t *testing.T) {
	type want struct {
		code        int
		contentType string
		realURL     string
	}

	tests := []struct {
		name    string
		request string
		want    want
		service URLService
	}{
		{
			name:    "valid ID",
			request: "http://localhost:8080/dfaffdfg",
			want: want{
				code:        http.StatusTemporaryRedirect,
				contentType: "text/html; charset=utf-8",
				realURL:     "https://practicum.yandex.ru/",
			},
			service: URLService{
				urls: map[string]string{
					"dfaffdfg": "https://practicum.yandex.ru/",
				},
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
			service: URLService{
				urls: map[string]string{
					"dfaffdfg": "https://practicum.yandex.ru/",
				},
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
			service: URLService{
				urls: map[string]string{
					"dfaffdfg": "https://practicum.yandex.ru/",
				},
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
			service: URLService{
				urls: map[string]string{
					"dfaffdfg": "https://practicum.yandex.ru/",
				},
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
			service: URLService{
				urls: map[string]string{
					"kjhkjkj":  "https://logo.com/",
					"dfaffdfg": "https://practicum.yandex.ru/",
					"dfjfja":   "https://wiki.com/",
				},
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
			service: URLService{
				urls: map[string]string{
					"dfaffdfg": "https://practicum.yandex.ru/",
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(
				http.MethodGet,
				test.request,
				nil,
			)
			w := httptest.NewRecorder()

			router := NewRouter(&test.service)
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
		want        want
		service     URLService
	}{
		{
			name:        "add new item in map",
			requestBody: "https://practicum.yandex.ru/",
			want: want{
				code:        http.StatusCreated,
				contentType: "text/plain",
				urls: map[string]string{
					"abc123": "https://practicum.yandex.ru/",
				},
				body: "http://localhost:8080/abc123",
			},
			service: URLService{
				urls:        map[string]string{},
				idGenerator: func() (string, error) { return "abc123", nil },
			},
		},
		{
			name:        "several items in map",
			requestBody: "https://practicum.yandex.ru/",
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
			service: URLService{
				urls: map[string]string{
					"sff":   "https://logo.com/",
					"nvvnv": "https://wiki.com/",
				},
				idGenerator: func() (string, error) { return "abc123", nil },
			},
		},
		{
			name:        "error wrong generateID() function",
			requestBody: "https://practicum.yandex.ru/",
			want: want{
				code:        http.StatusInternalServerError,
				contentType: "text/plain; charset=utf-8",
				urls:        map[string]string{},
				body:        "generation failed\n",
			},
			service: URLService{
				urls: map[string]string{},
				idGenerator: func() (string, error) {
					return "", errors.New("generation failed")
				},
			},
		},
		{
			name:        "empty request body",
			requestBody: "",
			want: want{
				code:        http.StatusBadRequest,
				contentType: "text/plain; charset=utf-8",
				urls:        map[string]string{},
				body:        "Empty URL\n",
			},
			service: URLService{
				urls: map[string]string{},
				idGenerator: func() (string, error) {
					return "abc123", nil
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(
				http.MethodPost,
				"http://localhost:8080/",
				strings.NewReader(test.requestBody),
			)
			w := httptest.NewRecorder()

			router := NewRouter(&test.service)
			router.ServeHTTP(w, req)

			res := w.Result()
			defer res.Body.Close()

			assert.Equal(t, test.want.code, res.StatusCode)
			assert.Equal(t, test.want.urls, test.service.urls)
			assert.Equal(t, test.want.body, w.Body.String())
			assert.Equal(t, test.want.contentType, res.Header.Get("Content-Type"))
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
			body:   "",
		},

		{
			name:   "invalid method",
			method: http.MethodDelete,
			path:   "http://localhost:8080/",
			body:   "",
		},

		{
			name:   "invalid post test: empty body",
			method: http.MethodPost,
			path:   "http://localhost:8080/",
			body:   "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
			w := httptest.NewRecorder()

			service := NewURLService()
			router := NewRouter(service)
			router.ServeHTTP(w, req)

			res := w.Result()
			defer res.Body.Close()

			assert.Equal(t, http.StatusBadRequest, res.StatusCode)
		})
	}

}

func TestCustomBaseURL(t *testing.T) {
	oldBaseURL := config.ConfigFlags.BaseURL

	config.ConfigFlags.BaseURL = "http://localhost:9090"

	t.Cleanup(func() {
		config.ConfigFlags.BaseURL = oldBaseURL
	})

	service := &URLService{
		urls: make(map[string]string),
		idGenerator: func() (string, error) {
			return "abc123", nil
		},
	}

	router := NewRouter(service)

	req := httptest.NewRequest(
		http.MethodPost,
		"http://localhost:8080/",
		strings.NewReader("https://practicum.yandex.ru/"),
	)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	assert.Equal(t, "http://localhost:9090/abc123", w.Body.String())
}

func TestPostGetMethod(t *testing.T) {

	url := "https://practicum.yandex.ru/"
	hostPath := "https://localhost:8080"

	reqPost := httptest.NewRequest(http.MethodPost, hostPath, strings.NewReader(url))
	wPost := httptest.NewRecorder()

	service := URLService{
		urls:        map[string]string{},
		idGenerator: func() (string, error) { return "abc123", nil },
	}

	router := NewRouter(&service)
	router.ServeHTTP(wPost, reqPost)

	resPost := wPost.Result()
	defer resPost.Body.Close()

	assert.Equal(t, http.StatusCreated, resPost.StatusCode)
	assert.Equal(t, map[string]string{"abc123": "https://practicum.yandex.ru/"}, service.urls)
	assert.Equal(t, "http://localhost:8080/abc123", wPost.Body.String())

	// create new request: Get method
	urlFromPost := wPost.Body.String()
	reqGet := httptest.NewRequest(http.MethodGet, urlFromPost, nil)
	wGet := httptest.NewRecorder()

	router.ServeHTTP(wGet, reqGet)

	resGet := wGet.Result()
	defer resGet.Body.Close()
	assert.Equal(t, http.StatusTemporaryRedirect, resGet.StatusCode)
	assert.Equal(t, url, resGet.Header.Get("Location"))

}

func TestInvalidURL(t *testing.T) {

	invalidURLS := []string{"invalid url", "google.com", "https://", "12345"}

	service := NewURLService()
	router := NewRouter(service)

	for _, urlPath := range invalidURLS {
		req := httptest.NewRequest(http.MethodPost, "http://localhost:8080/", strings.NewReader(urlPath))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, "Invalid URL\n", w.Body.String())
	}
}
