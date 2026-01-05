package controllers

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/RaihanMalay21/server-app-exam-system/domain"
	"github.com/labstack/echo/v4"
)

func (h *Controllers) LogoutLecturer(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 10*time.Second)
	defer cancel()

	response := make(map[string]interface{})

	id, ok := c.Get("id").(int)
	if !ok {
		fmt.Println("Failed type assertion id")
		response["error"] = "Failed type asserion id"
		return c.JSON(http.StatusInternalServerError, response)
	}

	cookie := h.service.LogoutLecturer(ctx, id, response)
	if cookie == nil {
		return c.JSON(http.StatusInternalServerError, response)
	}

	c.SetCookie(cookie)

	return c.JSON(http.StatusOK, response)
}

func (ctr *Controllers) LoginLecturer(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 10*time.Second)
	defer cancel()

	response := make(map[string]interface{})

	var req domain.Login
	if err := c.Bind(&req); err != nil {
		response["error"] = "Payload tidak valid"
		return c.JSON(http.StatusBadRequest, response)
	}

	req.Email = strings.TrimSpace(req.Email)

	cookie, statusCode := ctr.service.LoginLecturer(
		ctx,
		&req,
		response,
	)

	if statusCode != http.StatusOK {
		return c.JSON(statusCode, response)
	}

	c.SetCookie(cookie)
	return c.JSON(statusCode, response)
}

func (ctr *Controllers) SignupLecturer(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 10*time.Second)
	defer cancel()

	response := make(map[string]interface{})

	data := new(domain.Lecturer)
	if err := c.Bind(&data); err != nil {
		response["error"] = err.Error()
		return c.JSON(http.StatusInternalServerError, response)
	}

	statusCode := ctr.service.SignupLecturer(ctx, data, response)

	return c.JSON(statusCode, response)
}

func (c *Controllers) CreateExam(ctx echo.Context) error {
	response := make(map[string]interface{})
	lecturerID := ctx.Get("lecturer_id").(int)

	var req domain.CreateExamRequest

	if err := ctx.Bind(&req); err != nil {
		response["error"] = err
		return ctx.JSON(http.StatusBadRequest, response)
	}

	res, statusCode := c.service.CreateExam(ctx.Request().Context(), &req, lecturerID, response)
	if statusCode != http.StatusOK {
		return ctx.JSON(statusCode, response)
	}

	return ctx.JSON(http.StatusOK, res)
}

func (c *Controllers) GetExamsByLecturer(ctx echo.Context) error {
	response := make(map[string]interface{})

	lecturerID := ctx.Get("lecturer_id").(int)

	res, statusCode := c.service.GetExamsByLecturer(
		ctx.Request().Context(),
		lecturerID,
		response,
	)

	if statusCode != http.StatusOK {
		return ctx.JSON(statusCode, response)
	}

	return ctx.JSON(http.StatusOK, map[string]interface{}{
		"data": res,
	})
}
