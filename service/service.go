package service

import (
	"github.com/RaihanMalay21/server-app-exam-system/helper"
	"github.com/RaihanMalay21/server-app-exam-system/repository"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
)

type Service struct {
	repo     *repository.Repo
	helper   *helper.Helper
	validate *validator.Validate
	trans    ut.Translator
}

func ConstructorService(repo *repository.Repo, helper *helper.Helper, validate *validator.Validate, trans ut.Translator) *Service {
	return &Service{
		repo:     repo,
		helper:   helper,
		validate: validate,
		trans:    trans,
	}
}
