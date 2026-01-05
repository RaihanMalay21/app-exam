package validation

import "fmt"

func (v *Validate) isUniqueEmailLecturer(email string) bool {
	var exist bool
	if err := v.psql.Raw("SELECT EXISTS (SELECT 1 FROM lecturer WHERE email = ?)", email).Scan(&exist).Error; err != nil {
		fmt.Println("Error when query data", err, true)
		return false
	}
	return !exist
}

func (v *Validate) isExamCodeExist(code string) bool {
	var exist bool

	err := v.psql.
		Raw("SELECT EXISTS (SELECT 1 FROM exam WHERE code_exam = ?)", code).
		Scan(&exist).Error

	if err != nil {
		fmt.Println("Error when checking exam code:", err)
		return false
	}

	return exist
}
