package service

import (
	"errands-backend/internal/model"
	"fmt"
)

func badRequestf(format string, args ...interface{}) error {
	return fmt.Errorf("%w: %s", model.ErrBadRequest, fmt.Sprintf(format, args...))
}

func unauthorizedf(format string, args ...interface{}) error {
	return fmt.Errorf("%w: %s", model.ErrUnauthorized, fmt.Sprintf(format, args...))
}

func conflictf(format string, args ...interface{}) error {
	return fmt.Errorf("%w: %s", model.ErrConflict, fmt.Sprintf(format, args...))
}
