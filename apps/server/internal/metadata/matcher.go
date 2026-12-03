package metadata

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

const (
	StatusAuto   = "auto"
	StatusReview = "review"

	autoThreshold = 0.86
	minTitleScore = 0.78
	minMargin     = 0.06
)

// Candidate es un resultado de TMDB que puede corresponder a un título local.
type Candidate struct {
	TMDBID        int
	Title         string
	OriginalTitle string
	Year          int
	Popularity    float64
}

type scoredCandidate struct {
	Candidate
	Score      float64
	TitleScore float64
}

// Decision es el resultado de puntuar los candidatos de una búsqueda.
type Decision struct {
	Candidate Candidate
	Score     float64
	Status    string
	Ambiguous bool
}

var noiseTokens = map[string]bool{
	"bluray": true, "blu-ray": true, "brrip": true, "bdrip": true,
	"webrip": true, "web-dl": true, "webdl": true, "web": true,
	"hdtv": true, "dvdrip": true, "remux": true, "proper": true,
	"repack": true, "extended": true, "unrated": true, "imax": true,
	"hdr": true, "hdr10": true, "dv": true, "dolby": true, "vision": true,
	"atmos": true, "truehd": true, "dts": true, "dts-hd": true,
	"ac3": true, "eac3": true, "aac": true, "flac": true,
	"ddp": true, "dd": true, "multi": true, "dual": true,
	"latino": true, "castellano": true, "spanish": true, "english": true,
	"eng": true, "spa": true, "subs": true, "sub": true,
	"x264": true, "x265": true, "h264": true, "h265": true,
	"hevc": true, "avc": true, "cbr": true, "vbr": true,
	"4k": true, "8k": true, "uhd": true, "10bit": true, "8bit": true, "dl": true,
}

var accentFolder = strings.NewReplacer(
	"á", "a", "à", "a", "ä", "a", "â", "a", "ã", "a", "å", "a",
	"é", "e", "è", "e", "ë", "e", "ê", "e",
	"í", "i", "ì", "i", "ï", "i", "î", "i",
	"ó", "o", "ò", "o", "ö", "o", "ô", "o", "õ", "o",
	"ú", "u", "ù", "u", "ü", "u", "û", "u",
	"ñ", "n", "ç", "c",
)

// NormalizeTitle deja un título comparable: minúsculas, sin acentos, sin
// puntuación y sin tokens habituales de release.
func NormalizeTitle(title string) string {
	title = strings.ToLower(accentFolder.Replace(title))
	var builder strings.Builder
	for _, r := range title {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			builder.WriteRune(r)
		} else {
			builder.WriteRune(' ')
		}
	}

	fields := strings.Fields(builder.String())
	clean := make([]string, 0, len(fields))
	for _, field := range fields {
		if noiseTokens[field] || lookLikeResolution(field) {
			continue
		}
		clean = append(clean, field)
	}
	// Un año suelto al final suele ser ruido de release, salvo que sea el
	// único token ("1917", "2012").
	if len(clean) > 1 {
		last := clean[len(clean)-1]
		if year, err := strconv.Atoi(last); err == nil && year >= 1900 && year <= 2100 {
			clean = clean[:len(clean)-1]
		}
	}
	return strings.Join(clean, " ")
}

func lookLikeResolution(token string) bool {
	if len(token) < 3 {
		return false
	}
	if strings.HasSuffix(token, "p") || strings.HasSuffix(token, "i") {
		if _, err := strconv.Atoi(token[:len(token)-1]); err == nil {
			return true
		}
	}
	return false
}

// Decide puntúa los candidatos y devuelve el mejor junto al estado de match.
// Un empate, un título poco parecido o un año incompatible acaban en review.
func Decide(title string, year int, candidates []Candidate) Decision {
	if len(candidates) == 0 {
		return Decision{Status: StatusReview}
	}

	query := NormalizeTitle(title)
	scored := make([]scoredCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		titleScore := titleSimilarity(query, candidate)
		score := 0.72*titleScore + 0.24*yearScore(year, candidate.Year) +
			0.04*popularityScore(candidate.Popularity)
		scored = append(scored, scoredCandidate{
			Candidate:  candidate,
			Score:      score,
			TitleScore: titleScore,
		})
	}

	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].Score == scored[j].Score {
			return scored[i].Popularity > scored[j].Popularity
		}
		return scored[i].Score > scored[j].Score
	})

	best := scored[0]
	ambiguous := false
	if len(scored) > 1 {
		second := scored[1]
		if second.Score >= autoThreshold-minMargin && best.Score-second.Score < minMargin {
			ambiguous = true
		}
	}

	status := StatusAuto
	if best.Score < autoThreshold || best.TitleScore < minTitleScore || ambiguous {
		status = StatusReview
	}
	return Decision{
		Candidate: best.Candidate,
		Score:     best.Score,
		Status:    status,
		Ambiguous: ambiguous,
	}
}

func titleSimilarity(query string, candidate Candidate) float64 {
	if query == "" {
		return 0
	}
	best := textualSimilarity(query, NormalizeTitle(candidate.Title))
	if original := NormalizeTitle(candidate.OriginalTitle); original != "" {
		if score := textualSimilarity(query, original); score > best {
			best = score
		}
	}
	return best
}

func textualSimilarity(a, b string) float64 {
	if a == "" || b == "" {
		return 0
	}
	if a == b {
		return 1
	}

	lev := levenshteinRatio(a, b)
	token := tokenJaccard(a, b)
	score := math.Max(lev, token*0.96)

	if strings.Contains(a, b) || strings.Contains(b, a) {
		shorter := math.Min(float64(len(a)), float64(len(b)))
		longer := math.Max(float64(len(a)), float64(len(b)))
		contained := 0.78 + 0.17*(shorter/longer)
		if contained > score {
			score = contained
		}
	}
	return math.Min(1, score)
}

func tokenJaccard(a, b string) float64 {
	first := strings.Fields(a)
	second := strings.Fields(b)
	if len(first) == 0 || len(second) == 0 {
		return 0
	}
	set := make(map[string]bool, len(first))
	for _, token := range first {
		set[token] = true
	}
	common := 0
	for _, token := range second {
		if set[token] {
			common++
			delete(set, token)
		}
	}
	union := len(first) + len(second) - common
	if union == 0 {
		return 0
	}
	return float64(common) / float64(union)
}

func levenshteinRatio(a, b string) float64 {
	left := []rune(a)
	right := []rune(b)
	if len(left) == 0 || len(right) == 0 {
		return 0
	}
	previous := make([]int, len(right)+1)
	current := make([]int, len(right)+1)
	for j := range previous {
		previous[j] = j
	}
	for i := 1; i <= len(left); i++ {
		current[0] = i
		for j := 1; j <= len(right); j++ {
			cost := 0
			if left[i-1] != right[j-1] {
				cost = 1
			}
			current[j] = min3(current[j-1]+1, previous[j]+1, previous[j-1]+cost)
		}
		previous, current = current, previous
	}
	distance := previous[len(right)]
	maxLen := len(left)
	if len(right) > maxLen {
		maxLen = len(right)
	}
	return 1 - float64(distance)/float64(maxLen)
}

func min3(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}

func yearScore(queryYear, candidateYear int) float64 {
	if queryYear == 0 || candidateYear == 0 {
		return 0.65
	}
	switch diff := absInt(queryYear - candidateYear); {
	case diff == 0:
		return 1
	case diff == 1:
		return 0.75
	case diff == 2:
		return 0.1
	default:
		return 0
	}
}

func popularityScore(popularity float64) float64 {
	if popularity <= 0 {
		return 0
	}
	score := math.Log10(1+popularity) / 3
	if score > 1 {
		return 1
	}
	return score
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
