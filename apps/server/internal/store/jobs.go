package store

import (
	"database/sql"
	"errors"
)

func (s *Store) CreateScanJob(id string) error {
	_, err := s.db.Exec(`INSERT INTO scan_jobs (id, status) VALUES (?, 'queued')`, id)
	return err
}

func (s *Store) StartScanJob(id string) error {
	_, err := s.db.Exec(
		`UPDATE scan_jobs SET status = 'running', started_at = ? WHERE id = ?`, now(), id,
	)
	return err
}

func (s *Store) FinishScanJob(id, status, stats string) error {
	_, err := s.db.Exec(
		`UPDATE scan_jobs SET status = ?, finished_at = ?, stats = ? WHERE id = ?`,
		status, now(), stats, id,
	)
	return err
}

func (s *Store) GetScanJob(id string) (*ScanJob, error) {
	var (
		job        ScanJob
		startedAt  sql.NullString
		finishedAt sql.NullString
		stats      sql.NullString
	)
	err := s.db.QueryRow(
		`SELECT id, status, started_at, finished_at, stats FROM scan_jobs WHERE id = ?`, id,
	).Scan(&job.ID, &job.Status, &startedAt, &finishedAt, &stats)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	job.StartedAt = stringPtr(startedAt)
	job.FinishedAt = stringPtr(finishedAt)
	job.Stats = stats.String
	return &job, nil
}
