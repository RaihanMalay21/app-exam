package repository

import (
	"context"

	"github.com/RaihanMalay21/server-app-exam-system/domain"
	"gorm.io/gorm"
)

type Repo struct {
	db *gorm.DB
}

func ConstructorRepo(db *gorm.DB) *Repo {
	return &Repo{
		db: db,
	}
}

func (r *Repo) CreateLecturer(ctx context.Context, data *domain.Lecturer) error {
	return r.db.WithContext(ctx).Create(data).Error
}

func (r *Repo) GetEmailLecturer(ctx context.Context, email string) (*domain.Lecturer, error) {
	var lecturer domain.Lecturer

	err := r.db.WithContext(ctx).
		Select("id_lecturer", "password").
		Where("email = ?", email).
		First(&lecturer).Error

	if err != nil {
		return nil, err
	}

	return &lecturer, nil
}

func (r *Repo) GetLecturerById(ctx context.Context, id int) (*domain.Lecturer, error) {
	var lecturer domain.Lecturer

	err := r.db.WithContext(ctx).
		Where("id_lecturer = ?", id).
		First(&lecturer).Error

	if err != nil {
		return nil, err
	}

	return &lecturer, nil
}

func (r *Repo) CreateExam(ctx context.Context, exam *domain.Exam) error {
	return r.db.WithContext(ctx).Create(exam).Error
}

func (r *Repo) GetExamByCode(ctx context.Context, code string) (*domain.Exam, error) {
	var exam domain.Exam

	err := r.db.WithContext(ctx).
		Where("code_exam = ?", code).
		First(&exam).Error

	if err != nil {
		return nil, err
	}

	return &exam, nil
}

func (r *Repo) IsExamCodeExist(ctx context.Context, code string) (bool, error) {
	var exist bool

	err := r.db.WithContext(ctx).
		Raw(`SELECT EXISTS (SELECT 1 FROM exam WHERE code_exam = ?)`, code).
		Scan(&exist).Error

	return exist, err
}

func (r *Repo) GetExamsByLecturerID(
	ctx context.Context,
	lecturerID int,
) ([]domain.Exam, error) {

	var exams []domain.Exam

	err := r.db.WithContext(ctx).
		Where("id_lecturer = ?", lecturerID).
		Preload("Questions").
		Preload("Questions.Choices").
		Preload("Grades").
		Preload("Grades.Student").
		Order("created_at DESC").
		Find(&exams).Error

	if err != nil {
		return nil, err
	}

	return exams, nil
}

func (r *Repo) CreateStudent(ctx context.Context, student *domain.Student) error {
	return r.db.WithContext(ctx).Create(student).Error
}

func (r *Repo) CreateQuestion(ctx context.Context, q *domain.Question) error {
	return r.db.WithContext(ctx).Create(q).Error
}

func (r *Repo) CreateChoice(ctx context.Context, c *domain.Choice) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *Repo) GetQuestionsWithChoices(
	ctx context.Context,
	examID int,
) ([]domain.Question, error) {

	var questions []domain.Question

	err := r.db.WithContext(ctx).
		Where("id_exam = ?", examID).
		Preload("Choices").
		Find(&questions).Error

	return questions, err
}

func (r *Repo) CreateGrade(ctx context.Context, grade *domain.Grade) error {
	return r.db.WithContext(ctx).Create(grade).Error
}

func (r *Repo) GetCorrectChoicesByExam(
	ctx context.Context,
	examID int,
) ([]struct {
	IDQuestion int
	IDChoice   int
}, error) {

	var result []struct {
		IDQuestion int
		IDChoice   int
	}

	err := r.db.WithContext(ctx).
		Raw(`
			SELECT c.id_question, c.id_choice
			FROM choice c
			JOIN question q ON q.id_question = c.id_question
			WHERE c.is_correct = true
			  AND q.id_exam = ?
		`, examID).
		Scan(&result).Error

	return result, err
}
