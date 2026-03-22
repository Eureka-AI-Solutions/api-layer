package migrations

import (
	"context"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"time"

	"github.com/uptrace/bun"

	"github.com/google/uuid"
)

// SmartAutoMigrator provides advanced automatic database schema migrations
type SmartAutoMigrator struct {
	db              *bun.DB
	tableNames      map[reflect.Type]string
	customTypes     map[reflect.Type]string
	customColumns   map[string]string
	enumConstraints map[string][]string
	relationships   map[string][]Relationship
	indexes         map[string][]Index
}

// Relationship represents a foreign key relationship
type Relationship struct {
	Column           string
	ReferencedTable  string
	ReferencedColumn string
	OnDelete         string
	OnUpdate         string
}

// Index represents a database index
type Index struct {
	Name    string
	Columns []string
	Unique  bool
	Type    string // btree, gin, gist, etc.
}

// TableConfig allows customizing table creation
type TableConfig struct {
	TableName       string
	Indexes         []Index
	Relationships   []Relationship
	EnumConstraints map[string][]string
	CustomColumns   map[string]string // field name -> custom column definition
}

// NewSmartAutoMigrator creates a new smart auto migrator
func NewSmartAutoMigrator(db *bun.DB) *SmartAutoMigrator {
	return &SmartAutoMigrator{
		db:              db,
		tableNames:      make(map[reflect.Type]string),
		customTypes:     make(map[reflect.Type]string),
		customColumns:   make(map[string]string),
		enumConstraints: make(map[string][]string),
		relationships:   make(map[string][]Relationship),
		indexes:         make(map[string][]Index),
	}
}

// RegisterModel registers a model with custom configuration
func (sam *SmartAutoMigrator) RegisterModel(model interface{}, config TableConfig) {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	if config.TableName != "" {
		sam.tableNames[modelType] = config.TableName
	}

	tableName := sam.getTableName(modelType)

	if len(config.Relationships) > 0 {
		sam.relationships[tableName] = config.Relationships
	}

	if len(config.Indexes) > 0 {
		sam.indexes[tableName] = config.Indexes
	}

	for field, values := range config.EnumConstraints {
		sam.enumConstraints[fmt.Sprintf("%s.%s", tableName, field)] = values
	}

	// Store custom column definitions
	for field, columnDef := range config.CustomColumns {
		key := fmt.Sprintf("%s.%s", tableName, field)
		sam.customColumns[key] = columnDef
	}
}

// RegisterCustomType registers a custom type mapping
func (sam *SmartAutoMigrator) RegisterCustomType(goType reflect.Type, sqlType string) {
	sam.customTypes[goType] = sqlType
}

// AutoMigrate performs intelligent automatic migration
func (sam *SmartAutoMigrator) AutoMigrate(ctx context.Context, models ...interface{}) error {
	// First pass: create all tables
	for _, model := range models {
		if err := sam.migrateModel(ctx, model); err != nil {
			return fmt.Errorf("failed to migrate model %T: %w", model, err)
		}
	}

	// Second pass: create relationships (foreign keys)
	for _, model := range models {
		if err := sam.createRelationships(ctx, model); err != nil {
			return fmt.Errorf("failed to create relationships for model %T: %w", model, err)
		}
	}

	// Third pass: create indexes
	for _, model := range models {
		if err := sam.createIndexes(ctx, model); err != nil {
			return fmt.Errorf("failed to create indexes for model %T: %w", model, err)
		}
	}

	return nil
}

// migrateModel migrates a single model
func (sam *SmartAutoMigrator) migrateModel(ctx context.Context, model interface{}) error {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	tableName := sam.getTableName(modelType)

	// Check if table exists
	exists, err := sam.tableExists(ctx, tableName)
	if err != nil {
		return err
	}

	if !exists {
		return sam.createTable(ctx, tableName, modelType)
	}

	// Add missing columns
	if err := sam.addMissingColumns(ctx, tableName, modelType); err != nil {
		return err
	}

	// Update column types if needed
	return sam.updateColumnTypes(ctx, tableName, modelType)
}

// isBaseModelField checks if a field is a base model field (Base, BaseModel, etc.)
func (sam *SmartAutoMigrator) isBaseModelField(field reflect.StructField) bool {
	fieldName := field.Name
	typeName := field.Type.Name()

	// Check common base model names
	baseNames := []string{"Base", "BaseModel", "Model", "Timestamps"}
	for _, baseName := range baseNames {
		if fieldName == baseName || typeName == baseName {
			return true
		}
	}

	return false
}

// getTableName gets table name for a model type
func (sam *SmartAutoMigrator) getTableName(modelType reflect.Type) string {
	if tableName, exists := sam.tableNames[modelType]; exists {
		return tableName
	}

	// Check for bun table tag in any base model field
	for i := 0; i < modelType.NumField(); i++ {
		field := modelType.Field(i)
		if sam.isBaseModelField(field) {
			bunTag := field.Tag.Get("bun")
			if bunTag != "" {
				// Parse bun tag (format: "table:table_name,alias:t")
				parts := strings.Split(bunTag, ",")
				for _, part := range parts {
					if strings.HasPrefix(part, "table:") {
						return strings.TrimPrefix(part, "table:")
					}
				}
			}
		}
	}

	name := modelType.Name()
	return sam.toSnakeCase(name) + "s" // Default pluralization
}

// toSnakeCase converts CamelCase to snake_case
func (sam *SmartAutoMigrator) toSnakeCase(str string) string {
	// Handle acronyms properly (e.g., HTTPClient -> http_client)
	re := regexp.MustCompile(`([a-z0-9])([A-Z])`)
	str = re.ReplaceAllString(str, "${1}_${2}")
	return strings.ToLower(str)
}

// tableExists checks if table exists
func (sam *SmartAutoMigrator) tableExists(ctx context.Context, tableName string) (bool, error) {
	var exists bool
	// Use string concatenation with proper quoting to avoid parameterization issues
	query := fmt.Sprintf(
		"SELECT EXISTS ("+
			"SELECT FROM information_schema.tables "+
			"WHERE table_schema = 'public' "+
			"AND table_name = '%s'"+
			")",
		tableName,
	)
	err := sam.db.NewRaw(query).Scan(ctx, &exists)

	return exists, err
}

// getAllFields recursively collects all fields from a struct, including embedded fields
func (sam *SmartAutoMigrator) getAllFields(modelType reflect.Type) []reflect.StructField {
	var fields []reflect.StructField

	for i := 0; i < modelType.NumField(); i++ {
		field := modelType.Field(i)

		// If it's an embedded struct (base model), recursively get its fields
		if field.Anonymous || sam.isBaseModelField(field) {
			embeddedType := field.Type
			if embeddedType.Kind() == reflect.Ptr {
				embeddedType = embeddedType.Elem()
			}

			if embeddedType.Kind() == reflect.Struct {
				embeddedFields := sam.getAllFields(embeddedType)
				fields = append(fields, embeddedFields...)
			}
		} else {
			fields = append(fields, field)
		}
	}

	return fields
}

// createTable creates a new table
func (sam *SmartAutoMigrator) createTable(ctx context.Context, tableName string, modelType reflect.Type) error {
	var columns []string
	var constraints []string

	// Add UUID extension if needed
	if sam.hasUUIDField(modelType) {
		_, err := sam.db.ExecContext(ctx, `CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`)
		if err != nil {
			return fmt.Errorf("failed to create uuid extension: %w", err)
		}
	}

	for _, field := range sam.getFlatFields(modelType) {
		dbTag := sam.getDBTag(field)
		if dbTag == "" || dbTag == "-" {
			continue
		}

		columnDef := sam.getColumnDefinition(field, dbTag, tableName)
		columns = append(columns, columnDef)

		// Add primary key constraint
		if dbTag == "id" {
			constraints = append(constraints, "PRIMARY KEY (id)")
		}

		// Add unique constraints
		if sam.hasUniqueTag(field) || strings.Contains(strings.ToLower(dbTag), "email") {
			constraints = append(constraints, fmt.Sprintf("UNIQUE (%s)", dbTag))
		}
	}

	allConstraints := strings.Join(constraints, ",\n\t\t\t")
	if allConstraints != "" {
		allConstraints = ",\n\t\t\t" + allConstraints
	}

	query := fmt.Sprintf(`
		CREATE TABLE %s (
			%s%s
		)
	`, tableName, strings.Join(columns, ",\n\t\t\t"), allConstraints)

	fmt.Printf("Creating table: %s\n", query)
	_, err := sam.db.ExecContext(ctx, query)
	return err
}

// addMissingColumns adds missing columns to existing table
func (sam *SmartAutoMigrator) addMissingColumns(ctx context.Context, tableName string, modelType reflect.Type) error {
	existingColumns, err := sam.getExistingColumns(ctx, tableName)
	if err != nil {
		return err
	}

	for _, field := range sam.getFlatFields(modelType) {
		dbTag := sam.getDBTag(field)
		if dbTag == "" || dbTag == "-" {
			continue
		}

		if _, exists := existingColumns[dbTag]; !exists {
			columnDef := sam.getColumnDefinition(field, dbTag, tableName)
			query := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s", tableName, columnDef)

			fmt.Printf("Adding column: %s\n", query)
			_, err := sam.db.ExecContext(ctx, query)
			if err != nil {
				return fmt.Errorf("failed to add column %s: %w", dbTag, err)
			}
		}
	}

	return nil
}

// updateColumnTypes updates column types if they've changed
func (sam *SmartAutoMigrator) updateColumnTypes(ctx context.Context, tableName string, modelType reflect.Type) error {
	existingColumns, err := sam.getExistingColumnTypes(ctx, tableName)
	if err != nil {
		return err
	}

	// Get all fields including embedded ones
	allFields := sam.getAllFields(modelType)

	for _, field := range allFields {
		dbTag := sam.getDBTag(field)
		if dbTag == "" || dbTag == "-" {
			continue
		}

		expectedType := sam.getSQLType(field, dbTag, tableName)
		if currentType, exists := existingColumns[dbTag]; exists {
			if !sam.typesCompatible(currentType, expectedType) {
				// Only update if types are significantly different
				query := fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s TYPE %s", tableName, dbTag, expectedType)
				fmt.Printf("Updating column type: %s\n", query)

				_, err := sam.db.ExecContext(ctx, query)
				if err != nil {
					fmt.Printf("Warning: failed to update column %s type: %v\n", dbTag, err)
					// Don't fail the migration for type updates
				}
			}
		}
	}

	return nil
}

// createRelationships creates foreign key relationships
func (sam *SmartAutoMigrator) createRelationships(ctx context.Context, model interface{}) error {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	tableName := sam.getTableName(modelType)
	relationships := sam.relationships[tableName]

	for _, rel := range relationships {
		constraintName := fmt.Sprintf("fk_%s_%s", tableName, rel.Column)

		// Check if constraint already exists
		exists, err := sam.constraintExists(ctx, constraintName)
		if err != nil {
			return err
		}

		if !exists {
			onDelete := rel.OnDelete
			if onDelete == "" {
				onDelete = "CASCADE"
			}

			onUpdate := rel.OnUpdate
			if onUpdate == "" {
				onUpdate = "CASCADE"
			}

			query := fmt.Sprintf(`
				ALTER TABLE %s 
				ADD CONSTRAINT %s 
				FOREIGN KEY (%s) REFERENCES %s(%s) 
				ON DELETE %s ON UPDATE %s
			`, tableName, constraintName, rel.Column, rel.ReferencedTable, rel.ReferencedColumn, onDelete, onUpdate)

			fmt.Printf("Creating foreign key: %s\n", query)
			_, err := sam.db.ExecContext(ctx, query)
			if err != nil {
				return fmt.Errorf("failed to create foreign key %s: %w", constraintName, err)
			}
		}
	}

	return nil
}

// createIndexes creates database indexes
func (sam *SmartAutoMigrator) createIndexes(ctx context.Context, model interface{}) error {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	tableName := sam.getTableName(modelType)
	indexes := sam.indexes[tableName]

	// Add automatic indexes
	sam.addAutomaticIndexes(ctx, tableName, modelType)

	for _, idx := range indexes {
		exists, err := sam.indexExists(ctx, idx.Name)
		if err != nil {
			return err
		}

		if !exists {
			var query string
			if idx.Unique {
				query = fmt.Sprintf("CREATE UNIQUE INDEX %s ON %s (%s)",
					idx.Name, tableName, strings.Join(idx.Columns, ", "))
			} else {
				indexType := idx.Type
				if indexType == "" {
					indexType = "btree"
				}
				query = fmt.Sprintf("CREATE INDEX %s ON %s USING %s (%s)",
					idx.Name, tableName, indexType, strings.Join(idx.Columns, ", "))
			}

			fmt.Printf("Creating index: %s\n", query)
			_, err := sam.db.ExecContext(ctx, query)
			if err != nil {
				return fmt.Errorf("failed to create index %s: %w", idx.Name, err)
			}
		}
	}

	return nil
}

// addAutomaticIndexes adds common indexes automatically
func (sam *SmartAutoMigrator) addAutomaticIndexes(ctx context.Context, tableName string, modelType reflect.Type) {
	commonIndexFields := []string{"created_at", "updated_at", "email", "user_id", "course_id"}

	// Get all fields including embedded ones
	allFields := sam.getAllFields(modelType)

	for _, field := range allFields {
		dbTag := sam.getDBTag(field)

		for _, indexField := range commonIndexFields {
			if dbTag == indexField {
				indexName := fmt.Sprintf("idx_%s_%s", tableName, dbTag)

				exists, _ := sam.indexExists(ctx, indexName)
				if !exists {
					query := fmt.Sprintf("CREATE INDEX %s ON %s (%s)", indexName, tableName, dbTag)
					fmt.Printf("Creating automatic index: %s\n", query)
					sam.db.ExecContext(ctx, query)
				}
			}
		}
	}
}

// Helper methods

func (sam *SmartAutoMigrator) getDBTag(field reflect.StructField) string {
	// Try "db" tag first (for compatibility)
	dbTag := field.Tag.Get("db")
	if dbTag != "" && dbTag != "-" {
		return dbTag
	}

	// Try "bun" tag as fallback
	bunTag := field.Tag.Get("bun")
	if bunTag != "" && bunTag != "-" {
		// Parse bun tag (format: "column_name,option1,option2" or ",option1,option2")
		parts := strings.Split(bunTag, ",")
		if len(parts) > 0 {
			firstPart := strings.TrimSpace(parts[0])

			// If first part is empty, use snake_case of field name
			if firstPart == "" {
				return sam.toSnakeCase(field.Name)
			}

			// Skip special bun directives that contain colons (like "type:uuid", "table:users")
			if strings.Contains(firstPart, ":") {
				return ""
			}

			return firstPart
		}
	}

	return ""
}

func (sam *SmartAutoMigrator) hasUniqueTag(field reflect.StructField) bool {
	return strings.Contains(field.Tag.Get("db"), "unique") ||
		strings.Contains(field.Tag.Get("gorm"), "unique") ||
		strings.Contains(field.Tag.Get("bun"), "unique")
}

func (sam *SmartAutoMigrator) hasUUIDField(modelType reflect.Type) bool {
	allFields := sam.getAllFields(modelType)
	for _, field := range allFields {
		if field.Type == reflect.TypeOf(uuid.UUID{}) {
			return true
		}
	}
	return false
}

func (sam *SmartAutoMigrator) getExistingColumns(ctx context.Context, tableName string) (map[string]bool, error) {
	query := `
		SELECT column_name
		FROM information_schema.columns
		WHERE table_name = ? AND table_schema = 'public'
	`

	rows, err := sam.db.QueryContext(ctx, query, tableName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns := make(map[string]bool)
	var columnName string

	for rows.Next() {
		if err := rows.Scan(&columnName); err != nil {
			return nil, fmt.Errorf("failed to scan column name: %w", err)
		}
		columns[columnName] = true
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return columns, nil
}

func (sam *SmartAutoMigrator) getExistingColumnTypes(ctx context.Context, tableName string) (map[string]string, error) {
	query := `
		SELECT column_name, data_type 
		FROM information_schema.columns 
		WHERE table_name = ? AND table_schema = 'public'
	`

	rows, err := sam.db.QueryContext(ctx, query, tableName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columnTypes := make(map[string]string)
	var columnName, dataType string
	for rows.Next() {
		if err := rows.Scan(&columnName, &dataType); err != nil {
			return nil, fmt.Errorf("failed to scan column type: %w", err)
		}
		columnTypes[columnName] = dataType
	}

	return columnTypes, rows.Err()
}

func (sam *SmartAutoMigrator) constraintExists(ctx context.Context, constraintName string) (bool, error) {
	query := fmt.Sprintf(
		"SELECT EXISTS ("+
			"SELECT 1 "+
			"FROM information_schema.table_constraints "+
			"WHERE constraint_name = '%s' AND table_schema = 'public'"+
			")",
		constraintName,
	)

	var exists bool
	err := sam.db.NewRaw(query).Scan(ctx, &exists)
	if err != nil {
		return false, fmt.Errorf("failed to check constraint existence: %w", err)
	}

	return exists, nil
}

func (sam *SmartAutoMigrator) indexExists(ctx context.Context, indexName string) (bool, error) {
	query := fmt.Sprintf(
		"SELECT EXISTS ("+
			"SELECT 1 "+
			"FROM pg_indexes "+
			"WHERE indexname = '%s' AND schemaname = 'public'"+
			")",
		indexName,
	)

	var exists bool
	err := sam.db.NewRaw(query).Scan(ctx, &exists)
	if err != nil {
		return false, fmt.Errorf("failed to check index existence: %w", err)
	}

	return exists, nil
}

// typesCompatible checks if two SQL types are compatible
func (sam *SmartAutoMigrator) typesCompatible(currentType, expectedType string) bool {
	// Normalize types for comparison
	currentType = strings.ToLower(strings.TrimSpace(currentType))
	expectedType = strings.ToLower(strings.TrimSpace(expectedType))

	// Handle varchar variations
	if strings.HasPrefix(currentType, "character varying") && strings.HasPrefix(expectedType, "varchar") {
		return true
	}

	return currentType == expectedType
}

func (sam *SmartAutoMigrator) getSQLType(field reflect.StructField, columnName string, tableName ...string) string {
	fieldType := field.Type

	// Handle pointer types
	if fieldType.Kind() == reflect.Ptr {
		fieldType = fieldType.Elem()
	}

	// Check custom column definitions first (if table name provided)
	if len(tableName) > 0 {
		key := fmt.Sprintf("%s.%s", tableName[0], columnName)
		if sqlType, exists := sam.customColumns[key]; exists {
			return sqlType
		}
	}

	// Check custom types
	if sqlType, exists := sam.customTypes[fieldType]; exists {
		return sqlType
	}

	return sam.getDefaultSQLType(fieldType, columnName)
}

func (sam *SmartAutoMigrator) getDefaultSQLType(fieldType reflect.Type, columnName string) string {
	switch fieldType {
	case reflect.TypeOf(uuid.UUID{}):
		return "UUID"
	case reflect.TypeOf(""):
		if strings.Contains(columnName, "email") {
			return "VARCHAR(255)"
		} else if strings.Contains(columnName, "password") {
			return "VARCHAR(255)"
		} else if strings.Contains(columnName, "url") || strings.Contains(columnName, "image") || strings.Contains(columnName, "description") || strings.Contains(columnName, "content") || strings.Contains(columnName, "comment") || strings.Contains(columnName, "notes") || strings.Contains(columnName, "instructions") || strings.Contains(columnName, "data") {
			return "TEXT"
		}
		return "VARCHAR(255)"
	case reflect.TypeOf(0):
		return "INTEGER"
	case reflect.TypeOf(int64(0)):
		return "BIGINT"
	case reflect.TypeOf(float64(0)):
		return "DECIMAL"
	case reflect.TypeOf(true):
		return "BOOLEAN"
	case reflect.TypeOf(time.Time{}):
		return "TIMESTAMP"
	default:
		if fieldType.Kind() == reflect.String {
			return "VARCHAR(50)"
		}
		return "TEXT"
	}
}

func (sam *SmartAutoMigrator) getColumnDefinition(field reflect.StructField, columnName, tableName string) string {
	fieldType := field.Type

	// Handle pointer types
	isNullable := false
	if fieldType.Kind() == reflect.Ptr {
		isNullable = true
		fieldType = fieldType.Elem()
	}

	// Check bun tag for nullability and other options
	bunTag := field.Tag.Get("bun")
	var defaultValue string

	if bunTag != "" {
		parts := strings.Split(bunTag, ",")
		for _, part := range parts {
			switch part {
			case "nullzero":
				isNullable = true
			case "notnull":
				isNullable = false
			default:
				// Check for default value in bun tag
				if strings.HasPrefix(part, "default:") {
					value := strings.TrimPrefix(part, "default:")
					if value == "current_timestamp" {
						defaultValue = "DEFAULT CURRENT_TIMESTAMP"
					} else if value == "0" {
						defaultValue = "DEFAULT 0"
					} else if value == "false" {
						defaultValue = "DEFAULT false"
					} else if value == "true" {
						defaultValue = "DEFAULT true"
					} else {
						defaultValue = fmt.Sprintf("DEFAULT %s", value)
					}
				}
			}
		}
	}

	sqlType := sam.getSQLType(field, columnName, tableName)

	// Set defaults based on type and field name if not already set
	if defaultValue == "" {
		switch fieldType {
		case reflect.TypeOf(uuid.UUID{}):
			if columnName == "id" {
				defaultValue = "DEFAULT uuid_generate_v4()"
			}
		case reflect.TypeOf(true):
			if !isNullable {
				defaultValue = "DEFAULT false"
			}
		case reflect.TypeOf(time.Time{}):
			if columnName == "created_at" || columnName == "updated_at" {
				defaultValue = "DEFAULT CURRENT_TIMESTAMP"
			}
		case reflect.TypeOf(0):
			// For integer fields with NOT NULL, add a default of 0
			if !isNullable {
				defaultValue = "DEFAULT 0"
			}
		}
	}

	// Build column definition
	parts := []string{columnName, sqlType}

	if !isNullable && columnName != "id" {
		parts = append(parts, "NOT NULL")
	}

	if defaultValue != "" {
		parts = append(parts, defaultValue)
	}

	enumKey := fmt.Sprintf("%s.%s", tableName, columnName)
	if enumValues, exists := sam.enumConstraints[enumKey]; exists {
		constraint := fmt.Sprintf("CHECK (%s IN (%s))", columnName, sam.formatEnumValues(enumValues))
		parts = append(parts, constraint)
	}

	return strings.Join(parts, " ")
}

func (sam *SmartAutoMigrator) formatEnumValues(values []string) string {
	quoted := make([]string, len(values))
	for i, v := range values {
		quoted[i] = "'" + v + "'"
	}
	return strings.Join(quoted, ", ")
}

// getFlatFields returns all fields including those from embedded structs
func (sam *SmartAutoMigrator) getFlatFields(modelType reflect.Type) []reflect.StructField {
	var fields []reflect.StructField

	for i := 0; i < modelType.NumField(); i++ {
		field := modelType.Field(i)

		// If it's an embedded (anonymous) struct, recurse into it
		if field.Anonymous && field.Type.Kind() == reflect.Struct {
			fields = append(fields, sam.getFlatFields(field.Type)...)
			continue
		}

		// Skip bun.BaseModel (the bun internal marker struct)
		if field.Type.Name() == "BaseModel" {
			continue
		}

		fields = append(fields, field)
	}

	return fields
}
