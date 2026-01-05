package controllers

import (
	"github.com/RaihanMalay21/server-app-exam-system/helper"
	"github.com/RaihanMalay21/server-app-exam-system/service"
)

type Controllers struct {
	service *service.Service
	helper  *helper.Helper
}

func ConstructorController(service *service.Service, helper *helper.Helper) *Controllers {
	return &Controllers{
		service: service,
		helper:  helper,
	}
}
