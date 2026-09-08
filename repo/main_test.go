package repo

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/dimmig/api/config/migrations"
	"github.com/dimmig/api/models"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

// testDB is a throwaway postgres for what fakes can't catch: real sql, bun tags, ON CONFLICT and migrator ddl
var testDB *bun.DB

func TestMain(m *testing.M) {
	if os.Getenv("SKIP_DB_TESTS") != "" {
		fmt.Println("repo: SKIP_DB_TESTS set, skipping database suite")
		os.Exit(0)
	}

	ctx := context.Background()
	container, err := tcpostgres.Run(ctx,
		"postgres:17-alpine",
		tcpostgres.WithDatabase("eureka_test"),
		tcpostgres.WithUsername("test"),
		tcpostgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(90*time.Second),
		),
	)
	if err != nil {
		fmt.Printf("repo: could not start Postgres (is Docker running?): %v\n", err)
		fmt.Println("repo: set SKIP_DB_TESTS=1 to skip this suite")
		os.Exit(1)
	}
	defer func() { _ = testcontainers.TerminateContainer(container) }()

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		fmt.Printf("repo: connection string: %v\n", err)
		os.Exit(1)
	}

	sqldb := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(dsn)))
	testDB = bun.NewDB(sqldb, pgdialect.New())
	testDB.RegisterModel((*models.MessageDocumentRel)(nil))

	// same migrator as production, so a broken struct tag fails here
	migrator := migrations.NewUniversalMigrator(testDB)
	migrations.ConfigureQuizSchema(migrator)
	migrations.ConfigureChatSchema(migrator)
	if err := migrator.MigrateAll(ctx,
		&models.User{}, &models.Document{}, &models.ChatSession{}, &models.Message{},
		&models.SourceCitation{}, &models.MessageDocumentRel{}, &models.DocumentContent{},
		&models.Quiz{}, &models.QuizQuestion{}, &models.QuizAttempt{},
	); err != nil {
		fmt.Printf("repo: migrations failed: %v\n", err)
		os.Exit(1)
	}

	code := m.Run()
	_ = testDB.Close()
	_ = testcontainers.TerminateContainer(container)
	os.Exit(code)
}

// truncate clears the given tables so each test starts from a known state.
func truncate(t *testing.T, tables ...string) {
	t.Helper()
	for _, table := range tables {
		if _, err := testDB.ExecContext(context.Background(), "TRUNCATE TABLE "+table+" CASCADE"); err != nil {
			t.Fatalf("truncate %s: %v", table, err)
		}
	}
}

func seedUser(t *testing.T, email string) *models.User {
	t.Helper()
	user := &models.User{
		Base:     models.Base{CreatedAt: time.Now(), UpdatedAt: time.Now()},
		ID:       uuidV4(t),
		FullName: "Test User",
		Email:    email,
		Password: "hashed",
	}
	if _, err := testDB.NewInsert().Model(user).Exec(context.Background()); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return user
}

func seedDocument(t *testing.T, userID string) *models.Document {
	t.Helper()
	doc := &models.Document{
		Base:     models.Base{CreatedAt: time.Now(), UpdatedAt: time.Now()},
		ID:       uuidV4(t),
		UserID:   parseUUID(t, userID),
		Name:     "Book.pdf",
		Size:     1234,
		Ext:      "application/pdf",
		Status:   models.DocumentStatusReady,
		Progress: 100,
	}
	if _, err := testDB.NewInsert().Model(doc).Exec(context.Background()); err != nil {
		t.Fatalf("seed document: %v", err)
	}
	return doc
}
