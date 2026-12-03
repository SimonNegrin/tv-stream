package store

import (
	"database/sql"
	"errors"
	"time"

	idgen "tvstream/internal/id"
)

func (s *Store) CreateDevice(name, kind, tokenHash string) (*Device, error) {
	d := &Device{
		ID:        idgen.New(),
		Name:      name,
		Kind:      kind,
		TokenHash: tokenHash,
		CreatedAt: now(),
	}
	_, err := s.db.Exec(
		`INSERT INTO devices (id, name, kind, token_hash, created_at) VALUES (?, ?, ?, ?, ?)`,
		d.ID, d.Name, d.Kind, d.TokenHash, d.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return d, nil
}

func (s *Store) DeviceByTokenHash(hash string) (*Device, error) {
	var (
		d        Device
		lastSeen sql.NullString
	)
	err := s.db.QueryRow(
		`SELECT id, name, kind, token_hash, created_at, last_seen FROM devices WHERE token_hash = ?`,
		hash,
	).Scan(&d.ID, &d.Name, &d.Kind, &d.TokenHash, &d.CreatedAt, &lastSeen)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	d.LastSeen = stringPtr(lastSeen)
	return &d, nil
}

func (s *Store) TouchDevice(id string) error {
	_, err := s.db.Exec(`UPDATE devices SET last_seen = ? WHERE id = ?`, now(), id)
	return err
}

func (s *Store) ListDevices() ([]*Device, error) {
	rows, err := s.db.Query(
		`SELECT id, name, kind, token_hash, created_at, last_seen FROM devices ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]*Device, 0)
	for rows.Next() {
		var (
			d        Device
			lastSeen sql.NullString
		)
		if err := rows.Scan(&d.ID, &d.Name, &d.Kind, &d.TokenHash, &d.CreatedAt, &lastSeen); err != nil {
			return nil, err
		}
		d.LastSeen = stringPtr(lastSeen)
		items = append(items, &d)
	}
	return items, rows.Err()
}

func (s *Store) DeleteDevice(id string) error {
	res, err := s.db.Exec(`DELETE FROM devices WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) CreatePairingCode(code, clientID string, expiresAt time.Time) error {
	_, err := s.db.Exec(
		`INSERT INTO pairing_codes (code, client_id, expires_at) VALUES (?, ?, ?)`,
		code, clientID, expiresAt.UTC().Format(time.RFC3339),
	)
	return err
}

func (s *Store) ConsumePairingCode(code string) (string, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	var (
		clientID  string
		expiresAt string
		usedAt    sql.NullString
	)
	err = tx.QueryRow(
		`SELECT client_id, expires_at, used_at FROM pairing_codes WHERE code = ?`, code,
	).Scan(&clientID, &expiresAt, &usedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if usedAt.Valid {
		return "", ErrCodeUsed
	}

	expires, err := time.Parse(time.RFC3339, expiresAt)
	if err != nil {
		return "", err
	}
	if time.Now().UTC().After(expires) {
		return "", ErrCodeExpired
	}

	if _, err := tx.Exec(`UPDATE pairing_codes SET used_at = ? WHERE code = ?`, now(), code); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return clientID, nil
}
