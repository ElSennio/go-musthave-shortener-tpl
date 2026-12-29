package compress

import (
	"compress/gzip"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// compressWriter реализует интерфейс http.ResponseWriter и позволяет прозрачно для сервера
// сжимать передаваемые данные и выставлять правильные HTTP-заголовки
type CompressWriter struct {
	http.ResponseWriter
	gzipWriter            *gzip.Writer
	headerWritten bool
}



func (c *CompressWriter) Write(p []byte) (int, error) {

	if !c.headerWritten {
		c.WriteHeader(http.StatusOK)
	}

	if c.gzipWriter != nil {
		return c.gzipWriter.Write(p)
	}

	return c.ResponseWriter.Write(p)
}

func (c *CompressWriter) WriteHeader(statusCode int) {
	if c.headerWritten {
		return
	}

	// проверка на то что есть ли в райтере json/html, только в этом случае можем делать сжатие данные
	isContains := strings.Contains(c.ResponseWriter.Header().Get("Content-Type"), "application/json") ||
		strings.Contains(c.ResponseWriter.Header().Get("Content-Type"), "text/html")
	if isContains {
		c.ResponseWriter.Header().Set("Content-Encoding", "gzip")
		c.gzipWriter = gzip.NewWriter(c.ResponseWriter)
	}

	c.headerWritten = true
	c.ResponseWriter.WriteHeader(statusCode)
}

func (c *CompressWriter) Close() error {
	if c.gzipWriter != nil {
		return c.gzipWriter.Close()
	}
	return nil
}

// CompressReader реализует интерфейс io.ReadCloser и позволяет
// прозрачно для сервера декомпрессировать получаемые от клиента данные
type CompressReader struct {
	rawBody io.ReadCloser
	gzipReader      *gzip.Reader
}

func (c *CompressReader) Read(p []byte) (n int, err error) {
	return c.gzipReader.Read(p)
}

func (c *CompressReader) Close() error {
	if err := c.rawBody.Close(); err != nil {
		return err
	}

	return c.gzipReader.Close()
}

func acceptsGzip(header string) bool {
	for _, part := range strings.Split(header, ",") {
		name, params, _ := strings.Cut(part, ";")
		if !strings.EqualFold(strings.TrimSpace(name), "gzip") {
			continue
		}

		for _, param := range strings.Split(params, ";") {
			k, v, ok := strings.Cut(param, "=")
			if ok && strings.EqualFold(strings.TrimSpace(k), "q") {
				q, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
				return err == nil && q > 0
			}
		}
		return true
	}
	return false
}

func GzipMiddleware(next http.Handler) http.Handler {
	f := func(w http.ResponseWriter, r *http.Request) {

		// проверяем, что клиент отправил серверу сжатые данные в формате gzip
		contentEncoding := r.Header.Get("Content-Encoding")
		sendsGzip := strings.Contains(contentEncoding, "gzip")

		if sendsGzip {
			decompressedReader, err := gzip.NewReader(r.Body)

			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			cr := CompressReader{rawBody: r.Body, gzipReader: decompressedReader}
			// присваиваем интерфейсу нашу структуру
			r.Body = &cr
			defer cr.Close()

		}

		// по умолчанию устанавливаем оригинальный http.ResponseWriter как тот,
		// который будем передавать следующей функции
		ow := w

		acceptEncoing := r.Header.Get("Accept-Encoding")
		supportsGzip := acceptsGzip(acceptEncoing)

		if supportsGzip {
			// оборачиваем оригинальный http.ResponseWriter новым с поддержкой сжатия
			cw := &CompressWriter{ResponseWriter: w}
			ow = cw
			// не забываем отправить клиенту все сжатые данные после завершения middleware
			defer cw.Close()
		}

		next.ServeHTTP(ow, r)
	}

	return http.HandlerFunc(f)
}