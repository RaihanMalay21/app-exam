package service

import (
	"context"
	"net/http"

	"github.com/RaihanMalay21/server-app-exam-system/domain"
)

func (s *Service) StartExam(ctx context.Context, req *domain.StartExamRequest, response map[string]interface{}) (*domain.StartExamResponse, int) {
	if err := s.validateStartExam(req, response); err != nil {
		return nil, http.StatusBadRequest
	}

	exam, err := s.repo.GetExamByCode(ctx, req.CodeExam)
	if err != nil {
		response["error"] = err
		return nil, http.StatusInternalServerError
	}

	lecturer, err := s.repo.GetLecturerById(ctx, exam.IDLecturer)
	if err != nil {
		response["error"] = err
		return nil, http.StatusInternalServerError
	}

	student := &domain.Student{
		Name:          req.FullName,
		NumberStudent: req.NumberStudent,
	}

	if err := s.repo.CreateStudent(ctx, student); err != nil {
		response["error"] = err
		return nil, http.StatusInternalServerError
	}

	questions, err := s.repo.GetQuestionsWithChoices(ctx, exam.IDExam)
	if err != nil {
		response["error"] = err
		return nil, http.StatusInternalServerError
	}

	return &domain.StartExamResponse{
		ExamID:          exam.IDExam,
		CodeExam:        exam.CodeExam,
		Lecturer:        lecturer.Username,
		Title:           exam.Title,
		TotalQuestions:  exam.TotalQuestions,
		StartAt:         exam.StartAt,
		EndAt:           exam.EndAt,
		DurationMinutes: exam.DurationMinutes,
		StudentID:       student.IDStudent,
		Questions:       questions,
	}, http.StatusOK
}

func (s *Service) FinishExam(
	ctx context.Context,
	req *domain.FinishExamRequest,
	response map[string]interface{},
) (*domain.FinishExamResponse, int) {
	if err := s.validateFinishExam(req, response); err != nil {
		return nil, http.StatusBadRequest
	}

	correctChoices, err := s.repo.GetCorrectChoicesByExam(ctx, req.IDExam)
	if err != nil {
		response["error"] = err
		return nil, http.StatusInternalServerError
	}

	correctMap := make(map[int]int)
	for _, c := range correctChoices {
		correctMap[c.IDQuestion] = c.IDChoice
	}

	totalCorrect := 0
	for _, ans := range req.Answers {
		if correctChoice, ok := correctMap[ans.IDQuestion]; ok {
			if ans.IDChoice == correctChoice {
				totalCorrect++
			}
		}
	}

	totalQuestion := len(correctMap)
	grade := (totalCorrect * 100) / totalQuestion

	gradeData := &domain.Grade{
		IDExam:    req.IDExam,
		IDStudent: req.IDStudent,
		Grade:     grade,
	}

	if err := s.repo.CreateGrade(ctx, gradeData); err != nil {
		response["error"] = err
		return nil, http.StatusInternalServerError
	}

	return &domain.FinishExamResponse{
		IDExam:        req.IDExam,
		IDStudent:     req.IDStudent,
		Grade:         grade,
		TotalCorrect:  totalCorrect,
		TotalQuestion: totalQuestion,
	}, http.StatusOK
}
