package main

import (
	"database/sql"
	"errors"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type storing struct {
	db *sql.DB
}

func newStoring(dsn string) (*storing, error) {
	db, err := sql.Open("pgx", dsn)

	if err != nil {
		return nil, err
	}

	err = db.Ping()

	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS urls (id BIGSERIAL PRIMARY KEY,short_code VARCHAR(16) UNIQUE NOT NULL,long_url TEXT NOT NULL,created_at TIMESTAMPTZ DEFAULT NOW())`)

	if err != nil {
		return nil, err
	}

	return &storing{db: db}, nil
}

func (s *storing) Save(long_URL string) (string, error) {
	var id int64
	err := s.db.QueryRow(`INSERT INTO urls (long_url, short_code) VALUES ($1, '') RETURNING id`, long_URL).Scan(&id)
	if err != nil {
		return "", err
	}
	code := encodeBase62(id)
	_, err = s.db.Exec(`UPDATE urls SET short_code = $1 WHERE id = $2`, code, id)
	if err != nil {
		return "", err
	}
	return code, nil

}
func (s *storing) Get(short_code string) (string, bool, error) {
	var longURL string
	err := s.db.QueryRow(`SELECT long_url FROM urls WHERE short_code = $1`, short_code).Scan(&longURL)

	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}

	if err != nil {
		return "", false, err
	}

	return longURL, true, nil
}
func (s *storing) Close() error {
	s.db.Close()
	return nil
}
