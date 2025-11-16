package logs

import (
	"log"
	"net/http"
	"time"
)

// Структура обертки над ответом сервера
type statusRecorder struct {
	http.ResponseWriter
	status int
}

// Функция сохранения статуса ответа от сервера
func (rec *statusRecorder) WriteHeader(code int) {
	rec.status = code
	rec.ResponseWriter.WriteHeader(code)
}

// Промежуточное программное обеспечение для логирования HTTP-запросов
func LogingMidleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		rec := &statusRecorder{
			ResponseWriter: w,
			status:         http.StatusOK, //Код 200 по умолчанию
		}
		next.ServeHTTP(rec, r)

		log.Printf(
			"\nMethod:%s;\nPath:%s;\nIP:%s;\nStaus:%d;\nDuration:%s",
			r.Method,
			r.URL.Path,
			r.RemoteAddr,
			rec.status,
			time.Since(start),
		)
	})
}
