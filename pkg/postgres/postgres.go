package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Структура вопроса
type Question struct {
	Id        int       //Идентификатор вопроса
	Text      string    //Текст вопроса
	Create_at time.Time //Время создания вопроса
}

// Структура ответа
type Answer struct {
	Id          int       //Идентификатор ответа
	Question_id int       //Идентификатор вопроса
	User_id     int       //Идентификатор пользователя
	Text        string    //Текст ответа
	Create_time time.Time //Время слздания ответа
}

// Структура БД
type PostgresDB struct {
	Db *gorm.DB
}

// Инициализация подключения к БД
func New(dsn string) (*PostgresDB, error) {
	//Подключение к БД
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	//Проверка подключения к БД
	sqlDb, err := db.DB()
	if err != nil {
		return nil, err
	}
	err = sqlDb.Ping()
	if err != nil {
		return nil, err
	}
	return &PostgresDB{Db: db}, nil
}

// Получение списка вопросов
func (p *PostgresDB) GetQuestions(ctx context.Context) ([]Question, error) {
	var questions []Question
	result := p.Db.WithContext(ctx).Order(`create_at DESC`).Find(&questions) //Поиск и добавление записей из БД с учетом временни создания записи
	if result.Error != nil {
		return []Question{}, result.Error
	}
	return questions, nil
}

// Создание нового вопроса
func (p *PostgresDB) AddQuestion(ctx context.Context, question Question) (int, error) {
	question.Create_at = time.Now()
	result := p.Db.WithContext(ctx).Create(&question) //Создание новой записи в БД
	if result.Error != nil {
		return 0, result.Error
	}
	return question.Id, nil
}

// Получение вопроса и ответов на него
func (p *PostgresDB) GetQuestAndAnswers(ctx context.Context, id int) (Question, []Answer, error) {
	var (
		question Question
		answers  []Answer
	)
	db := p.Db.WithContext(ctx)
	result := db.Where("id=?", id).Take(&question) //Получение вопроса из БД по id
	if result.Error != nil {
		return Question{}, []Answer{}, result.Error
	}
	result = db.Where(&Answer{Question_id: id}).Find(&answers) //Получение ответов на вопрос по id
	if result.Error != nil {
		return Question{}, []Answer{}, result.Error
	}
	return question, answers, nil
}

// Удаление вопроса вместе с ответами
func (p *PostgresDB) RemoveQuestion(ctx context.Context, id int) error {
	//Проверка на существование вопроса
	var question Question
	err := p.Db.WithContext(ctx).First(&question, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("вопрос с ID %d не найден", id)
		}
		return err
	}
	//Удаление с помощью транзакции
	return p.Db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Where(&Answer{Question_id: id}).Delete(&Answer{})
		if result.Error != nil {
			return result.Error
		}
		result = tx.Where(&Question{Id: id}).Delete(&Question{})
		if result.Error != nil {
			return result.Error
		}
		return nil
	})
}

// Добавления ответа к вопросу
func (p *PostgresDB) AddAnswer(ctx context.Context, answer Answer) (int, error) {
	//Проверка на существование вопроса
	var question Question
	err := p.Db.WithContext(ctx).First(&question, answer.Question_id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, fmt.Errorf("вопрос с ID %d не найден", answer.Question_id)
		}
		return 0, err
	}

	//Добавление ответа к вопросу
	answer.Create_time = time.Now()
	result := p.Db.WithContext(ctx).Create(&answer)
	if result.Error != nil {
		return 0, result.Error
	}
	return answer.Id, nil
}

// Получения ответа по Id
func (p *PostgresDB) GetAnswer(ctx context.Context, id int) (Answer, error) {
	var answer Answer
	result := p.Db.WithContext(ctx).Where(&Answer{Id: id}).Take(&answer)
	if result.Error != nil {
		return Answer{}, result.Error
	}
	return answer, nil
}

// Удаления ответа
func (p *PostgresDB) RemoveAnswer(ctx context.Context, id int) error {
	//Проверка на существование ответа
	var answer Question
	err := p.Db.WithContext(ctx).First(&answer, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("ответ с ID %d не найден", id)
		}
		return err
	}
	result := p.Db.WithContext(ctx).Where(&Answer{Id: id}).Delete(&Answer{})
	if result.Error != nil {
		return result.Error
	}
	return nil
}
