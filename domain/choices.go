package domain

import "time"

type Choice struct {
	IDChoice   int `gorm:"primaryKey;column:id_choice"`
	IDQuestion int `gorm:"column:id_question"`
	ChoiceText string
	IsCorrect  bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
