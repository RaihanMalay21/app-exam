package validation

import (
	"github.com/go-playground/locales/en"
	"github.com/go-playground/locales/id"
	ut "github.com/go-playground/universal-translator"
	validator "github.com/go-playground/validator/v10"
	idTranslations "github.com/go-playground/validator/v10/translations/id"
	"gorm.io/gorm"
)

func TranslatorIDN() ut.Translator {
	en := en.New()
	id := id.New()
	ut := ut.New(en, id)

	trans, _ := ut.GetTranslator("id")

	return trans
}

type Validate struct {
	Trans ut.Translator
	psql  *gorm.DB
}

func ConstructorValidate(trans ut.Translator, psql *gorm.DB) *Validate {
	return &Validate{
		Trans: trans,
		psql:  psql,
	}
}

func (v *Validate) RegisterCustomValidations() *validator.Validate {
	validate := validator.New()

	idTranslations.RegisterDefaultTranslations(validate, v.Trans)

	validate.RegisterValidation("uniqueEmailLecturer", func(fl validator.FieldLevel) bool {
		content := fl.Field().String()
		return v.isUniqueEmailLecturer(content)
	})

	validate.RegisterTranslation("uniqueEmailLecturer", v.Trans, func(ut ut.Translator) error {
		return ut.Add("uniqueEmailLecturer", "Email sudah terdaftar", true)
	}, func(ut ut.Translator, fe validator.FieldError) string {
		t, _ := ut.T("uniqueEmailLecturer", fe.Field())
		return t
	})

	validate.RegisterValidation("exist_code", func(fl validator.FieldLevel) bool {
		codeExam := fl.Field().String()
		return v.isExamCodeExist(codeExam)
	})

	validate.RegisterTranslation("exist_code", v.Trans,
		func(ut ut.Translator) error {
			return ut.Add(
				"exist_code",
				"Kode ujian tidak ditemukan atau tidak valid",
				true,
			)
		},
		func(ut ut.Translator, fe validator.FieldError) string {
			t, _ := ut.T("exist_code")
			return t
		},
	)

	return validate
}
