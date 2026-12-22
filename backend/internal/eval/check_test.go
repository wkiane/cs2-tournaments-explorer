package eval_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/willa/claude_tempplate/backend/internal/eval"
	"github.com/willa/claude_tempplate/backend/internal/models"
	"github.com/willa/claude_tempplate/backend/internal/testutil"
)

func TestCheckData_ExigeOEventoDoGabarito(t *testing.T) {
	db := testutil.DB(t)

	assert.ErrorContains(t, eval.CheckData(context.Background(), db), "pgl-major-singapore-2026")

	require.NoError(t, models.UpsertEvent(db, &models.Event{ExternalID: "x", Name: "Major", Slug: "pgl-major-singapore-2026"}))
	assert.NoError(t, eval.CheckData(context.Background(), db))
}
