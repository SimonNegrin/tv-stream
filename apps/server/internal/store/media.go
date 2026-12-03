package store

import (
	"database/sql"
	"errors"

	idgen "tvstream/internal/id"
	"tvstream/internal/textutil"
)

const mediaColumns = `
	m.id, m.kind, m.series_id, m.season, m.episode, m.title, m.sort_title,
	m.year, m.tmdb_id, m.overview, m.poster_path, m.backdrop_path, m.still_path,
	m.rating, m.runtime_ms, m.path, m.size_bytes, m.mtime, m.duration_ms,
	m.video_codec, m.width, m.height, m.audio_tracks, m.subtitle_tracks,
	m.match_status, m.added_at, m.updated_at`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanMedia(sc rowScanner) (*Media, error) {
	var (
		m          Media
		seriesID   sql.NullString
		season     sql.NullInt64
		episode    sql.NullInt64
		sortTitle  sql.NullString
		year       sql.NullInt64
		tmdbID     sql.NullInt64
		overview   sql.NullString
		poster     sql.NullString
		backdrop   sql.NullString
		still      sql.NullString
		rating     sql.NullFloat64
		runtimeMS  sql.NullInt64
		durationMS sql.NullInt64
		videoCodec sql.NullString
		width      sql.NullInt64
		height     sql.NullInt64
		audio      sql.NullString
		subs       sql.NullString
	)

	err := sc.Scan(
		&m.ID, &m.Kind, &seriesID, &season, &episode, &m.Title, &sortTitle,
		&year, &tmdbID, &overview, &poster, &backdrop, &still, &rating,
		&runtimeMS, &m.Path, &m.SizeBytes, &m.Mtime, &durationMS, &videoCodec,
		&width, &height, &audio, &subs, &m.MatchStatus,
		&m.AddedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	m.SeriesID = stringPtr(seriesID)
	m.Season = intPtr(season)
	m.Episode = intPtr(episode)
	m.SortTitle = sortTitle.String
	m.Year = intPtr(year)
	m.TMDBID = intPtr(tmdbID)
	m.Overview = overview.String
	m.PosterPath = poster.String
	m.BackdropPath = backdrop.String
	m.StillPath = still.String
	m.Rating = floatPtr(rating)
	m.RuntimeMS = i64Ptr(runtimeMS)
	m.DurationMS = i64Ptr(durationMS)
	m.VideoCodec = videoCodec.String
	m.Width = intPtr(width)
	m.Height = intPtr(height)
	m.AudioTracksJSON = orEmptyJSON(audio.String)
	m.SubtitleTracksJSON = orEmptyJSON(subs.String)
	return &m, nil
}

func stringPtr(n sql.NullString) *string {
	if !n.Valid {
		return nil
	}
	v := n.String
	return &v
}

func intPtr(n sql.NullInt64) *int {
	if !n.Valid {
		return nil
	}
	v := int(n.Int64)
	return &v
}

func i64Ptr(n sql.NullInt64) *int64 {
	if !n.Valid {
		return nil
	}
	v := n.Int64
	return &v
}

func floatPtr(n sql.NullFloat64) *float64 {
	if !n.Valid {
		return nil
	}
	v := n.Float64
	return &v
}

func anyPtr[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}

func orEmptyJSON(s string) string {
	if s == "" {
		return "[]"
	}
	return s
}

func (s *Store) GetMedia(id string) (*Media, error) {
	row := s.db.QueryRow(`SELECT `+mediaColumns+` FROM media m WHERE m.id = ?`, id)
	m, err := scanMedia(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if progress, err := s.GetProgress(id); err == nil {
		m.Progress = progress
	}
	return m, nil
}

func (s *Store) GetProgress(mediaID string) (*Progress, error) {
	var (
		p       Progress
		watched int
	)
	err := s.db.QueryRow(
		`SELECT position_ms, duration_ms, watched, updated_at FROM progress WHERE media_id = ?`,
		mediaID,
	).Scan(&p.PositionMS, &p.DurationMS, &watched, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.Watched = watched != 0
	return &p, nil
}

func (s *Store) SetProgress(mediaID string, positionMS, durationMS int64) error {
	watched := 0
	if durationMS > 0 && positionMS*100/durationMS >= 95 {
		watched = 1
	}
	_, err := s.db.Exec(`
		INSERT INTO progress (media_id, position_ms, duration_ms, watched, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(media_id) DO UPDATE SET
			position_ms = excluded.position_ms,
			duration_ms = excluded.duration_ms,
			watched = excluded.watched,
			updated_at = excluded.updated_at`,
		mediaID, positionMS, durationMS, watched, now(),
	)
	return err
}

func (s *Store) MediaStates() (map[string]MediaState, error) {
	rows, err := s.db.Query(`SELECT id, path, kind, size_bytes, mtime, tmdb_id, match_status FROM media`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	states := make(map[string]MediaState)
	for rows.Next() {
		var (
			st     MediaState
			tmdbID sql.NullInt64
		)
		if err := rows.Scan(&st.ID, &st.Path, &st.Kind, &st.SizeBytes, &st.Mtime, &tmdbID, &st.MatchStatus); err != nil {
			return nil, err
		}
		st.TMDBID = intPtr(tmdbID)
		states[st.Path] = st
	}
	return states, rows.Err()
}

// UpsertMedia inserta o actualiza un medio respetando los metadatos manuales.
func (s *Store) UpsertMedia(m *Media) error {
	_, err := s.db.Exec(`
		INSERT INTO media (
			id, kind, series_id, season, episode, title, sort_title, year, tmdb_id,
			overview, poster_path, backdrop_path, still_path, rating, runtime_ms,
			path, size_bytes, mtime, duration_ms, video_codec, width, height,
			audio_tracks, subtitle_tracks, match_status, added_at, updated_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(path) DO UPDATE SET
			kind = excluded.kind,
			series_id = excluded.series_id,
			season = excluded.season,
			episode = excluded.episode,
			title = CASE
				WHEN media.match_status = 'manual' THEN media.title
				WHEN media.tmdb_id IS NOT NULL AND excluded.tmdb_id IS NULL THEN media.title
				ELSE excluded.title END,
			sort_title = CASE
				WHEN media.match_status = 'manual' THEN media.sort_title
				WHEN media.tmdb_id IS NOT NULL AND excluded.tmdb_id IS NULL THEN media.sort_title
				ELSE excluded.sort_title END,
			year = CASE
				WHEN media.match_status = 'manual' THEN media.year
				WHEN media.tmdb_id IS NOT NULL AND excluded.tmdb_id IS NULL THEN media.year
				ELSE excluded.year END,
			size_bytes = excluded.size_bytes,
			mtime = excluded.mtime,
			duration_ms = excluded.duration_ms,
			video_codec = excluded.video_codec,
			width = excluded.width,
			height = excluded.height,
			audio_tracks = excluded.audio_tracks,
			subtitle_tracks = excluded.subtitle_tracks,
			match_status = CASE
				WHEN media.match_status = 'manual' THEN 'manual'
				WHEN media.match_status = 'review' AND excluded.match_status = 'auto' THEN 'review'
				ELSE excluded.match_status END,
			updated_at = excluded.updated_at`,
		m.ID, m.Kind, anyPtr(m.SeriesID), anyPtr(m.Season), anyPtr(m.Episode),
		m.Title, m.SortTitle, anyPtr(m.Year), anyPtr(m.TMDBID), m.Overview,
		m.PosterPath, m.BackdropPath, m.StillPath, anyPtr(m.Rating), anyPtr(m.RuntimeMS),
		m.Path, m.SizeBytes, m.Mtime, anyPtr(m.DurationMS), m.VideoCodec,
		anyPtr(m.Width), anyPtr(m.Height), m.AudioTracksJSON, m.SubtitleTracksJSON,
		m.MatchStatus, m.AddedAt, m.UpdatedAt,
	)
	return err
}

// GetMediaByPath devuelve el medio ya indexado para una ruta, si existe.
func (s *Store) GetMediaByPath(path string) (*Media, error) {
	row := s.db.QueryRow(`SELECT `+mediaColumns+` FROM media m WHERE m.path = ?`, path)
	m, err := scanMedia(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return m, nil
}

// UpdateMediaMetadata aplica metadatos TMDB. Con force=false respeta los
// medios corregidos manualmente; con force=true los sobrescribe y los marca
// como manuales.
func (s *Store) UpdateMediaMetadata(m *Media, force bool) error {
	forceValue := 0
	if force {
		forceValue = 1
	}
	_, err := s.db.Exec(`
		UPDATE media SET
			title = ?, sort_title = ?, year = ?, tmdb_id = ?, overview = ?,
			poster_path = ?, backdrop_path = ?, still_path = ?, rating = ?,
			runtime_ms = ?, match_status = ?, updated_at = ?
		WHERE id = ? AND (? = 1 OR match_status != 'manual')`,
		m.Title, m.SortTitle, anyPtr(m.Year), anyPtr(m.TMDBID), m.Overview,
		m.PosterPath, m.BackdropPath, m.StillPath, anyPtr(m.Rating),
		anyPtr(m.RuntimeMS), m.MatchStatus, now(), m.ID, forceValue,
	)
	return err
}

// MarkMissingExcept marca como missing los medios que ya no existen en disco.
func (s *Store) MarkMissingExcept(seen map[string]bool) (int, error) {
	rows, err := s.db.Query(`SELECT id, path FROM media WHERE match_status != 'missing'`)
	if err != nil {
		return 0, err
	}

	var missing []string
	for rows.Next() {
		var id, path string
		if err := rows.Scan(&id, &path); err != nil {
			rows.Close()
			return 0, err
		}
		if !seen[path] {
			missing = append(missing, id)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	rows.Close()

	for _, id := range missing {
		if _, err := s.db.Exec(
			`UPDATE media SET match_status = 'missing', updated_at = ? WHERE id = ?`,
			now(), id,
		); err != nil {
			return 0, err
		}
	}
	return len(missing), nil
}

func (s *Store) ListMovies(q string, limit, offset int) ([]*Media, int, error) {
	where := `m.kind = 'movie' AND m.match_status != 'missing'`
	args := []any{}
	if q != "" {
		where += ` AND m.title LIKE ?`
		args = append(args, "%"+q+"%")
	}

	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM media m WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, limit, offset)
	rows, err := s.db.Query(
		`SELECT `+mediaColumns+` FROM media m WHERE `+where+
			` ORDER BY COALESCE(m.year, 0) DESC, m.title COLLATE NOCASE LIMIT ? OFFSET ?`,
		args...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items, err := scanMediaRows(rows)
	return items, total, err
}

func (s *Store) Recent(limit int) ([]*Media, error) {
	rows, err := s.db.Query(
		`SELECT `+mediaColumns+` FROM media m
		 WHERE m.match_status != 'missing'
		 ORDER BY m.added_at DESC LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanMediaRows(rows)
}

type ContinueItem struct {
	Media      *Media
	PositionMS int64
	DurationMS int64
}

func (s *Store) Continue(limit int) ([]ContinueItem, error) {
	rows, err := s.db.Query(
		`SELECT `+mediaColumns+`, p.position_ms, p.duration_ms
		 FROM media m JOIN progress p ON p.media_id = m.id
		 WHERE p.watched = 0 AND p.position_ms > 0 AND m.match_status != 'missing'
		 ORDER BY p.updated_at DESC LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []ContinueItem
	for rows.Next() {
		var (
			m          Media
			seriesID   sql.NullString
			season     sql.NullInt64
			episode    sql.NullInt64
			sortTitle  sql.NullString
			year       sql.NullInt64
			tmdbID     sql.NullInt64
			overview   sql.NullString
			poster     sql.NullString
			backdrop   sql.NullString
			still      sql.NullString
			rating     sql.NullFloat64
			runtimeMS  sql.NullInt64
			durationMS sql.NullInt64
			videoCodec sql.NullString
			width      sql.NullInt64
			height     sql.NullInt64
			audio      sql.NullString
			subs       sql.NullString
			positionMS int64
			progressMS int64
		)
		if err := rows.Scan(
			&m.ID, &m.Kind, &seriesID, &season, &episode, &m.Title, &sortTitle,
			&year, &tmdbID, &overview, &poster, &backdrop, &still, &rating,
			&runtimeMS, &m.Path, &m.SizeBytes, &m.Mtime, &durationMS, &videoCodec,
			&width, &height, &audio, &subs, &m.MatchStatus,
			&m.AddedAt, &m.UpdatedAt, &positionMS, &progressMS,
		); err != nil {
			return nil, err
		}
		m.SeriesID = stringPtr(seriesID)
		m.Season = intPtr(season)
		m.Episode = intPtr(episode)
		m.SortTitle = sortTitle.String
		m.Year = intPtr(year)
		m.TMDBID = intPtr(tmdbID)
		m.Overview = overview.String
		m.PosterPath = poster.String
		m.BackdropPath = backdrop.String
		m.StillPath = still.String
		m.Rating = floatPtr(rating)
		m.RuntimeMS = i64Ptr(runtimeMS)
		m.DurationMS = i64Ptr(durationMS)
		m.VideoCodec = videoCodec.String
		m.Width = intPtr(width)
		m.Height = intPtr(height)
		m.AudioTracksJSON = orEmptyJSON(audio.String)
		m.SubtitleTracksJSON = orEmptyJSON(subs.String)

		items = append(items, ContinueItem{
			Media:      &m,
			PositionMS: positionMS,
			DurationMS: progressMS,
		})
	}
	return items, rows.Err()
}

func (s *Store) PatchMedia(mediaID string, title *string, year *int, tmdbID *int) error {
	var sortTitle *string
	if title != nil {
		st := textutil.SortTitle(*title)
		sortTitle = &st
	}
	res, err := s.db.Exec(`
		UPDATE media SET
			title = COALESCE(?, title),
			sort_title = COALESCE(?, sort_title),
			year = COALESCE(?, year),
			tmdb_id = COALESCE(?, tmdb_id),
			match_status = 'manual',
			updated_at = ?
		WHERE id = ?`,
		anyPtr(title), anyPtr(sortTitle), anyPtr(year), anyPtr(tmdbID), now(), mediaID,
	)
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

func scanMediaRows(rows *sql.Rows) ([]*Media, error) {
	items := make([]*Media, 0)
	for rows.Next() {
		m, err := scanMedia(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

// NewMedia construye un Media vacío con identidad y fechas.
func NewMedia(kind, path string) *Media {
	ts := now()
	return &Media{
		ID:                 idgen.New(),
		Kind:               kind,
		Path:               path,
		MatchStatus:        "auto",
		AudioTracksJSON:    "[]",
		SubtitleTracksJSON: "[]",
		AddedAt:            ts,
		UpdatedAt:          ts,
	}
}
