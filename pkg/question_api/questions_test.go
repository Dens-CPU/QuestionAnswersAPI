package questionapi

import (
	questionanswersapi "QuestionAnswersAPI"
	"QuestionAnswersAPI/pkg/postgres"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func TestAPI_questionsHandler(t *testing.T) {

	err := questionanswersapi.Load()
	if err != nil {
		t.Fatalf("%v", err)
	}
	dsn := os.Getenv("DB_DSN")
	db, err := postgres.New(dsn)
	if err != nil {
		t.Errorf("Ошибка подключения к БД:%v", err)
	}
	id, err := db.AddQuestion(context.Background(), postgres.Question{
		Text: "Test question",
	})
	if err != nil {
		t.Errorf("Ошибка добавления записи в БД:%v", err)
	}
	api := New(db)
	r := mux.NewRouter()
	api.Endpoints(r)
	req := httptest.NewRequest(http.MethodGet, "/questions", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Ожидался статус %d, Получили %d.", http.StatusOK, rr.Code)
	}

	body := rr.Body.String()
	if !strings.Contains(body, "Test question") {
		t.Errorf("Ответ API не содержит добавленный вопрос. Ответ: %s", body)
	}
	err = db.RemoveQuestion(context.Background(), id)
	if err != nil {
		t.Errorf("Ошибка удаления тестовых данных из БД:%v", err)
	}
}

func TestAPI_newQuestionHandler(t *testing.T) {
	err := questionanswersapi.Load()
	if err != nil {
		t.Fatalf("%v", err)
	}
	dsn := os.Getenv("DB_DSN")
	db, err := postgres.New(dsn)
	if err != nil {
		t.Errorf("Ошибка подключения к БД:%v", err)
	}
	api := New(db)
	r := mux.NewRouter()
	api.Endpoints(r)
	jsonbody := `{
	"text":"Test question"
	}
	`
	req := httptest.NewRequest(http.MethodPost, "/questions", bytes.NewReader([]byte(jsonbody)))
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Ожидался статус %d, Получили %d.", http.StatusOK, rr.Code)
	}
	body := rr.Body.String()

	id, err := strconv.Atoi(strings.TrimSpace(body))
	if err != nil || id <= 0 {
		t.Fatalf("Некорректный ID, получено: %s", body)
	}

	// 3. Проверяем, что вопрос появился в базе
	q, _, err := db.GetQuestAndAnswers(context.Background(), id)
	if err != nil {
		t.Fatalf("Вопрос с id=%d не найден в базе: %v", id, err)
	}

	if q.Text != "Test question" {
		t.Fatalf("Ожидался текст 'Test question', получено '%s'", q.Text)
	}
	err = db.RemoveQuestion(context.Background(), id)
	if err != nil {
		t.Errorf("Ошибка удаления тестовых данных из БД:%v", err)
	}
}
