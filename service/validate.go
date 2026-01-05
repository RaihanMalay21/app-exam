package service

import (
	"errors"

	"github.com/RaihanMalay21/server-app-exam-system/domain"
	"github.com/go-playground/validator/v10"
)

func (as *Service) validateLoginLecturer(data *domain.Login, response map[string]interface{}) error {
	if err := as.validate.Struct(data); err != nil {
		var errsMessage []map[string]string
		for _, err := range err.(validator.ValidationErrors) {
			errs := map[string]string{
				err.StructField(): err.Translate(as.trans),
			}
			errsMessage = append(errsMessage, errs)
		}
		response["ErrorField"] = errsMessage
		return err
	}

	return nil
}

func (as *Service) validateSignupLecturer(data *domain.Lecturer, response map[string]interface{}) error {
	if err := as.validate.Struct(data); err != nil {
		var errsMessage []map[string]string
		for _, err := range err.(validator.ValidationErrors) {
			errs := map[string]string{
				err.StructField(): err.Translate(as.trans),
			}
			errsMessage = append(errsMessage, errs)
		}
		response["ErrorField"] = errsMessage
		return err
	}

	return nil
}

func (as *Service) validateStartExam(data *domain.StartExamRequest, response map[string]interface{}) error {
	if err := as.validate.Struct(data); err != nil {
		var errsMessage []map[string]string
		for _, err := range err.(validator.ValidationErrors) {
			errs := map[string]string{
				err.StructField(): err.Translate(as.trans),
			}
			errsMessage = append(errsMessage, errs)
		}
		response["ErrorField"] = errsMessage
		return err
	}

	return nil
}

func (as *Service) validateFinishExam(
	req *domain.FinishExamRequest,
	response map[string]interface{},
) error {
	if err := as.validate.Struct(req); err != nil {
		var errsMessage []map[string]string
		for _, err := range err.(validator.ValidationErrors) {
			errs := map[string]string{
				err.StructField(): err.Translate(as.trans),
			}
			errsMessage = append(errsMessage, errs)
		}
		response["ErrorField"] = errsMessage
		return err
	}

	return nil
}

func (as *Service) validateCreateExam(
	req *domain.CreateExamRequest,
	response map[string]interface{},
) error {
	if err := as.validate.Struct(req); err != nil {
		var errsMessage []map[string]string
		for _, err := range err.(validator.ValidationErrors) {
			errs := map[string]string{
				err.StructField(): err.Translate(as.trans),
			}
			errsMessage = append(errsMessage, errs)
		}
		response["ErrorField"] = errsMessage
		return err
	}
	// pastikan hanya satu jawaban benar
	for _, q := range req.Questions {
		correctCount := 0
		for _, opt := range q.Options {
			if opt.IsCorrect {
				correctCount++
			}
		}

		if correctCount != 1 {
			response["error"] = "setiap pertanyaan harus memiliki tepat satu jawaban benar"
			return errors.New("invalid correct answer")
		}
	}

	return nil
}
