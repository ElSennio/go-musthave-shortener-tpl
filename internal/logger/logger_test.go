package logger

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRequestLogger(t *testing.T) {
	type LoggerData struct {
		Method   string        `json:"method"`
		Status   int           `json:"status"`
		Size     int           `json:"size"`
		Duration time.Duration `json:"duration"`
	}

	tests := []struct {
		name   string
		method string
		want   LoggerData
	}{
		{
			name:   "check Get method",
			method: http.MethodGet,
			want: LoggerData{
				Method: http.MethodGet,
				Status: http.StatusOK,
				Size:   9,
			},
		},

		{
			name:   "check Post method",
			method: http.MethodGet,
			want: LoggerData{
				Method: http.MethodPost,
				Status: http.StatusCreated,
				Size:   9,
			},
		},
	}

	for _, test := range tests {
		checker := func(t *testing.T) {
			buff := &bytes.Buffer{}

			log := slog.New(slog.NewJSONHandler(buff, nil))

			stubHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(test.want.Status)
				_, _ = w.Write([]byte("short_url")) // 9 байт
			})
			logRouter := RequestLogger(log, stubHandler)

			r := httptest.NewRequest(test.method, "/test", nil)
			w := httptest.NewRecorder()
			logRouter.ServeHTTP(w, r)

			var resultLoggerData LoggerData
			err := json.NewDecoder(buff).Decode(&resultLoggerData)
			assert.NoError(t, err)
			assert.Equal(t, test.want.Status, resultLoggerData.Status)
			assert.Equal(t, test.want.Size, resultLoggerData.Size)
			assert.GreaterOrEqual(t, resultLoggerData.Duration, time.Duration(0))

		}

		t.Run(test.name, checker)
	}
}