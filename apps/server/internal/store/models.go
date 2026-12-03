package store

type Media struct {
	ID                 string
	Kind               string
	SeriesID           *string
	Season             *int
	Episode            *int
	Title              string
	SortTitle          string
	Year               *int
	TMDBID             *int
	Overview           string
	PosterPath         string
	BackdropPath       string
	StillPath          string
	Rating             *float64
	RuntimeMS          *int64
	Path               string
	SizeBytes          int64
	Mtime              int64
	DurationMS         *int64
	VideoCodec         string
	Width              *int
	Height             *int
	AudioTracksJSON    string
	SubtitleTracksJSON string
	MatchStatus        string
	AddedAt            string
	UpdatedAt          string
	Progress           *Progress
}

type Progress struct {
	PositionMS int64
	DurationMS int64
	Watched    bool
	UpdatedAt  string
}

type Series struct {
	ID           string
	TMDBID       *int
	Title        string
	SortTitle    string
	Path         string
	Year         *int
	Overview     string
	PosterPath   string
	BackdropPath string
	Rating       *float64
	MatchStatus  string
	EpisodeCount int
	AddedAt      string
	UpdatedAt    string
}

type Device struct {
	ID        string
	Name      string
	Kind      string
	TokenHash string
	CreatedAt string
	LastSeen  *string
}

type PairingCode struct {
	Code      string
	ClientID  string
	ExpiresAt string
	UsedAt    *string
}

type ScanJob struct {
	ID         string
	Status     string
	StartedAt  *string
	FinishedAt *string
	Stats      string
}

type MediaState struct {
	ID          string
	Path        string
	Kind        string
	SizeBytes   int64
	Mtime       int64
	TMDBID      *int
	MatchStatus string
}

// ReviewEntry es una película, episodio o serie pendiente de revisión manual.
type ReviewEntry struct {
	Kind        string
	ID          string
	Title       string
	Year        *int
	TMDBID      *int
	MatchStatus string
	PosterPath  string
	SeriesID    *string
	Season      *int
	Episode     *int
	UpdatedAt   string
}
