package postgres_test

import (
	questionanswersapi "QuestionAnswersAPI"
	"QuestionAnswersAPI/pkg/postgres"
	"context"
	"fmt"
	"os"
	"testing"
)

func TestPostgresDB_AddQuestion(t *testing.T) {
	err := questionanswersapi.Load()
	if err != nil {
		t.Errorf("%v", err)
	}
	//Инициализация БД
	dsn := os.Getenv("DB_DSN")
	db, err := postgres.New(dsn)
	if err != nil {
		t.Error("Ошибка подключения к БД:", err)
	}
	question := postgres.Question{
		Text: "Whats time?",
	}
	ctx := context.Background()
	//Добавление вопроса в БД
	qID, err := db.AddQuestion(ctx, question)
	if err != nil {
		t.Fatalf("Ошибка добавления вопроса: %v", err)
	}
	fmt.Println(qID)

	//Получение всех вопросов
	questions, err := db.GetQuestions(ctx)
	if err != nil {
		t.Fatalf("Ошибка получения вопросов: %v", err)
	}

	//Проверка наличия добавленного вопроса в списке
	found := false
	for _, q := range questions {
		if q.Id == qID && q.Text == question.Text {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Добавленный вопрос не найден в списке")
	}
	//Осчимтка БД от добавленной записи
	err = db.RemoveQuestion(ctx, qID)
	if err != nil {
		t.Errorf("Ошибка удаления данных из БД:%v", err)
	}
}

func TestPostgresDB_GetQuestAndAnswers(t *testing.T) {
	//Инициализация БД
	err := questionanswersapi.Load()
	if err != nil {
		t.Errorf("%v", err)
	}
	dsn := os.Getenv("DB_DSN")
	db, err := postgres.New(dsn)
	if err != nil {
		t.Fatalf("Ошибка подключения к БД: %v", err)
	}

	ctx := context.Background()

	//Добавление вопроса
	quest := postgres.Question{
		Text: "How old are you?",
	}

	qID, err := db.AddQuestion(ctx, quest)
	if err != nil {
		t.Fatalf("Ошибка добавления вопроса: %v", err)
	}

	//Добавление ответа
	answer := postgres.Answer{
		Question_id: qID,
		User_id:     143,
		Text:        "24",
	}

	_, err = db.AddAnswer(ctx, answer)
	if err != nil {
		t.Fatalf("Ошибка добавления ответа: %v", err)
	}

	//Тестируемая функция получения вопроса и ответов на него
	gotQuestion, gotAnswers, err := db.GetQuestAndAnswers(ctx, qID)
	if err != nil {
		t.Fatalf("Ошибка получения вопроса и ответов: %v", err)
	}

	//Проверка cодержания полученного вопроса
	if gotQuestion.Text != quest.Text {
		t.Errorf("Ожидался текст:%s. Получили:%s", quest.Text, gotQuestion.Text)
	}

	//Проверка количества полученных отетов
	if len(gotAnswers) != 1 {
		t.Fatalf("Ожидался 1 ответ, получили %d", len(gotAnswers))
	}

	//Проверка содержания полученных ответов
	if gotAnswers[0].Text != answer.Text {
		t.Errorf("Ожидался ответ '%s', получили '%s'", answer.Text, gotAnswers[0].Text)
	}
	//Удаление вопроса вместе с ответами
	err = db.RemoveQuestion(ctx, qID)
	if err != nil {
		t.Errorf("Ошибка очистки данных:%v", err)
	}
}

func TestPostgresDB_GetAnswer(t *testing.T) {
	//Инициализая БД
	err := questionanswersapi.Load()
	if err != nil {
		t.Errorf("%v", err)
	}
	dsn := os.Getenv("DB_DSN")
	db, err := postgres.New(dsn)
	if err != nil {
		t.Fatalf("Ошибка подключения к БД: %v", err)
	}

	ctx := context.Background()

	//Добавление вопроса
	quest := postgres.Question{
		Text: "What is your name?",
	}

	qID, err := db.AddQuestion(ctx, quest)
	if err != nil {
		t.Fatalf("Ошибка добавления вопроса: %v", err)
	}

	//Добавление ответа
	answer := postgres.Answer{
		Question_id: qID,
		User_id:     143,
		Text:        "Dens",
	}

	aID, err := db.AddAnswer(ctx, answer)
	if err != nil {
		t.Fatalf("Ошибка добавления ответа: %v", err)
	}

	//Тестируемая функция получения ответа по Id
	gщtAnswer, err := db.GetAnswer(ctx, aID)
	if err != nil {
		t.Errorf("Ошибка получения ответа:%v", err)
	}

	//Проверка ответа на содержание
	if gщtAnswer.Text != answer.Text {
		t.Errorf("Ожидался ответ:%s. Получили %s.", answer.Text, gщtAnswer.Text)
	}

	//Удаление ответа из БД
	err = db.RemoveAnswer(ctx, aID)
	if err != nil {
		t.Errorf("Ошибка удаления ответа на вопрос:%v", err)
	}
	//Удаления вопроса с ответами
	err = db.RemoveQuestion(ctx, qID)
	if err != nil {
		t.Errorf("Ошибка удаления вопроса с ответами:%v", err)
	}
}
