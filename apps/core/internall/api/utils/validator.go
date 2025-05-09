package utils

import (
	"fmt"
	"io"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func validate(object interface{}) []string {
	validate := validator.New(validator.WithRequiredStructEnabled())
	err := validate.Struct(object)
	if err != nil {
		validationErrors := err.(validator.ValidationErrors)
		return transformValidationError(validationErrors)
	}
	return nil
}

func transformValidationError(err validator.ValidationErrors) []string {
	var error []string = make([]string, 0)
	for _, e := range err {
		switch e.Tag() {
		case "required":
			error = append(error, fmt.Sprintf("%s is required, ", e.Field()))
		case "email":
			error = append(error, fmt.Sprintf("%s is not a valid email, ", e.Value()))
		}
	}
	return error
}

// TODO: add logging and tracing
func ParseAndValidate[T any](entity *T, body io.ReadCloser, errMessage string, c *gin.Context) bool {
	if err := Parse(entity, body); err != nil {
		ErrorCreator(c, 400, errMessage, false, err)
		return false
	}

	if err := validate(entity); err != nil {
		ErrorCreator(c, 400, errMessage, false, err)
		return false
	}

	return true
}
