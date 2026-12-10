package migrations

import "github.com/dimmig/api/models"

// ConfigureChatSchema forces the messages answer-control columns to TEXT and adds the foreign-key lookup indexes; call before MigrateAll.
func ConfigureChatSchema(m *UniversalMigrator) {
	m.RegisterModel((*models.ChatSession)(nil), TableConfig{
		Indexes: []Index{
			{Name: "idx_chat_sessions_user_id_created_at", Columns: []string{"user_id", "created_at"}},
		},
	})

	m.RegisterModel((*models.Message)(nil), TableConfig{
		CustomColumns: map[string]string{
			"retrieval_focus":    "TEXT",
			"answer_style":       "TEXT",
			"retrieval_settings": "JSONB",
			"trace":              "JSONB",
		},
		Indexes: []Index{
			{Name: "idx_messages_session_id_created_at", Columns: []string{"session_id", "created_at"}},
		},
	})

	m.RegisterModel((*models.SourceCitation)(nil), TableConfig{
		Indexes: []Index{
			{Name: "idx_source_citations_message_id", Columns: []string{"message_id"}},
		},
	})

	m.RegisterModel((*models.MessageDocumentRel)(nil), TableConfig{
		Indexes: []Index{
			{Name: "idx_message_document_rels_message_id", Columns: []string{"message_id"}},
			{Name: "idx_message_document_rels_session_id", Columns: []string{"session_id"}},
			{Name: "idx_message_document_rels_document_id", Columns: []string{"document_id"}},
		},
	})
}
