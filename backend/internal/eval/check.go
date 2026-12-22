package eval

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/willa/claude_tempplate/backend/internal/models"
)

// Evento sobre o qual o gabarito foi escrito.
const answerKeyEvent = "pgl-major-singapore-2026"

// CheckData roda antes de gastar cota: sem os dados do gabarito, a nota não significa nada.
func CheckData(ctx context.Context, db *gorm.DB) error {
	if _, err := models.FindEventBySlug(db.WithContext(ctx), answerKeyEvent); err != nil {
		return fmt.Errorf("eval: evento %s indisponível no banco: %w", answerKeyEvent, err)
	}
	return nil
}
