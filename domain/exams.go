package domain

import "time"

type Exam struct {
	IDExam          int `gorm:"primaryKey;column:id_exam"`
	Title           string
	CodeExam        string
	IDLecturer      int `gorm:"column:id_lecturer"`
	TotalQuestions  int
	StartAt         time.Time
	EndAt           time.Time
	DurationMinutes int
	CreatedAt       time.Time
	UpdatedAt       time.Time

	Questions []Question `gorm:"foreignKey:IDExam"`
	Grades    []Grade    `gorm:"foreignKey:IDExam"`
}

type StartExamRequest struct {
	NumberStudent string `json:"number_student" validate:"required"`
	FullName      string `json:"full_name" validate:"required,min=3"`
	CodeExam      string `json:"code_exam" validate:"required,min=3,exist_code"`
}

type StartExamResponse struct {
	ExamID          int         `json:"id_exam"`
	CodeExam        string      `json:"code_exam"`
	Lecturer        string      `json:"lecturer"`
	StudentID       int         `json:"id_student"`
	Title           string      `json:"title"`
	TotalQuestions  int         `json:"total_questions"`
	StartAt         time.Time   `json:"start_at"`
	EndAt           time.Time   `json:"end_at"`
	DurationMinutes int         `json:"duration"`
	Questions       interface{} `json:"questions"`
}

type FinishExamRequest struct {
	IDExam    int `json:"id_exam" validate:"required"`
	IDStudent int `json:"id_student" validate:"required"`
	Answers   []struct {
		IDQuestion int `json:"id_question" validate:"required"`
		IDChoice   int `json:"id_choice" validate:"required"`
	} `json:"answers" validate:"required,min=1,dive"`
}

type FinishExamResponse struct {
	IDExam        int `json:"id_exam"`
	IDStudent     int `json:"id_student"`
	Grade         int `json:"grade"`
	TotalCorrect  int `json:"total_correct"`
	TotalQuestion int `json:"total_question"`
}

type CreateExamRequest struct {
	Title     string    `json:"title" validate:"required,min=3"`
	StartAt   time.Time `json:"start_at" validate:"required"`
	EndAt     time.Time `json:"end_at" validate:"required,gtfield=StartAt"`
	Duration  int       `json:"duration" validate:"required,min=1"`
	Questions []struct {
		QuestionText string `json:"question_text" validate:"required,min=5"`
		Options      []struct {
			ChoiceText string `json:"choice_text" validate:"required"`
			IsCorrect  bool   `json:"is_correct"`
		} `json:"options" validate:"required,len=4,dive"`
	} `json:"questions" validate:"required,min=1,dive"`
}
