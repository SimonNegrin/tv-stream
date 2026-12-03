package store

import (
	"database/sql"
	"errors"
	"time"
)

// GetTMDB devuelve una respuesta cacheada de TMDB y su fecha de caducidad.
// Las respuestas caducadas se devuelven igualmente para poder usarlas como
// respaldo cuando la API no está disponible.
func (s *Store) GetTMDB(key string) (payload []byte, expiresAt time.Time, ok bool, err error) {
	var (
		body   []byte
		expiry string
	)
	err = s.db.QueryRow(
		`SELECT payload, expires_at FROM tmdb_cache WHERE key = ?`, key,
	).Scan(&body, &expiry)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, time.Time{}, false, nil
	}
	if err != nil {
		return nil, time.Time{}, false, err
	}
	parsed, parseErr := time.Parse(time.RFC3339, expiry)
	if parseErr != nil {
		parsed = time.Time{}
	}
	return body, parsed, true, nil
}

func (s *Store) PutTMDB(key, kind string, payload []byte, expiresAt time.Time) error {
	_, err := s.db.Exec(`
		INSERT INTO tmdb_cache (key, kind, payload, fetched_at, expires_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET
			kind = excluded.kind,
			payload = excluded.payload,
			fetched_at = excluded.fetched_at,
			expires_at = excluded.expires_at`,
		key, kind, payload, now(), expiresAt.UTC().Format(time.RFC3339),
	)
	return err
}

// PurgeExpiredTMDB elimina respuestas antiguas. Se puede llamar de forma
// oportunista después de un escaneo.
func (s *Store) PurgeExpiredTMDB(before time.Time) (int64, error) {
	res, err := s.db.Exec(
		`DELETE FROM tmdb_cache WHERE expires_at < ?`,
		before.UTC().Format(time.RFC3339),
	)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
