// Package store persists content records in SQLite.
//
// One table per content type, one column per field, so the database stays
// readable with any SQLite tool. Tables and columns are created and added on
// open from the schema; columns are never dropped automatically.
package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/base32"
	"fmt"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"

	"github.com/tristanlawrenceguy/sameway/internal/schema"
)

// Record is one stored item of a content type.
type Record struct {
	ID        string         `json:"id"`
	Type      string         `json:"type"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	Fields    map[string]any `json:"fields"`
}

// Store is an open database bound to a schema set.
type Store struct {
	db    *sql.DB
	types *schema.Set
	// AfterWrite is told about every record written or deleted, with the
	// record as it now is, or nil when it is gone. The content mirror hangs
	// here, so the files are never a step behind the database.
	AfterWrite func(typeName, id string, rec *Record)
	// Local names the types whose records stay on this computer when the
	// workspace is hosted in more than one place: chats, questions,
	// programs to run. Everything else is kept the same; see state.go.
	Local map[string]bool
	// LocalRecord keeps single records of a shared type here too: the log
	// entries that say what was said to the assistant, for one.
	LocalRecord func(typeName string, fields map[string]any) bool
	// OnSchema makes this workspace's content type what the other
	// computers have: added, changed or deleted; see schema_state.go.
	OnSchema func(sc *Schema) error
	// OnSetting takes a setting another computer changed, for the few
	// that are the person's; see setting_state.go.
	OnSetting func(key, value string)
	// AfterSync is told about a record written because of what another
	// computer sent, after AfterWrite: news from someone else.
	AfterSync func(typeName, id string, rec *Record)
	// Clock is the time it is for the person: the app's, set at open, so
	// a record is stamped made when the app says it is, and "tomorrow"
	// and a repeat's next day are theirs. Nil is this computer's clock.
	Clock func() time.Time

	origin string
	clock  hlc
	// kept is what other packages keep for this store; see keep.go.
	kept    map[any]any
	keeping sync.Mutex
}

// Open opens (or creates) the database at path and migrates it to match types.
// Use ":memory:" for tests.
func Open(path string, types *schema.Set) (*Store, error) {
	dsn := path
	if path != ":memory:" {
		dsn = "file:" + path + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db, types: types}
	if err := s.Migrate(); err != nil {
		db.Close()
		return nil, err
	}
	if err := s.migrateState(); err != nil {
		db.Close()
		return nil, err
	}
	s.migrateClash()
	s.originHere(path) // origin_here.go
	return s, nil
}

// Now is the time it is for the person (Clock), in the zone their days
// are in: what has the store and no clock of its own reads it here.
func (s *Store) Now() time.Time {
	if s.Clock == nil {
		return time.Now() // wall clock: the clock when none is given
	}
	return s.Clock()
}

// Close releases the database, and lets go of what was kept for it.
func (s *Store) Close() error {
	s.letGo()
	return s.db.Close()
}

// Backup writes a whole, consistent copy of the database to path, while
// this one stays open: how a workspace is copied.
func (s *Store) Backup(path string) error {
	_, err := s.db.Exec("VACUUM INTO ?", path)
	return err
}

// Types returns the schema set this store was opened with.
func (s *Store) Types() *schema.Set { return s.types }

// Migrate makes every table match the schema: a new type gets its table, a
// new field its column. Open runs it, and so does adding a field or a type
// while the workspace is running.
func (s *Store) Migrate() error {
	for _, t := range s.types.Types {
		cols := []string{"id TEXT PRIMARY KEY", "created_at TEXT NOT NULL", "updated_at TEXT NOT NULL"}
		for _, f := range t.Fields {
			cols = append(cols, quote(f.Name)+" "+columnType(f))
		}
		stmt := fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (%s)", quote(t.Name), strings.Join(cols, ", "))
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("create table %s: %w", t.Name, err)
		}
		existing, err := s.columns(t.Name)
		if err != nil {
			return err
		}
		for _, f := range t.Fields {
			if existing[f.Name] {
				continue
			}
			alter := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", quote(t.Name), quote(f.Name), columnType(f))
			if _, err := s.db.Exec(alter); err != nil {
				return fmt.Errorf("add column %s.%s: %w", t.Name, f.Name, err)
			}
		}
	}
	return nil
}

func (s *Store) columns(table string) (map[string]bool, error) {
	rows, err := s.db.Query(fmt.Sprintf("PRAGMA table_info(%s)", quote(table)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return nil, err
		}
		out[name] = true
	}
	return out, rows.Err()
}

func columnType(f schema.Field) string {
	switch f.Type {
	case "int", "bool":
		return "INTEGER"
	case "float":
		return "REAL"
	default:
		return "TEXT"
	}
}

// quote wraps an identifier in double quotes. Names are already validated by
// the schema package, so this only guards against SQL keywords.
func quote(ident string) string {
	return `"` + strings.ReplaceAll(ident, `"`, `""`) + `"`
}

// DB returns the underlying *sql.DB for test access only; do not use in
// production code.
func (s *Store) DB() *sql.DB { return s.db }

// NewID returns a 16 character, URL safe, lowercase random id.
func NewID() string {
	var b [10]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b[:]))
}

// Meta is a note this computer keeps about its copy of the workspace, not
// shared: what it has already told its owner, for one.
func (s *Store) Meta(key string) string {
	var v string
	s.db.QueryRow(`SELECT value FROM _meta WHERE key = ?`, key).Scan(&v)
	return v
}

// SetMeta keeps a note; see Meta.
func (s *Store) SetMeta(key, value string) {
	s.db.Exec(`INSERT OR REPLACE INTO _meta (key, value) VALUES (?, ?)`, key, value)
}

// synced tells AfterSync of each record an exchange wrote, once all of it
// is written, so a record that points at another arrived with it finds it.
func (s *Store) synced(touched map[[2]string]bool) {
	if s.AfterSync == nil {
		return
	}
	for k := range touched {
		if rec, err := s.Get(k[0], k[1]); err == nil {
			s.AfterSync(k[0], k[1], rec)
		}
	}
}
