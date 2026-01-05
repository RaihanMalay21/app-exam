package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/RaihanMalay21/server-app-exam-system/config"
	"github.com/RaihanMalay21/server-app-exam-system/domain"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func (ss *Service) LogoutLecturer(ctx context.Context, id int, response map[string]interface{}) *http.Cookie {
	cookie := &http.Cookie{
		Name:     "lecturer_token",
		Value:    "",
		HttpOnly: true,
		Secure:   true,
		Path:     "/",
		MaxAge:   -1,
		SameSite: http.SameSiteNoneMode,
	}

	response["success"] = "Logout Successfully"
	return cookie
}

func (s *Service) LoginLecturer(ctx context.Context, data *domain.Login, response map[string]interface{}) (*http.Cookie, int) {
	if err := s.validateLoginLecturer(data, response); err != nil {
		fmt.Println("Login validation failed", err, true)
		return nil, http.StatusBadRequest
	}

	admin, err := s.repo.GetEmailLecturer(ctx, data.Email)
	if err != nil {
		switch err {
		case gorm.ErrRecordNotFound:
			message := fmt.Sprintf("Email %s tidak ditemukan", data.Email)
			response["ErrorField"] = []map[string]string{{"Email": message}}
			return nil, http.StatusBadRequest
		default:
			fmt.Println("Failed to get customer by email", err, true)
			response["error"] = err.Error()
			return nil, http.StatusInternalServerError
		}
	}

	if err := bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(data.Password)); err != nil {
		switch err {
		case bcrypt.ErrMismatchedHashAndPassword:
			response["ErrorField"] = []map[string]string{{"Password": "Password anda salah"}}
			return nil, http.StatusBadRequest
		default:
			fmt.Println("Failed to compare password", err, true)
			response["error"] = err.Error()
			return nil, http.StatusInternalServerError
		}
	}

	cookie, err := s.helper.GenerateJwtToken(
		admin.Username,
		admin.IDLecturer,
		time.Now().Add(1*time.Hour),
		"lecturer_token",
		config.ACCESS_LECTURER_KEY,
		"lecturer-token",
		http.SameSiteNoneMode, // untuk production http.SameSiteStrictMode
		response,
	)
	if err != nil {
		fmt.Println("Failed to generate jwt token", err, true)
		return nil, http.StatusInternalServerError
	}

	response["success"] = "Login Successfully"
	return cookie, http.StatusOK
}

func (as *Service) SignupLecturer(ctx context.Context, data *domain.Lecturer, response map[string]interface{}) int {
	if err := as.validateSignupLecturer(data, response); err != nil {
		return http.StatusBadRequest
	}

	hashPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if err != nil {
		fmt.Println("Failed to hash password", err, true)
		response["error"] = err.Error()
		return http.StatusInternalServerError
	}

	// langsung input ke db saja datanya
	if err := as.repo.CreateLecturer(ctx, &domain.Lecturer{
		Username: data.Username,
		Email:    data.Email,
		Password: string(hashPassword),
	}); err != nil {
		fmt.Println("Failed create lecturer")
		response["error"] = err.Error()
		return http.StatusInternalServerError
	}

	response["success"] = "Signup berhasil, silahkan tunggu kami kirim code verification"
	return http.StatusOK
}

func (s *Service) generateUniqueExamCode(ctx context.Context) (string, error) {
	for i := 0; i < 5; i++ { // max retry
		code := s.helper.GenerateExamCode()

		exist, err := s.repo.IsExamCodeExist(ctx, code)
		if err != nil {
			return "", err
		}

		if !exist {
			return code, nil
		}
	}

	return "", errors.New("failed generate unique exam code")
}

func (s *Service) CreateExam(
	ctx context.Context,
	req *domain.CreateExamRequest,
	lecturerID int,
	response map[string]interface{},
) (map[string]interface{}, int) {
	if err := s.validateCreateExam(req, response); err != nil {
		return nil, http.StatusBadRequest
	}

	codeExam, err := s.generateUniqueExamCode(ctx)
	if err != nil {
		response["error"] = err
		return nil, http.StatusInternalServerError
	}

	exam := &domain.Exam{
		CodeExam:        codeExam,
		Title:           req.Title,
		IDLecturer:      lecturerID,
		StartAt:         req.StartAt,
		DurationMinutes: req.Duration,
		EndAt:           req.EndAt,
		TotalQuestions:  len(req.Questions),
	}

	if err := s.repo.CreateExam(ctx, exam); err != nil {
		response["error"] = err
		return nil, http.StatusInternalServerError
	}

	for _, q := range req.Questions {
		question := &domain.Question{
			IDExam:       exam.IDExam,
			QuestionText: q.QuestionText,
		}

		if err := s.repo.CreateQuestion(ctx, question); err != nil {
			response["error"] = err
			return nil, http.StatusInternalServerError
		}

		for _, opt := range q.Options {
			choice := &domain.Choice{
				IDQuestion: question.IDQuestion,
				ChoiceText: opt.ChoiceText,
				IsCorrect:  opt.IsCorrect,
			}

			if err := s.repo.CreateChoice(ctx, choice); err != nil {
				response["error"] = err
				return nil, http.StatusInternalServerError
			}
		}
	}

	return map[string]interface{}{
		"id_exam":   exam.IDExam,
		"code_exam": exam.CodeExam,
		"message":   "exam berhasil dibuat",
	}, http.StatusOK
}

func (s *Service) GetExamsByLecturer(
	ctx context.Context,
	lecturerID int,
	response map[string]interface{},
) ([]domain.Exam, int) {

	if lecturerID <= 0 {
		response["error"] = "invalid lecturer id"
		return nil, http.StatusBadRequest
	}

	exams, err := s.repo.GetExamsByLecturerID(ctx, lecturerID)
	if err != nil {
		response["error"] = err
		return nil, http.StatusInternalServerError
	}

	return exams, http.StatusOK
}
