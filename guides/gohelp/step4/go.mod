module gohelp

go 1.27

// fakeclaude is only imported by tests (the stand-in model server). The program itself uses the standard library only,
// apart from pgx (the PostgreSQL store) and x/text (the MiniLM tokenizer).
require (
	fakeclaude v0.0.0
	github.com/jackc/pgx/v5 v5.13.0
	golang.org/x/text v0.41.0
)

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.3 // indirect
	golang.org/x/sync v0.22.0 // indirect
)

replace fakeclaude => ../fakeclaude
