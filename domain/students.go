package domain

import "time"

type Student struct {
	IDStudent     int `gorm:"primaryKey;column:id_student"`
	Name          string
	NumberStudent string
	CreatedAt     time.Time
	Grades []Grade `gorm:"foreignKey:IDStudent"`
}
