package models_test

import (
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/willa/claude_tempplate/backend/internal/models"
	"github.com/willa/claude_tempplate/backend/internal/testutil"
)

const missingID = "00000000-0000-4000-8000-000000000000"

func TestCreateConversation(t *testing.T) {
	db := testutil.DB(t)

	c, err := models.CreateConversation(db)

	require.NoError(t, err)
	assert.Len(t, c.ID, 36)
	assert.Equal(t, "Nova conversa", c.Title)
	assert.False(t, c.CreatedAt.IsZero())
}

func TestListConversations_OrdemELimite(t *testing.T) {
	db := testutil.DB(t)
	require.NoError(t, db.Exec("LOCK TABLE conversations IN EXCLUSIVE MODE").Error)
	require.NoError(t, db.Exec("DELETE FROM conversations").Error)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	mk := func(created, updated time.Time) string {
		c, err := models.CreateConversation(db)
		require.NoError(t, err)
		require.NoError(t, db.Model(c).Updates(map[string]any{"created_at": created, "updated_at": updated}).Error)
		return c.ID
	}
	old := mk(base, base)
	tieOlder := mk(base.Add(time.Hour), base.Add(5*time.Hour))
	tieNewer := mk(base.Add(2*time.Hour), base.Add(5*time.Hour))

	got, err := models.ListConversations(db)

	require.NoError(t, err)
	require.Len(t, got, 3)
	assert.Equal(t, []string{tieNewer, tieOlder, old}, []string{got[0].ID, got[1].ID, got[2].ID})

	for range 101 {
		_, err := models.CreateConversation(db)
		require.NoError(t, err)
	}
	got, err = models.ListConversations(db)
	require.NoError(t, err)
	assert.Len(t, got, 100)
}

func TestListConversations_Vazio(t *testing.T) {
	db := testutil.DB(t)
	require.NoError(t, db.Exec("LOCK TABLE conversations IN EXCLUSIVE MODE").Error)
	require.NoError(t, db.Exec("DELETE FROM conversations").Error)

	got, err := models.ListConversations(db)

	require.NoError(t, err)
	assert.NotNil(t, got)
	assert.Empty(t, got)
}

func TestFindConversation_NaoEncontrado(t *testing.T) {
	db := testutil.DB(t)

	for _, id := range []string{missingID, "abc", ""} {
		_, err := models.FindConversation(db, id)
		assert.ErrorIs(t, err, gorm.ErrRecordNotFound, id)
	}
}

func TestAddExchange_GravaParEAtualizaTitulo(t *testing.T) {
	db := testutil.DB(t)
	c, _ := models.CreateConversation(db)

	got, msgs, err := models.AddExchange(db, c.ID, "Quanto foi a final?", "3x1", `[{"name":"list_events","input":{}}]`, models.Usage{})

	require.NoError(t, err)
	assert.Equal(t, "Quanto foi a final?", got.Title)
	require.Len(t, msgs, 2)
	assert.Equal(t, "user", msgs[0].Role)
	assert.Equal(t, "Quanto foi a final?", msgs[0].Content)
	assert.Equal(t, "[]", msgs[0].ToolCalls)
	assert.Equal(t, "assistant", msgs[1].Role)
	assert.Equal(t, "3x1", msgs[1].Content)
	assert.JSONEq(t, `[{"name":"list_events","input":{}}]`, msgs[1].ToolCalls)
	assert.Less(t, msgs[0].ID, msgs[1].ID)

	// segunda pergunta não muda o título
	got, _, err = models.AddExchange(db, c.ID, "outra", "ok", "[]", models.Usage{})
	require.NoError(t, err)
	assert.Equal(t, "Quanto foi a final?", got.Title)
}

func TestAddExchange_TituloCortaEm60Runas(t *testing.T) {
	db := testutil.DB(t)
	c, _ := models.CreateConversation(db)
	q := strings.Repeat("é", 61)

	got, _, err := models.AddExchange(db, c.ID, q, "r", "[]", models.Usage{})

	require.NoError(t, err)
	assert.Equal(t, strings.Repeat("é", 60)+"…", got.Title)

	c2, _ := models.CreateConversation(db)
	got, _, err = models.AddExchange(db, c2.ID, strings.Repeat("é", 60), "r", "[]", models.Usage{})
	require.NoError(t, err)
	assert.Equal(t, strings.Repeat("é", 60), got.Title)
}

func TestAddExchange_AtualizaUpdatedAt(t *testing.T) {
	db := testutil.DB(t)
	c, _ := models.CreateConversation(db)
	past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	require.NoError(t, db.Model(c).Update("updated_at", past).Error)

	got, _, err := models.AddExchange(db, c.ID, "q", "r", "[]", models.Usage{})

	require.NoError(t, err)
	assert.True(t, got.UpdatedAt.After(past))
}

func TestAddExchange_NaoEncontrado(t *testing.T) {
	db := testutil.DB(t)

	_, _, err := models.AddExchange(db, missingID, "q", "r", "[]", models.Usage{})

	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestConversationMessages_OrdemAsc(t *testing.T) {
	db := testutil.DB(t)
	c, _ := models.CreateConversation(db)
	_, _, err := models.AddExchange(db, c.ID, "q1", "r1", "[]", models.Usage{})
	require.NoError(t, err)
	_, _, err = models.AddExchange(db, c.ID, "q2", "r2", "[]", models.Usage{})
	require.NoError(t, err)

	msgs, err := models.ConversationMessages(db, c.ID, 0)

	require.NoError(t, err)
	var contents []string
	for _, m := range msgs {
		contents = append(contents, m.Content)
	}
	assert.Equal(t, []string{"q1", "r1", "q2", "r2"}, contents)
}

func TestConversationMessages_UltimasN(t *testing.T) {
	db := testutil.DB(t)
	c, _ := models.CreateConversation(db)
	for _, q := range []string{"q1", "q2", "q3"} {
		_, _, err := models.AddExchange(db, c.ID, q, "r", "[]", models.Usage{})
		require.NoError(t, err)
	}

	msgs, err := models.ConversationMessages(db, c.ID, 3)

	require.NoError(t, err)
	var contents []string
	for _, m := range msgs {
		contents = append(contents, m.Content)
	}
	assert.Equal(t, []string{"r", "q3", "r"}, contents)
}

func TestConversationMessages_Vazia(t *testing.T) {
	db := testutil.DB(t)
	c, _ := models.CreateConversation(db)

	msgs, err := models.ConversationMessages(db, c.ID, 0)

	require.NoError(t, err)
	assert.NotNil(t, msgs)
	assert.Empty(t, msgs)
}

func TestDeleteConversation_ApagaMensagensEmCascata(t *testing.T) {
	db := testutil.DB(t)
	c, _ := models.CreateConversation(db)
	_, _, err := models.AddExchange(db, c.ID, "q", "r", "[]", models.Usage{})
	require.NoError(t, err)

	require.NoError(t, models.DeleteConversation(db, c.ID))

	_, err = models.FindConversation(db, c.ID)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	var n int64
	db.Table("chat_messages").Where("conversation_id = ?", c.ID).Count(&n)
	assert.Zero(t, n)
}

func TestDeleteConversation_NaoEncontrado(t *testing.T) {
	db := testutil.DB(t)

	for _, id := range []string{missingID, "abc"} {
		assert.ErrorIs(t, models.DeleteConversation(db, id), gorm.ErrRecordNotFound, id)
	}
}

func TestAddExchange_ConcorrenteMantemTituloDaPrimeira(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	require.NotEmpty(t, url)
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{}) // conexão real, com commit
	require.NoError(t, err)

	for range 20 {
		c, err := models.CreateConversation(db)
		require.NoError(t, err)
		t.Cleanup(func() { db.Exec("DELETE FROM conversations WHERE id = ?", c.ID) })

		var wg sync.WaitGroup
		for _, q := range []string{"pergunta A", "pergunta B"} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, _, err := models.AddExchange(db, c.ID, q, "r", "[]", models.Usage{})
				assert.NoError(t, err)
			}()
		}
		wg.Wait()

		msgs, err := models.ConversationMessages(db, c.ID, 0)
		require.NoError(t, err)
		got, err := models.FindConversation(db, c.ID)
		require.NoError(t, err)
		assert.Equal(t, msgs[0].Content, got.Title)
	}
}

func TestAddExchange_TimestampsIguaisAoBanco(t *testing.T) {
	db := testutil.DB(t)
	c, _ := models.CreateConversation(db)

	got, msgs, err := models.AddExchange(db, c.ID, "q", "r", "[]", models.Usage{})
	require.NoError(t, err)

	stored, err := models.FindConversation(db, c.ID)
	require.NoError(t, err)
	assert.True(t, stored.UpdatedAt.Equal(got.UpdatedAt))
	saved, err := models.ConversationMessages(db, c.ID, 0)
	require.NoError(t, err)
	assert.True(t, saved[0].CreatedAt.Equal(msgs[0].CreatedAt))
	assert.True(t, saved[1].CreatedAt.Equal(msgs[1].CreatedAt))
}

func TestCreateConversation_TimestampsIguaisAoBanco(t *testing.T) {
	db := testutil.DB(t)

	c, err := models.CreateConversation(db)
	require.NoError(t, err)

	stored, err := models.FindConversation(db, c.ID)
	require.NoError(t, err)
	assert.True(t, stored.CreatedAt.Equal(c.CreatedAt))
	assert.True(t, stored.UpdatedAt.Equal(c.UpdatedAt))
}

func TestAddExchange_SomaTokensEmVariasTrocas(t *testing.T) {
	db := testutil.DB(t)
	c, err := models.CreateConversation(db)
	require.NoError(t, err)
	assert.Equal(t, models.Usage{}, c.Usage)

	got, _, err := models.AddExchange(db, c.ID, "q1", "r1", "[]", models.Usage{InputTokens: 100, OutputTokens: 10})
	require.NoError(t, err)
	assert.Equal(t, models.Usage{InputTokens: 100, OutputTokens: 10}, got.Usage)
	got, _, err = models.AddExchange(db, c.ID, "q2", "r2", "[]", models.Usage{InputTokens: 50, OutputTokens: 5})
	require.NoError(t, err)
	assert.Equal(t, models.Usage{InputTokens: 150, OutputTokens: 15}, got.Usage)

	stored, err := models.FindConversation(db, c.ID)
	require.NoError(t, err)
	assert.Equal(t, got.Usage, stored.Usage)
}

func TestAddUsage_SomaSemMudarTituloNemUpdatedAt(t *testing.T) {
	db := testutil.DB(t)
	c, err := models.CreateConversation(db)
	require.NoError(t, err)
	past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	require.NoError(t, db.Model(c).UpdateColumn("updated_at", past).Error)

	require.NoError(t, models.AddUsage(db, c.ID, models.Usage{InputTokens: 7, OutputTokens: 2}))
	require.NoError(t, models.AddUsage(db, c.ID, models.Usage{InputTokens: 3, OutputTokens: 1}))

	got, err := models.FindConversation(db, c.ID)
	require.NoError(t, err)
	assert.Equal(t, models.Usage{InputTokens: 10, OutputTokens: 3}, got.Usage)
	assert.Equal(t, "Nova conversa", got.Title)
	assert.True(t, got.UpdatedAt.Equal(past))
}

func TestAddUsage_NaoEncontrado(t *testing.T) {
	db := testutil.DB(t)

	for _, id := range []string{missingID, "abc"} {
		assert.ErrorIs(t, models.AddUsage(db, id, models.Usage{InputTokens: 1}), gorm.ErrRecordNotFound, id)
	}
}

func TestAddUsage_ConcorrenteNaoPerdeSoma(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	require.NotEmpty(t, url)
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{}) // conexão real, com commit
	require.NoError(t, err)
	c, err := models.CreateConversation(db)
	require.NoError(t, err)
	t.Cleanup(func() { db.Exec("DELETE FROM conversations WHERE id = ?", c.ID) })

	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			assert.NoError(t, models.AddUsage(db, c.ID, models.Usage{InputTokens: 2, OutputTokens: 1}))
		})
		wg.Go(func() {
			_, _, err := models.AddExchange(db, c.ID, "q", "r", "[]", models.Usage{InputTokens: 2, OutputTokens: 1})
			assert.NoError(t, err)
		})
	}
	wg.Wait()

	got, err := models.FindConversation(db, c.ID)
	require.NoError(t, err)
	assert.Equal(t, models.Usage{InputTokens: 40, OutputTokens: 20}, got.Usage)
}
