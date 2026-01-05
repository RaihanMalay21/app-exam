package controllers

import (
	"net/http"

	"github.com/RaihanMalay21/server-app-exam-system/domain"
	"github.com/labstack/echo/v4"
)

func (c *Controllers) StartExam(ctx echo.Context) error {
	response := make(map[string]interface{})
	var req domain.StartExamRequest

	if err := ctx.Bind(&req); err != nil {
		response["error"] = err
		return ctx.JSON(http.StatusBadRequest, response)
	}

	res, statusCode := c.service.StartExam(ctx.Request().Context(), &req, response)
	if statusCode != http.StatusOK {
		return ctx.JSON(statusCode, response)
	}

	return ctx.JSON(http.StatusOK, res)
}

func (c *Controllers) FinishExam(ctx echo.Context) error {
	response := make(map[string]interface{})
	var req domain.FinishExamRequest

	if err := ctx.Bind(&req); err != nil {
		response["error"] = err
		return ctx.JSON(http.StatusBadRequest, response)
	}

	res, statusCode := c.service.FinishExam(ctx.Request().Context(), &req, response)
	if statusCode != http.StatusOK {
		return ctx.JSON(statusCode, response)
	}

	return ctx.JSON(http.StatusOK, res)
}
