package helpers

import (
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"
)

var (
	once              sync.Once
	validatorInstance *validator.Validate
)

// GetValidator mengembalikan instance validator (singleton)
func GetValidator() *validator.Validate {
	once.Do(func() {
		validatorInstance = validator.New()
	})
	return validatorInstance
}

func ParseValidationErrors(err error) map[string]string {
	errs := make(map[string]string)
	if vErrors, ok := err.(validator.ValidationErrors); ok {
		for _, e := range vErrors {
			field := e.Field()
			switch e.Tag() {
			case "required":
				errs[strings.ToLower(field)] = field + " wajib diisi"
			case "email":
				errs[strings.ToLower(field)] = field + " harus email valid"
			case "min":
				errs[strings.ToLower(field)] = field + " minimal " + e.Param() + " karakter"
			case "max":
				errs[strings.ToLower(field)] = field + " maksimal " + e.Param() + " karakter"
			case "eqfield":
				errs[strings.ToLower(field)] = field + " harus sama dengan " + e.Param()
			default:
				errs[strings.ToLower(field)] = field + " tidak valid"
			}
		}
	} else {
		errs["error"] = err.Error()
	}
	return errs
}
