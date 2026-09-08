package services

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

// testDB is a throwaway postgres for the tests that need a real transaction
var testDB *bun.DB

func TestMain(m *testing.M) {
	if os.Getenv("SKIP_DB_TESTS") != "" {
		fmt.Println("services: SKIP_DB_TESTS set, skipping database-backed tests")
	} else {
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
			fmt.Printf("services: could not start Postgres (is Docker running?): %v\n", err)
			fmt.Println("services: set SKIP_DB_TESTS=1 to skip database-backed tests")
			os.Exit(1)
		}

		dsn, err := container.ConnectionString(ctx, "sslmode=disable")
		if err != nil {
			fmt.Printf("services: connection string: %v\n", err)
			os.Exit(1)
		}

		sqldb := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(dsn)))
		testDB = bun.NewDB(sqldb, pgdialect.New())
		testDB.RegisterModel((*models.MessageDocumentRel)(nil))

		migrator := migrations.NewUniversalMigrator(testDB)
		migrations.ConfigureQuizSchema(migrator)
		migrations.ConfigureChatSchema(migrator)
		if err := migrator.MigrateAll(ctx,
			&models.User{}, &models.Document{}, &models.ChatSession{}, &models.Message{},
			&models.SourceCitation{}, &models.MessageDocumentRel{}, &models.DocumentContent{},
			&models.Quiz{}, &models.QuizQuestion{}, &models.QuizAttempt{},
		); err != nil {
			fmt.Printf("services: migrations failed: %v\n", err)
			os.Exit(1)
		}

		code := m.Run()
		_ = testDB.Close()
		_ = testcontainers.TerminateContainer(container)
		os.Exit(code)
	}

	os.Exit(m.Run())
}
