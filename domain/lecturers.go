package domain

import "time"

type Lecturer struct {
	IDLecturer int `gorm:"primaryKey;column:id_lecturer"`
	Username   string
	Email      string
	Password   string
	CreatedAt  time.Time

	Exams []Exam `gorm:"foreignKey:IDLecturer"`
}
