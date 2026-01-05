package domain

import "time"

type Question struct {
	IDQuestion   int `gorm:"primaryKey;column:id_question"`
	IDExam       int `gorm:"column:id_exam"`
	QuestionText string
	CreatedAt    time.Time
	UpdatedAt    time.Time

	Choices []Choice `gorm:"foreignKey:IDQuestion"`
}
