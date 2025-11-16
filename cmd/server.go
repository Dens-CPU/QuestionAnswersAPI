package main

import (
	questionanswersapi "QuestionAnswersAPI"
	answersapi "QuestionAnswersAPI/pkg/answers_api"
	"QuestionAnswersAPI/pkg/logs"
	"QuestionAnswersAPI/pkg/postgres"
	questionapi "QuestionAnswersAPI/pkg/question_api"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

func main() {
	err := questionanswersapi.Load()
	if err != nil {
		log.Printf("%v\n", err)
	}
	dsn := os.Getenv("DB_DSN")
	db, err := postgres.New(dsn)
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}

	//Регистрация API обработчика
	questionAPI := questionapi.New(db)
	answerAPI := answersapi.New(db)

	//Создание общего маршрутизатора
	mainRouter := mux.NewRouter()
	questionAPI.Endpoints(mainRouter)
	answerAPI.Endpoints(mainRouter)
	mainRouter.Use(logs.LogingMidleware)

	//Настройки сервера
	srv := &http.Server{
		Addr:    ":8080",
		Handler: mainRouter,
	}
	log.Println("Сервер запущен на порту 8080...")
	err = srv.ListenAndServe()
	if err != nil {
		log.Fatal("Ошибка работы сервера:", err)
	}
}
