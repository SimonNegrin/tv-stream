package store

import (
	"database/sql"
	"errors"

	idgen "tvstream/internal/id"
	"tvstream/internal/textutil"
)

const seriesColumns = `
	s.id, s.tmdb_id, s.title, s.sort_title, s.year, s.overview,
	s.poster_path, s.backdrop_path, s.rating, s.added_at, s.updated_at`

func scanSeries(sc rowScanner, withCount bool) (*Series, error) {
	var (
		s         Series
		tmdbID    sql.NullInt64
		sortTitle sql.NullString
		year      sql.NullInt64
		overview  sql.NullString
		poster    sql.NullString
		backdrop  sql.NullString
		rating    sql.NullFloat64
		count     int
	)

	dest := []any{
		&s.ID, &tmdbID, &s.Title, &sortTitle, &year, &overview,
		&poster, &backdrop, &rating, &s.AddedAt, &s.UpdatedAt,
	}
	if withCount {
		dest = append(dest, &count)
	}
	if err := sc.Scan(dest...); err != nil {
		return nil, err
	}

	s.TMDBID = intPtr(tmdbID)
	s.SortTitle = sortTitle.String
	s.Year = intPtr(year)
	s.Overview = overview.String
	s.PosterPath = poster.String
	s.BackdropPath = backdrop.String
	s.Rating = floatPtr(rating)
	s.EpisodeCount = count
	return &s, nil
}

func (s *Store) FindOrCreateSeries(title string, year *int) (string, error) {
	var id string
	err := s.db.QueryRow(
		`SELECT id FROM series WHERE title = ? AND COALESCE(year, 0) = COALESCE(?, 0)`,
		title, anyPtr(year),
	).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}

	id = idgen.New()
	ts := now()
	_, err = s.db.Exec(
		`INSERT INTO series (id, title, sort_title, year, added_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		id, title, textutil.SortTitle(title), anyPtr(year), ts, ts,
	)
	if err != nil {
		return "", err
	}
	return id, nil
}

func (s *Store) ListSeries(q string, limit, offset int) ([]*Series, int, error) {
	where := `1 = 1`
	args := []any{}
	if q != "" {
		where += ` AND s.title LIKE ?`
		args = append(args, "%"+q+"%")
	}

	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM series s WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, limit, offset)
	rows, err := s.db.Query(`
		SELECT `+seriesColumns+`, COUNT(m.id)
		FROM series s
		LEFT JOIN media m ON m.series_id = s.id AND m.match_status != 'missing'
		WHERE `+where+`
		GROUP BY s.id
		ORDER BY s.sort_title COLLATE NOCASE
		LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]*Series, 0)
	for rows.Next() {
		series, err := scanSeries(rows, true)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, series)
	}
	return items, total, rows.Err()
}

func (s *Store) GetSeries(id string) (*Series, []*Media, error) {
	row := s.db.QueryRow(`
		SELECT `+seriesColumns+`,
			(SELECT COUNT(*) FROM media m WHERE m.series_id = s.id AND m.match_status != 'missing')
		FROM series s WHERE s.id = ?`, id)

	series, err := scanSeries(row, true)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, ErrNotFound
	}
	if err != nil {
		return nil, nil, err
	}

	rows, err := s.db.Query(
		`SELECT `+mediaColumns+` FROM media m
		 WHERE m.series_id = ? AND m.match_status != 'missing'
		 ORDER BY m.season, m.episode`, id,
	)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	episodes, err := scanMediaRows(rows)
	if err != nil {
		return nil, nil, err
	}
	return series, episodes, nil
}
