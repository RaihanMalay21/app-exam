package domain

import "time"

type Grade struct {
	IDGrade   int `gorm:"primaryKey;column:id_grade"`
	Grade     int
	IDExam    int
	IDStudent int
	CreatedAt time.Time
	UpdatedAt time.Time
	Student   Student `gorm:"foreignKey:IDStudent;references:IDStudent"`
}
