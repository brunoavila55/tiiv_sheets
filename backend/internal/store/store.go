// Package store persiste as conversões no PostgreSQL.
package store

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/brunoavila55/tiiv_sheets/backend/internal/convert"
	"github.com/brunoavila55/tiiv_sheets/backend/internal/naming"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

var ErrNotFound = errors.New("não encontrado")
var ErrNameTaken = errors.New("já existe um arquivo com esse nome")

type Store struct{ db *pgxpool.Pool }

type Conversion struct {
	ID            int64             `json:"id"`
	Kind          string            `json:"kind"`
	FileName      string            `json:"file_name"`
	SourceName    string            `json:"source_name"`
	ReferenceDate string            `json:"reference_date"`
	ExtraField    string            `json:"extra_field"`
	RowCount      int               `json:"row_count"`
	Skipped       []convert.Skipped `json:"skipped"`
	CSV           string            `json:"-"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
}

func Open(ctx context.Context, url string) (*Store, error) {
	var db *pgxpool.Pool
	var err error
	for i := 0; i < 30; i++ { // espera o Postgres subir
		db, err = pgxpool.New(ctx, url)
		if err == nil {
			if err = db.Ping(ctx); err == nil {
				break
			}
			db.Close()
		}
		time.Sleep(time.Second)
	}
	if err != nil {
		return nil, fmt.Errorf("conectar ao banco: %w", err)
	}
	s := &Store{db: db}
	return s, s.migrate(ctx)
}

func (s *Store) Close() { s.db.Close() }

func (s *Store) Ping(ctx context.Context) error { return s.db.Ping(ctx) }

func (s *Store) migrate(ctx context.Context) error {
	if _, err := s.db.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (name TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, e := range entries {
		var exists bool
		if err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE name=$1)`, e.Name()).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}
		sqlBytes, _ := migrationsFS.ReadFile("migrations/" + e.Name())
		tx, err := s.db.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
			tx.Rollback(ctx)
			return fmt.Errorf("migration %s: %w", e.Name(), err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations(name) VALUES($1)`, e.Name()); err != nil {
			tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

func isUnique(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505"
}

// Create grava uma conversão escolhendo o primeiro nome livre (base, base_2, base_3…).
func (s *Store) Create(ctx context.Context, c *Conversion, base string) error {
	c.Skipped = nonNil(c.Skipped)
	skipped, _ := json.Marshal(c.Skipped)
	for n := 1; n < 1000; n++ {
		c.FileName = naming.WithSuffix(base, n)
		err := s.db.QueryRow(ctx, `
			INSERT INTO conversions (kind, file_name, source_name, reference_date, extra_field, row_count, skipped, csv_content)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
			RETURNING id, created_at, updated_at`,
			c.Kind, c.FileName, c.SourceName, c.ReferenceDate, c.ExtraField, c.RowCount, skipped, c.CSV,
		).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
		if err == nil {
			return nil
		}
		if !isUnique(err) {
			return err
		}
	}
	return errors.New("não foi possível gerar um nome único")
}

func nonNil(s []convert.Skipped) []convert.Skipped {
	if s == nil {
		return []convert.Skipped{}
	}
	return s
}

const cols = `id, kind, file_name, source_name, to_char(reference_date,'YYYY-MM-DD'), extra_field, row_count, skipped, created_at, updated_at`

func scan(row pgx.Row, c *Conversion, withCSV bool) error {
	var skipped []byte
	dest := []any{&c.ID, &c.Kind, &c.FileName, &c.SourceName, &c.ReferenceDate, &c.ExtraField, &c.RowCount, &skipped, &c.CreatedAt, &c.UpdatedAt}
	if withCSV {
		dest = append(dest, &c.CSV)
	}
	if err := row.Scan(dest...); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	_ = json.Unmarshal(skipped, &c.Skipped)
	c.Skipped = nonNil(c.Skipped)
	return nil
}

func (s *Store) List(ctx context.Context, q, kind string) ([]Conversion, error) {
	sql := `SELECT ` + cols + ` FROM conversions WHERE 1=1`
	args := []any{}
	if q = strings.TrimSpace(q); q != "" {
		args = append(args, "%"+q+"%")
		sql += fmt.Sprintf(` AND (file_name ILIKE $%d OR source_name ILIKE $%d)`, len(args), len(args))
	}
	if kind != "" {
		args = append(args, kind)
		sql += fmt.Sprintf(` AND kind = $%d`, len(args))
	}
	sql += ` ORDER BY created_at DESC LIMIT 500`
	rows, err := s.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Conversion{}
	for rows.Next() {
		var c Conversion
		if err := scan(rows, &c, false); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) Get(ctx context.Context, id int64) (*Conversion, error) {
	var c Conversion
	err := scan(s.db.QueryRow(ctx, `SELECT `+cols+`, csv_content FROM conversions WHERE id=$1`, id), &c, true)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// Update altera nome e/ou conteúdo.
func (s *Store) Update(ctx context.Context, id int64, fileName *string, csv *string, rowCount int) (*Conversion, error) {
	tag, err := s.db.Exec(ctx, `
		UPDATE conversions SET
		  file_name   = COALESCE($2, file_name),
		  csv_content = COALESCE($3, csv_content),
		  row_count   = CASE WHEN $3::text IS NULL THEN row_count ELSE $4 END,
		  updated_at  = now()
		WHERE id=$1`, id, fileName, csv, rowCount)
	if err != nil {
		if isUnique(err) {
			return nil, ErrNameTaken
		}
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return s.Get(ctx, id)
}

func (s *Store) Delete(ctx context.Context, id int64) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM conversions WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
