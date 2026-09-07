package migrations

import "github.com/dimmig/api/models"

// ConfigureQuizSchema registers the quiz tables' array columns, TEXT overrides and FK cascades; call before MigrateAll.
func ConfigureQuizSchema(m *UniversalMigrator) {
	m.RegisterModel((*models.Quiz)(nil), TableConfig{
		CustomColumns: map[string]string{
			"document_ids": "UUID[]",
			"error":        "TEXT",
		},
		Indexes: []Index{
			{Name: "idx_quizzes_user_id_created_at", Columns: []string{"user_id", "created_at"}},
		},
		Relationships: []Relationship{
			{Column: "user_id", ReferencedTable: "users", ReferencedColumn: "id", OnDelete: "CASCADE", OnUpdate: "CASCADE"},
		},
	})

	m.RegisterModel((*models.QuizQuestion)(nil), TableConfig{
		CustomColumns: map[string]string{
			"stem":        "TEXT",
			"explanation": "TEXT",
			"options":     "TEXT[]",
		},
		Indexes: []Index{
			{Name: "idx_quiz_questions_quiz_id", Columns: []string{"quiz_id"}},
		},
		Relationships: []Relationship{
			{Column: "quiz_id", ReferencedTable: "quizzes", ReferencedColumn: "id", OnDelete: "CASCADE", OnUpdate: "CASCADE"},
		},
	})

	m.RegisterModel((*models.QuizAttempt)(nil), TableConfig{
		CustomColumns: map[string]string{
			"answers": "INTEGER[]",
		},
		Indexes: []Index{
			{Name: "idx_quiz_attempts_quiz_id_user_id", Columns: []string{"quiz_id", "user_id"}},
		},
		Relationships: []Relationship{
			{Column: "quiz_id", ReferencedTable: "quizzes", ReferencedColumn: "id", OnDelete: "CASCADE", OnUpdate: "CASCADE"},
			{Column: "user_id", ReferencedTable: "users", ReferencedColumn: "id", OnDelete: "CASCADE", OnUpdate: "CASCADE"},
		},
	})
}
