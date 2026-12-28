package compress

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGzipMiddleWareCompress(t *testing.T) {
	type want struct {
		status          int
		contentEncoding string
		body            string
	}

	tests := []struct {
		name            string
		acceptEncoding  string // что шлёт клиент в Accept-Encoding
		contentEncoding string // что шлёт клиент в Content-Encoding
		contentType    string // какой Content-Type выставит stubHandler
		body            string // тело для отправки/ответа
		sendBrokenGzip  bool   // флаг для теста битого gzip
		want            want
	}{
		{
			name:           "compresses JSON response when client accepts gzip",
			acceptEncoding: "gzip",
			contentType:   "application/json",
			body:           `{"result":"http://localhost:8080/abc"}`,
			want: want{
				status:          http.StatusOK,                            // какой статус клиент получает
				contentEncoding: "gzip",                                   // какой тип клиент получает
				body:            `{"result":"http://localhost:8080/abc"}`, // результат после разархивирования
			},
		},
	}

	for _, test := range tests {
		checker := func(t *testing.T) {

			stubHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", test.contentType)
				w.WriteHeader(test.want.status)
				_, _ = w.Write([]byte(test.body)) // 9 байт
			})

			gzipHandler := GzipMiddleware(stubHandler)

			r := httptest.NewRequest(http.MethodGet, "/test", nil)
			r.Header.Set("Accept-Encoding", test.acceptEncoding)

			w := httptest.NewRecorder()
			gzipHandler.ServeHTTP(w, r)

			res := w.Result()

			defer res.Body.Close()

			//  проведения разархивирования результата
			zr, err := gzip.NewReader(res.Body)

			require.NoError(t, err)
			defer zr.Close()

			decompressBody, err := io.ReadAll(zr)
			require.NoError(t, err)

			assert.Equal(t, test.want.body, string(decompressBody))

			assert.Equal(t, test.want.status, res.StatusCode)
			assert.Equal(t, test.want.contentEncoding, res.Header.Get("Content-Encoding"))

		}

		t.Run(test.name, checker)

	}
}
