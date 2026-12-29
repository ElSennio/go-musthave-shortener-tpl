package compress

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type clientWant struct {
	status          int
	contentEncoding string
	clientBody      string
}

type CompressTestingData struct {
	name           string     // имя под-теста
	acceptEncoding string     // что шлёт клиент в Accept-Encoding
	contentType    string     // какой Content-Type выставит dummyHandler
	serverBody     string     // тело для отправки ответа от сервера
	makeCompress   bool       // нужно ли архивирование на стороне сервера
	want           clientWant // результат на стороне клиента
}

func compressChecker(t *testing.T, want *clientWant, res *http.Response) {
	decompressedReader, err := gzip.NewReader(res.Body)

	require.NoError(t, err)
	defer decompressedReader.Close()

	decompressBody, err := io.ReadAll(decompressedReader)
	require.NoError(t, err)

	assert.Equal(t, want.clientBody, string(decompressBody))

	assert.Equal(t, want.status, res.StatusCode)
	assert.Equal(t, want.contentEncoding, res.Header.Get("Content-Encoding"))
}

func notCompressChecker(t *testing.T, want *clientWant, res *http.Response) {

	// Сначала один раз читаем весь одноразовый поток в слайс байт
	rawBody, err := io.ReadAll(res.Body)
	require.NoError(t, err)

	_, err = gzip.NewReader(bytes.NewReader(rawBody))

	require.Error(t, err) // дополнительная проверка что не было архивирования на сервере

	assert.Equal(t, want.clientBody, string(rawBody))

	assert.Equal(t, want.status, res.StatusCode)
	assert.Equal(t, want.contentEncoding, res.Header.Get("Content-Encoding"))
}

func TestGzipMiddleWareCompress(t *testing.T) {

	tests := []CompressTestingData{
		{
			name:           "compresses JSON response when client accepts gzip",
			acceptEncoding: "gzip",
			contentType:    "application/json",
			serverBody:     `{"result":"http://localhost:8080/abc"}`,
			makeCompress:   true,
			want: clientWant{
				status:          http.StatusOK,                            // какой статус клиент получает
				contentEncoding: "gzip",                                   // какой тип клиент получает
				clientBody:      `{"result":"http://localhost:8080/abc"}`, // результат после разархивирования
			},
		},
		{
			name:           "compresses HTML response when client accepts gzip",
			acceptEncoding: "gzip",
			contentType:    "text/html",
			serverBody:     `<html><body><h1>Hello</h1></body></html>`,
			makeCompress:   true,
			want: clientWant{
				status:          http.StatusOK,                              // какой статус клиент получает
				contentEncoding: "gzip",                                     // какой тип клиент получает
				clientBody:      `<html><body><h1>Hello</h1></body></html>`, // результат после разархивирования
			},
		},

		{
			name:           "don't compress JSON response when client doesn't accept gzip",
			acceptEncoding: "",
			contentType:    "application/json",
			serverBody:     `{"result":"http://localhost:8080/abc"}`,
			makeCompress:   false,
			want: clientWant{
				status:          http.StatusOK,
				contentEncoding: "",
				clientBody:      `{"result":"http://localhost:8080/abc"}`,
			},
		},
		{
			name:           "don't compress plain text response even when client accepts gzip",
			acceptEncoding: "gzip",
			contentType:    "text/plain",
			serverBody:     `http://localhost:8080/abc`,
			makeCompress:   false,
			want: clientWant{
				status:          http.StatusOK,
				contentEncoding: "",
				clientBody:      `http://localhost:8080/abc`,
			},
		},
		{
			name:           "don't compress JSON response when client rejects gzip with q=0",
			acceptEncoding: "gzip;q=0",
			contentType:    "application/json",
			serverBody:     `{"result":"http://localhost:8080/abc"}`,
			makeCompress:   false,
			want: clientWant{
				status:          http.StatusOK,
				contentEncoding: "",
				clientBody:      `{"result":"http://localhost:8080/abc"}`,
			},
		},
	}

	for _, test := range tests {
		checker := func(t *testing.T) {

			dummyHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", test.contentType)
				w.WriteHeader(test.want.status)
				_, _ = w.Write([]byte(test.serverBody))
			})

			gzipHandler := GzipMiddleware(dummyHandler)

			r := httptest.NewRequest(http.MethodGet, "/test", nil)
			r.Header.Set("Accept-Encoding", test.acceptEncoding)

			w := httptest.NewRecorder()
			gzipHandler.ServeHTTP(w, r)

			res := w.Result()

			defer res.Body.Close()

			//  проведения разархивирования результата
			if test.makeCompress {
				compressChecker(t, &test.want, res)
			} else {
				notCompressChecker(t, &test.want, res)
			}

		}

		t.Run(test.name, checker)

	}
}

type DecompressTestingData struct {
	name            string     // имя под-теста
	contentEncoding string     // что шлёт клиент в Content-Encoding
	clientBody      string     // тело для отправки ответа от клиента в методе Post
	makeDecompress  bool       // нужно ли разархивирование в middleware
	want            clientWant // результат на стороне клиента
}

func TestGzipMiddleWareDecompress(t *testing.T) {

	tests := []DecompressTestingData{
		{
			name:            "decompresses JSON response when client sends gzip compression data",
			contentEncoding: "gzip",
			clientBody:      `{"result":"http://localhost:8080/abc"}`,
			makeDecompress:  true,
			want: clientWant{
				status:          http.StatusCreated,                       // какой статус клиент получает
				contentEncoding: "",                                       // какой тип клиент получает
				clientBody:      `{"result":"http://localhost:8080/abc"}`, // результат после разархивирования
			},
		},

		{
			name:            "decompresses HTML response when client sends gzip compression data",
			contentEncoding: "gzip",
			clientBody:      "<html><body><h1>Hello</h1></body></html>",
			makeDecompress:  true,
			want: clientWant{
				status:          http.StatusCreated,                         // какой статус клиент получает
				contentEncoding: "",                                         // какой тип клиент получает
				clientBody:      "<html><body><h1>Hello</h1></body></html>", // результат после разархивирования
			},
		},

		{
			name:            "don't decompresse JSON response when client doesn't send gzip compression data",
			contentEncoding: "",
			clientBody:      `{"result":"http://localhost:8080/abc"}`,
			makeDecompress:  false,
			want: clientWant{
				status:          http.StatusCreated,                       // какой статус клиент получает
				contentEncoding: "",                                       // какой тип клиент получает
				clientBody:      `{"result":"http://localhost:8080/abc"}`, // результат после разархивирования
			},
		},
	}

	for _, test := range tests {
		checker := func(t *testing.T) {

			dummyHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

				reqBody, err := io.ReadAll(r.Body) // когда мы тут читаем уже заранее произошла декомпрессия в middleware
				require.NoError(t, err)
				w.WriteHeader(test.want.status)
				_, _ = w.Write(reqBody)
			})

			gzipHandler := GzipMiddleware(dummyHandler)

			var requestBody io.Reader
			// архивируем запрос от клиента
			if test.makeDecompress {
				var compressedBody bytes.Buffer
				gzipWriter := gzip.NewWriter(&compressedBody)
				_, err := gzipWriter.Write([]byte(test.clientBody))
				require.NoError(t, err)
				require.NoError(t, gzipWriter.Close()) // Close() сбрасывает буфер и дописывает gzip-footer!
				requestBody = &compressedBody          // 1. Кладём *bytes.Buffer в интерфейс io.Reader

			} else {
				requestBody = strings.NewReader(test.clientBody) // 2. Иначе шлём сырую несжатую строку
			}

			r := httptest.NewRequest(http.MethodPost, "/test", requestBody)
			r.Header.Set("Content-Encoding", test.contentEncoding)
			w := httptest.NewRecorder()
			gzipHandler.ServeHTTP(w, r)

			res := w.Result()

			defer res.Body.Close()

			//  проведения разархивирования результата
			notCompressChecker(t, &test.want, res)

		}

		t.Run(test.name, checker)

	}
}
