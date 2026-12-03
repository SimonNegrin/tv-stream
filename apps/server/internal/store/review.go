package store

import "database/sql"

const reviewQuery = `
	SELECT kind, id, title, year, tmdb_id, match_status, poster_path,
	       series_id, season, episode, updated_at
	FROM (
		SELECT m.kind AS kind, m.id, m.title, m.year, m.tmdb_id, m.match_status,
		       m.poster_path, m.series_id, m.season, m.episode, m.updated_at
		FROM media m
		WHERE m.match_status = 'review'
		UNION ALL
		SELECT 'series' AS kind, s.id, s.title, s.year, s.tmdb_id, s.match_status,
		       s.poster_path, NULL, NULL, NULL, s.updated_at
		FROM series s
		WHERE s.match_status = 'review'
	)`

// Review devuelve los medios y series pendientes de corrección manual.
func (s *Store) Review(limit, offset int) ([]ReviewEntry, int, error) {
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM (` + reviewQuery + `)`).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.Query(
		reviewQuery+` ORDER BY updated_at DESC, title COLLATE NOCASE LIMIT ? OFFSET ?`,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]ReviewEntry, 0)
	for rows.Next() {
		var (
			item     ReviewEntry
			year     sql.NullInt64
			tmdbID   sql.NullInt64
			poster   sql.NullString
			seriesID sql.NullString
			season   sql.NullInt64
			episode  sql.NullInt64
		)
		if err := rows.Scan(
			&item.Kind, &item.ID, &item.Title, &year, &tmdbID, &item.MatchStatus,
			&poster, &seriesID, &season, &episode, &item.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		item.Year = intPtr(year)
		item.TMDBID = intPtr(tmdbID)
		item.PosterPath = poster.String
		item.SeriesID = stringPtr(seriesID)
		item.Season = intPtr(season)
		item.Episode = intPtr(episode)
		items = append(items, item)
	}
	return items, total, rows.Err()
}
