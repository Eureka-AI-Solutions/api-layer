package migrations

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/dimmig/api/models"
	"github.com/google/uuid"
)

// fieldOf returns the named struct field the migrator would see
func fieldOf(t *testing.T, model any, name string) reflect.StructField {
	t.Helper()
	field, ok := reflect.TypeOf(model).FieldByName(name)
	if !ok {
		t.Fatalf("no field %q on %T", name, model)
	}
	return field
}

func TestGetColumnDefinition(t *testing.T) {
	type sample struct {
		PlainString  string     `bun:"plain_string"`
		WithDefault  string     `bun:"with_default,default:''"`
		NotNullText  string     `bun:"description,notnull"`
		Nullable     *string    `bun:"nullable"`
		Counter      int        `bun:"counter"`
		SignedFlag   int        `bun:"signed_flag,default:-1"`
		Toggle       bool       `bun:"toggle"`
		Identifier   uuid.UUID  `bun:"id,pk"`
		CreatedAt    time.Time  `bun:"created_at,notnull,default:current_timestamp"`
		DeletedAt    *time.Time `bun:"deleted_at"`
		EmailAddress string     `bun:"email"`
	}

	sam := NewSmartAutoMigrator(nil)

	cases := []struct {
		name        string
		field       string
		column      string
		wantContain []string
		wantAbsent  []string
	}{
		{
			name:        "plain string is NOT NULL with no default",
			field:       "PlainString",
			column:      "plain_string",
			wantContain: []string{"plain_string", "VARCHAR(255)", "NOT NULL"},
			wantAbsent:  []string{"DEFAULT"},
		},
		{
			name:        "an explicit empty-string default is emitted",
			field:       "WithDefault",
			column:      "with_default",
			wantContain: []string{"NOT NULL", "DEFAULT ''"},
		},
		{
			name:        "a negative integer default survives parsing",
			field:       "SignedFlag",
			column:      "signed_flag",
			wantContain: []string{"INTEGER", "NOT NULL", "DEFAULT -1"},
		},
		{
			name:        "columns named like prose become TEXT",
			field:       "NotNullText",
			column:      "description",
			wantContain: []string{"TEXT", "NOT NULL"},
		},
		{
			name:       "pointer fields are nullable",
			field:      "Nullable",
			column:     "nullable",
			wantAbsent: []string{"NOT NULL"},
		},
		{
			name:        "non-null integers default to zero so ADD COLUMN succeeds",
			field:       "Counter",
			column:      "counter",
			wantContain: []string{"INTEGER", "NOT NULL", "DEFAULT 0"},
		},
		{
			name:        "booleans default to false",
			field:       "Toggle",
			column:      "toggle",
			wantContain: []string{"BOOLEAN", "DEFAULT false"},
		},
		{
			name:        "the id column generates a uuid",
			field:       "Identifier",
			column:      "id",
			wantContain: []string{"UUID", "DEFAULT uuid_generate_v4()"},
			wantAbsent:  []string{"NOT NULL"}, // the PRIMARY KEY constraint covers it
		},
		{
			name:        "timestamps default to now",
			field:       "CreatedAt",
			column:      "created_at",
			wantContain: []string{"TIMESTAMP", "DEFAULT CURRENT_TIMESTAMP"},
		},
		{
			name:        "email columns are sized for an index",
			field:       "EmailAddress",
			column:      "email",
			wantContain: []string{"VARCHAR(255)"},
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := sam.getColumnDefinition(fieldOf(t, sample{}, tt.field), tt.column, "samples")
			for _, want := range tt.wantContain {
				if !strings.Contains(got, want) {
					t.Errorf("want %q in %q", want, got)
				}
			}
			for _, absent := range tt.wantAbsent {
				if strings.Contains(got, absent) {
					t.Errorf("did not want %q in %q", absent, got)
				}
			}
		})
	}
}

// ADD COLUMN ... NOT NULL without a DEFAULT fails once the table has rows, list late-added fields here
func TestLateAddedColumnsCarryDefaults(t *testing.T) {
	sam := NewSmartAutoMigrator(nil)

	lateAdded := []struct {
		model  any
		table  string
		field  string
		column string
	}{
		{models.SourceCitation{}, "source_citations", "ChunkID", "chunk_id"},
		{models.SourceCitation{}, "source_citations", "StartChar", "start_char"},
		{models.SourceCitation{}, "source_citations", "EndChar", "end_char"},
		{models.SourceCitation{}, "source_citations", "Page", "page"},
		{models.SourceCitation{}, "source_citations", "SectionPath", "section_path"},
		{models.Message{}, "messages", "RetrievalFocus", "retrieval_focus"},
		{models.Message{}, "messages", "AnswerStyle", "answer_style"},
		{models.Message{}, "messages", "RetrievalSettings", "retrieval_settings"},
		{models.Message{}, "messages", "Trace", "trace"},
	}

	for _, tt := range lateAdded {
		t.Run(tt.column, func(t *testing.T) {
			def := sam.getColumnDefinition(fieldOf(t, tt.model, tt.field), tt.column, tt.table)
			if strings.Contains(def, "NOT NULL") && !strings.Contains(def, "DEFAULT") {
				t.Errorf(
					"%s.%s would be added as NOT NULL with no DEFAULT, which fails on a "+
						"populated table.\n  generated: %s\n  fix: add `default:...` to the bun tag",
					tt.table, tt.column, def,
				)
			}
		})
	}
}

// unlike ints, bools and timestamps a non-nullable string gets no automatic DEFAULT
func TestNonNullableStringNeedsAnExplicitDefault(t *testing.T) {
	type sample struct {
		Bare       string `bun:"bare"`
		Declared   string `bun:"declared,default:''"`
		BareInt    int    `bun:"bare_int"`
		BareToggle bool   `bun:"bare_toggle"`
	}
	sam := NewSmartAutoMigrator(nil)

	if got := sam.getColumnDefinition(fieldOf(t, sample{}, "Bare"), "bare", "t"); strings.Contains(got, "DEFAULT") {
		t.Errorf("expected no automatic default for a plain string, got %q", got)
	}
	if got := sam.getColumnDefinition(fieldOf(t, sample{}, "Declared"), "declared", "t"); !strings.Contains(got, "DEFAULT ''") {
		t.Errorf("expected the declared default to be used, got %q", got)
	}
	// Ints and bools do get one, which is why only strings bit us.
	if got := sam.getColumnDefinition(fieldOf(t, sample{}, "BareInt"), "bare_int", "t"); !strings.Contains(got, "DEFAULT 0") {
		t.Errorf("expected an automatic zero default for int, got %q", got)
	}
	if got := sam.getColumnDefinition(fieldOf(t, sample{}, "BareToggle"), "bare_toggle", "t"); !strings.Contains(got, "DEFAULT false") {
		t.Errorf("expected an automatic false default for bool, got %q", got)
	}
}

func TestGetDBTag(t *testing.T) {
	type sample struct {
		Explicit  string `bun:"explicit_name"`
		WithOpts  string `bun:"opts_name,notnull,default:''"`
		Directive string `bun:"type:text"`
		Untagged  string
		Ignored   string `bun:"-"`
	}

	sam := NewSmartAutoMigrator(nil)

	cases := []struct{ field, want string }{
		{"Explicit", "explicit_name"},
		{"WithOpts", "opts_name"},
		// a bare directive like "type:text" is not a column name
		{"Directive", ""},
		{"Ignored", ""},
	}

	for _, tt := range cases {
		t.Run(tt.field, func(t *testing.T) {
			if got := sam.getDBTag(fieldOf(t, sample{}, tt.field)); got != tt.want {
				t.Errorf("want %q, got %q", tt.want, got)
			}
		})
	}
}

func TestGetFlatFieldsIncludesEmbeddedBase(t *testing.T) {
	// every model embeds models.Base, created_at and updated_at come from it
	sam := NewSmartAutoMigrator(nil)
	columns := map[string]bool{}
	for _, f := range sam.getFlatFields(reflect.TypeOf(models.Document{})) {
		columns[sam.getDBTag(f)] = true
	}

	for _, want := range []string{"created_at", "updated_at", "deleted_at", "user_id", "status"} {
		if !columns[want] {
			t.Errorf("expected column %q among %v", want, columns)
		}
	}
}

func TestToSnakeCase(t *testing.T) {
	sam := NewSmartAutoMigrator(nil)
	cases := []struct{ in, want string }{
		{"SourceCitation", "source_citation"},
		{"Document", "document"},
		{"DocumentContent", "document_content"},
		{"ID", "id"},
	}
	for _, tt := range cases {
		t.Run(tt.in, func(t *testing.T) {
			if got := sam.toSnakeCase(tt.in); got != tt.want {
				t.Errorf("want %q, got %q", tt.want, got)
			}
		})
	}
}
