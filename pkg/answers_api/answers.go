package answersapi

import (
	"QuestionAnswersAPI/pkg/postgres"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gorilla/mux"
)

// Структура API
type API struct {
	Db *postgres.PostgresDB
}

// Инициализация API
func New(db *postgres.PostgresDB) API {
	return API{Db: db}
}

// Мапа для хранения Id пользователя
var (
	userIds = make(map[string]int)
	mu      sync.RWMutex
)

// Генерайия случайных чисел
func init() {
	rand.Seed(time.Now().Unix())
}

func (api *API) Endpoints(r *mux.Router) {
	r.HandleFunc("/questions/{id}/answers", api.newAnswerHandler).Methods(http.MethodPost) //Добавление ответа на вопрос
	r.HandleFunc("/answers/{id}", api.answerHandler).Methods(http.MethodGet)               //Получение конкретного ответа
	r.HandleFunc("/answers/{id}", api.deleteAnswerHandler).Methods(http.MethodDelete)      //Удаление ответа
}

// Добавление ответа на вопрос
func (api *API) newAnswerHandler(w http.ResponseWriter, r *http.Request) {
	//Присваивание идентификатора пользователя
	ip := r.RemoteAddr
	mu.Lock()
	if _, exist := userIds[ip]; !exist {
		userIds[ip] = rand.Intn(10) + 1
	}
	mu.Unlock()

	//Извлечение параметра запроса
	s := mux.Vars(r)["id"]
	id, err := strconv.Atoi(s)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		log.Printf("Ошибка извлечения папраметра запроса:%v\n", err)
		return
	}
	ctx := context.Background()
	var answer postgres.Answer
	err = json.NewDecoder(r.Body).Decode(&answer)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		fmt.Printf("Ошибка декодирования тела запроса:%v\n", err)
		return
	}
	answer.Question_id = id
	answer.User_id = userIds[ip]
	id, err = api.Db.AddAnswer(ctx, answer)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		fmt.Printf("Ошибка добавления записи в БД:%v\n", err)
	}
	w.Write([]byte(strconv.Itoa(id)))
}

// Получение конкретного ответа
func (api *API) answerHandler(w http.ResponseWriter, r *http.Request) {
	//Извлечение параметра запроса
	s := mux.Vars(r)["id"]
	id, err := strconv.Atoi(s)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		log.Printf("Ошибка извлечения папраметра запроса:%v\n", err)
		return
	}
	ctx := context.Background()

	answer, err := api.Db.GetAnswer(ctx, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Printf("Ошибка получения записи из БД:%v\n", err)
	}
	json.NewEncoder(w).Encode(&answer)
}

// Удаление ответа
func (api *API) deleteAnswerHandler(w http.ResponseWriter, r *http.Request) {
	//Извлечение параметра запроса
	s := mux.Vars(r)["id"]
	id, err := strconv.Atoi(s)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		log.Printf("Ошибка извлечения папраметра запроса:%v\n", err)
		return
	}
	ctx := context.Background()
	err = api.Db.RemoveAnswer(ctx, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Printf("Ошибка удаления записи из БД:%v\n", err)
	}
	w.Write([]byte(fmt.Sprintf("Ответ с id=%d успешно удален.", id)))
}
