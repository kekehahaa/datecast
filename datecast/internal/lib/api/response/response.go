
package response

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

type Response struct {
	Status string `json:"status" example:"OK, Error"`
	Error  string `json:"error,omitempty" example:"Some error"`
}

const (
	StatusOK    = "OK"
	StatusError = "Error"
)

func OK() Response {
	return Response{
		Status: StatusOK,
	}
}

func Error(err string) Response {
	return Response{
		Status: StatusError,
		Error:  err,
	}
}

func ValidationError(errs validator.ValidationErrors) Response {
	var errMsgs []string

	for _, err := range errs {
		switch err.ActualTag() {
		case "required":
			errMsgs = append(errMsgs, fmt.Sprintf("Field '%s' is required", err.Field()))
		case "url":
			errMsgs = append(errMsgs, fmt.Sprintf("Field '%s' must be a valid URL", err.Field()))
		default:
			errMsgs = append(errMsgs, fmt.Sprintf("Field '%s' is not valid", err.Field()))
		}
	}

	return Response{
		Status: StatusError,
		Error:  strings.Join(errMsgs, ", "),
	}
}
