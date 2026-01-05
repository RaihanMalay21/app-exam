package main

import (
	"log"
	"os"

	"github.com/RaihanMalay21/server-app-exam-system/config"
	"github.com/RaihanMalay21/server-app-exam-system/controllers"
	"github.com/RaihanMalay21/server-app-exam-system/helper"
	"github.com/RaihanMalay21/server-app-exam-system/middlewares"
	"github.com/RaihanMalay21/server-app-exam-system/repository"
	"github.com/RaihanMalay21/server-app-exam-system/service"
	"github.com/RaihanMalay21/server-app-exam-system/validation"
	"github.com/labstack/echo/v4"
)

func main() {
	configs := config.ConstructorConfig()
	configs.ConnectionDB()
	helpers := helper.ConstructorHelper()
	middlewares := middlewares.ConstructorMiddlewares(helpers)

	trans := validation.TranslatorIDN()
	validations := validation.ConstructorValidate(trans, configs.DB_PSQL)
	validate := validations.RegisterCustomValidations()

	repositorys := repository.ConstructorRepo(configs.DB_PSQL)
	services := service.ConstructorService(repositorys, helpers, validate, trans)
	controllers := controllers.ConstructorController(services, helpers)
	configs.InitKeys()

	e := echo.New()
	e.Use(middlewares.CORSMiddleware())
	e.POST("/exam/start", controllers.StartExam)
	e.POST("/exam/finish", controllers.FinishExam)
	e.POST("/login", controllers.LoginLecturer)
	e.POST("/signup", controllers.SignupLecturer)

	l := e.Group("/lecturer")
	l.Use(middlewares.LecturerAuthorization())
	l.GET("/logout", controllers.LogoutLecturer)
	l.GET("/exams", controllers.GetExamsByLecturer)
	l.POST("/exams", controllers.CreateExam)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Server running on port:", port)

	if err := e.Start(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
