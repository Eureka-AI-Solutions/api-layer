package migrations

import (
	"context"
	"fmt"
	"github.com/uptrace/bun"
	"log"
	"reflect"
)

// UniversalMigrator combines manual and automatic migrations
type UniversalMigrator struct {
	autoMigrator *SmartAutoMigrator
	db           *bun.DB
}

// NewUniversalMigrator creates a new universal migrator
func NewUniversalMigrator(db *bun.DB) *UniversalMigrator {
	return &UniversalMigrator{
		autoMigrator: NewSmartAutoMigrator(db),
		db:           db,
	}
}

// MigrateAll runs both manual migrations and auto-migrations
func (um *UniversalMigrator) MigrateAll(ctx context.Context, models ...interface{}) error {
	if len(models) > 0 {
		log.Println("Running automatic migrations...")
		if err := um.autoMigrator.AutoMigrate(ctx, models...); err != nil {
			return fmt.Errorf("automatic migrations failed: %w", err)
		}
		log.Println("Automatic migrations completed")
	}

	return nil
}

// RegisterModel allows registering models with custom configurations
func (um *UniversalMigrator) RegisterModel(model interface{}, config TableConfig) {
	um.autoMigrator.RegisterModel(model, config)
}

// RegisterCustomType allows registering custom type mappings
func (um *UniversalMigrator) RegisterCustomType(goType reflect.Type, sqlType string) {
	um.autoMigrator.RegisterCustomType(goType, sqlType)
}

// MigrateService is a convenience function for services
func MigrateService(ctx context.Context, db *bun.DB, serviceName string, models ...interface{}) error {
	log.Printf("🚀 Running database migrations for %s...\n", serviceName)

	migrator := NewUniversalMigrator(db)

	if err := migrator.MigrateAll(ctx, models...); err != nil {
		return fmt.Errorf("migration failed for service %s: %w", serviceName, err)
	}

	log.Printf("All migrations completed successfully for %s!\n", serviceName)
	return nil
}

// ServiceModelRegistry helps organize models per service
type ServiceModelRegistry struct {
	models  map[string][]interface{}
	configs map[string][]TableConfig
}

// RegisterServiceModel registers a model for a specific service
func (smr *ServiceModelRegistry) RegisterServiceModel(service string, model interface{}, config ...TableConfig) {
	smr.models[service] = append(smr.models[service], model)
	if len(config) > 0 {
		smr.configs[service] = append(smr.configs[service], config[0])
	}
}

// GetModelsForService returns models registered for a service
func (smr *ServiceModelRegistry) GetModelsForService(service string) []interface{} {
	return smr.models[service]
}

// GetConfigsForService returns configs for a service
func (smr *ServiceModelRegistry) GetConfigsForService(service string) []TableConfig {
	return smr.configs[service]
}

// CourseSectionModelConfig returns standard configuration for CourseSection model
func CourseSectionModelConfig() TableConfig {
	return TableConfig{
		TableName: "course_sections",
		Indexes: []Index{
			{Name: "idx_course_sections_course_id", Columns: []string{"course_id"}},
			{Name: "idx_course_sections_type", Columns: []string{"type"}},
			{Name: "idx_course_sections_created_at", Columns: []string{"created_at"}},
		},
		Relationships: []Relationship{
			{
				Column:           "course_id",
				ReferencedTable:  "courses",
				ReferencedColumn: "id",
				OnDelete:         "CASCADE",
				OnUpdate:         "CASCADE",
			},
		},
		EnumConstraints: map[string][]string{
			"type": {"lesson", "quiz", "assignment"},
		},
		CustomColumns: map[string]string{
			"content":     "TEXT",
			"description": "TEXT",
		},
	}
}
