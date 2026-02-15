package validate

import (
	"github.com/fishkaoff/notificator-service/internal/domain/models"
	"github.com/fishkaoff/notificator-service/internal/lib/errs"
)

func ValidateMessage(msg *models.Message) error {
	if msg.Name == "" {
		return errs.ErrEmptyName
	}

	if msg.Product == "" {
		return errs.ErrEmptyProduct
	}

	if msg.Phone == "" {
		return errs.ErrEmptyPhone
	}

	return nil
}
