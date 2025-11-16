package questionapi

import (
	"QuestionAnswersAPI/pkg/postgres"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// Структура API
type API struct {
	Db *postgres.PostgresDB
}

// Инициализая маршрутизатора
func New(db *postgres.PostgresDB) API {
	return API{Db: db}
}

// Создание обработчиков
func (api *API) Endpoints(r *mux.Router) {
	r.HandleFunc("/questions", api.questionsHandler).Methods(http.MethodGet)              //Список всех вопросов
	r.HandleFunc("/questions", api.newQuestionHandler).Methods(http.MethodPost)           //Создать новый вопрос
	r.HandleFunc("/questions/{id}", api.questionIdHandler).Methods(http.MethodGet)        //Получени вопроса и всех ответов на него
	r.HandleFunc("/questions/{id}", api.deleteQuestionHandler).Methods(http.MethodDelete) //Удаление вопроса вместе с ответами
}

// Список всех вопросов
func (api *API) questionsHandler(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	questions, err := api.Db.GetQuestions(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		log.Printf("Ошибка получения записей из БД:%v\n", err)
		return
	}
	json.NewEncoder(w).Encode(&questions)
}

// Создание нового вопроса
func (api *API) newQuestionHandler(w http.ResponseWriter, r *http.Request) {
	var question postgres.Question
	ctx := context.Background()

	//Декодирование тела ответа
	err := json.NewDecoder(r.Body).Decode(&question)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Printf("Ошибка декодирования тела запроса:%v\n", err)
	}

	//Добавление вопроса в БД
	id, err := api.Db.AddQuestion(ctx, question)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		log.Printf("Ошибка добавления записи в БД:%v\n", err)
	}
	w.Write([]byte(strconv.Itoa(id)))
}

// Получение вопроса и всех ответов на него
func (api *API) questionIdHandler(w http.ResponseWriter, r *http.Request) {
	// Извлечение параметра запроса
	s := mux.Vars(r)["id"]
	id, err := strconv.Atoi(s)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		log.Printf("Ошибка извлечения папраметра запроса:%v\n", err)
		return
	}
	ctx := context.Background()
	question, answers, err := api.Db.GetQuestAndAnswers(ctx, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Printf("Ошибка получения записей из БД:%v\n", err)
		return
	}
	//Формирование ответа клиенту
	resp := struct {
		Question postgres.Question
		Answers  []postgres.Answer
	}{
		Question: question,
		Answers:  answers,
	}
	json.NewEncoder(w).Encode(resp)
}

// Удаление вопроса вместе с ответами
func (api *API) deleteQuestionHandler(w http.ResponseWriter, r *http.Request) {
	// Извлечение параметра запроса
	s := mux.Vars(r)["id"]
	id, err := strconv.Atoi(s)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		log.Printf("Ошибка извлечения папраметра запроса:%v\n", err)
		return
	}
	ctx := context.Background()
	err = api.Db.RemoveQuestion(ctx, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		log.Printf("Ошибка удаления записи из БД:%v\n", err)
		return
	}
}
