package parser

import (
	"database/sql"

	"github.com/joshsziegler/squirrel/name"
)

// GeneratedKind says whether a column is generated (computed from an expression) and, if so, how
// SQLite stores it.
// SQLite Docs: https://www.sqlite.org/gencol.html
type GeneratedKind int

const (
	NotGenerated GeneratedKind = iota // An ordinary column.
	Virtual                           // Computed when read. SQLite's default if neither keyword is given.
	Stored                            // Computed when the row is written, and saved to disk.
)

// String returns the SQL keyword for this kind, or "" for an ordinary column.
func (g GeneratedKind) String() string {
	switch g {
	case Virtual:
		return "VIRTUAL"
	case Stored:
		return "STORED"
	default:
		return ""
	}
}

type Column struct {
	sqlName             string
	goName              string
	Type                Datatype
	PrimaryKey          bool // True if this column is the one and only primary key (typically defined inline with the column).
	CompositePrimaryKey bool // True if this column is part of a composite primary key.
	autoIncrement       bool // AutoIncrement is true if the this column explicitly specified AUTOINCREMENT. Use AutoIncrement()!
	Nullable            bool
	Comment             string // Comment at the end of this column definition if provided.

	// Default which can be a constant or expression and is type-dependent.
	// TODO: Handle expressions
	DefaultString sql.NullString
	DefaultInt    sql.NullInt64
	DefaultFloat  sql.NullFloat64
	DefaultBool   sql.NullBool

	// Generated is set for a generated column, which the DB computes and which must never be
	// written by INSERT or UPDATE.
	Generated GeneratedKind
	// GeneratedExpr is the generating expression as a space-normalized token string (best-effort,
	// see parseParenExpr), or "" for an ordinary column.
	GeneratedExpr string
}

func (t *Column) GoName() string  { return t.goName }
func (t *Column) SQLName() string { return t.sqlName }
func (t *Column) SetSQLName(s string) {
	t.sqlName = s
	t.goName = name.ToGo(s)
}

// GetGoType returns this column's Go equivalent.
func (t *Column) GetGoType() string {
	return t.Type.ToGo(t.Nullable)
}

// IsGenerated returns true if this is a generated (STORED or VIRTUAL) column.
func (c *Column) IsGenerated() bool {
	return c.Generated != NotGenerated
}

// AutoIncrement is true if the column explicitly defined or SQLite's deems it to be a row_id alias.
//
// My understanding of the docs is that any column that is both a PK and type INTEGER will be auto-
// incremented, regardless of whether it specifies "AUTOINCREMENT". The keyword only affects how the
// ID is chosen.
//
// SQLite Docs (https://www.sqlite.org/autoinc.html):
//
//  1. The AUTOINCREMENT keyword imposes extra CPU, memory, disk space, and disk I/O overhead and
//     should be avoided if not strictly needed. It is usually not needed.
//  2. In SQLite, a column with type INTEGER PRIMARY KEY is an alias for the ROWID (except in
//     WITHOUT ROWID tables) which is always a 64-bit signed integer.
//  3. On an INSERT, if the ROWID or INTEGER PRIMARY KEY column is not explicitly given a value,
//     then it will be filled automatically with an unused integer, usually one more than the
//     largest ROWID currently in use. This is true regardless of whether or not the AUTOINCREMENT
//     keyword is used.
//  4. If the AUTOINCREMENT keyword appears after INTEGER PRIMARY KEY, that changes the automatic
//     ROWID assignment algorithm to prevent the reuse of ROWIDs over the lifetime of the database
//     In other words, the purpose of AUTOINCREMENT is to prevent the reuse of ROWIDs from
//     previously deleted rows.
func (c *Column) AutoIncrement() bool {
	return c.PrimaryKey && c.Type == INT
}
