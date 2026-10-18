package migrations

import "github.com/dimmig/api/models"

// ConfigureChatSchema forces the messages answer-control columns to TEXT; call before MigrateAll.
func ConfigureChatSchema(m *UniversalMigrator) {
	m.RegisterModel((*models.Message)(nil), TableConfig{
		CustomColumns: map[string]string{
			"retrieval_focus":    "TEXT",
			"answer_style":       "TEXT",
			"retrieval_settings": "JSONB",
			"trace":              "JSONB",
		},
	})
}
