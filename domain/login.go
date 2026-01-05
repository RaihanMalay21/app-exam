package domain

type Login struct {
	Email    string `validate:"required,email"`
	Password string `validate:"required"`
}
