package compress

import (
	"compress/gzip"
	"io"
	"net/http"
	"strings"

)

// compressWriter реализует интерфейс http.ResponseWriter и позволяет прозрачно для сервера
// сжимать передаваемые данные и выставлять правильные HTTP-заголовки
type CompressWriter struct {
	W             http.ResponseWriter
	ZW            *gzip.Writer
	headerWritten bool
}

func (c *CompressWriter) Header() http.Header {
	return c.W.Header()
}

func (c *CompressWriter) Write(p []byte) (int, error) {

	if !c.headerWritten {
		c.WriteHeader(http.StatusOK)
	}

	if c.ZW != nil {
		return c.ZW.Write(p)
	}

	return c.W.Write(p)
}

func (c *CompressWriter) WriteHeader(statusCode int) {
	if c.headerWritten {
		return
	}
	isContains := strings.Contains(c.W.Header().Get("Content-Type"), "application/json") ||
		strings.Contains(c.W.Header().Get("Content-Type"), "text/html")
	if isContains {
		c.W.Header().Set("Content-Encoding", "gzip")
		c.ZW = gzip.NewWriter(c.W)
	}
	
	c.headerWritten = true
	c.W.WriteHeader(statusCode)
}

func (c *CompressWriter) Close() error {
	if c.ZW != nil{
		return c.ZW.Close()
	}
	return nil
}

// CompressReader реализует интерфейс io.ReadCloser и позволяет
// прозрачно для сервера декомпрессировать получаемые от клиента данные
type CompressReader struct {
	r  io.ReadCloser
	zr *gzip.Reader
}

func NewCompressReader(r io.ReadCloser) (*CompressReader, error) {
	zr, err := gzip.NewReader(r)

	if err != nil {
		return nil, err
	}

	return &CompressReader{r: r, zr: zr}, nil
}

func (c *CompressReader) Read(p []byte) (n int, err error) {
	return c.zr.Read(p)
}

func (c *CompressReader) Close() error {
	if err := c.r.Close(); err != nil {
		return err
	}

	return c.zr.Close()
}

func GzipMiddleware(next http.Handler) http.Handler {
	f := func(w http.ResponseWriter, r *http.Request) {
		// по умолчанию устанавливаем оригинальный http.ResponseWriter как тот,
		// который будем передавать следующей функции
		ow := w

		acceptEncoing := r.Header.Get("Accept-Encoding")
		supportsGzip := strings.Contains(acceptEncoing, "gzip")

		if supportsGzip {
			// оборачиваем оригинальный http.ResponseWriter новым с поддержкой сжатия
			cw := &CompressWriter{W: w}
			ow = cw
			// не забываем отправить клиенту все сжатые данные после завершения middleware
			defer cw.Close()
		}

		// проверяем, что клиент отправил серверу сжатые данные в формате gzip
		contentEncoding := r.Header.Get("Content-Encoding")
		sendsGzip := strings.Contains(contentEncoding, "gzip")

		if sendsGzip {
			cr, err := NewCompressReader(r.Body)

			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			// присваиваем интерфейсу нашу структуру
			r.Body = cr
			defer cr.Close()

		}

		next.ServeHTTP(ow, r)
	}

	return http.HandlerFunc(f)
}
