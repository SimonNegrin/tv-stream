package library

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var (
	reSxxEyy       = regexp.MustCompile(`(?i)(?:^|[\s._\-])s(\d{1,2})[\s._\-]?e(\d{1,3})(?:[\s._\-]|$)`)
	reNxNN         = regexp.MustCompile(`(?i)(?:^|[\s._\-])(\d{1,2})x(\d{1,3})(?:[\s._\-]|$)`)
	reYear         = regexp.MustCompile(`(?:^|[\s._\-\(\[])((?:19|20)\d{2})(?:[\s._\-\)\]]|$)`)
	reBracket      = regexp.MustCompile(`[\[\{][^\]\}]*[\]\}]`)
	reSeasonFolder = regexp.MustCompile(`(?i)^(?:season|temporada|serie|series)\s*\d{1,2}$|^s\d{1,2}$|^(?:disc|disco|cd)\s*\d+$`)
	reNoisePattern = regexp.MustCompile(`^(?:\d{3,4}[pi]|4k|8k|uhd|[xh]26[45]|av1|vp9|10bit|8bit)$`)
)

var genericFolders = map[string]bool{
	"tv": true, "series": true, "shows": true,
	"movies": true, "peliculas": true, "películas": true,
	"films": true, "media": true,
}

var noiseTokens = map[string]bool{
	"bluray": true, "blu-ray": true, "brrip": true, "bdrip": true,
	"webrip": true, "web-dl": true, "webdl": true, "web": true,
	"hdtv": true, "dvdrip": true, "remux": true, "proper": true,
	"repack": true, "extended": true, "unrated": true, "imax": true,
	"hdr": true, "hdr10": true, "dv": true, "dolby": true, "vision": true,
	"atmos": true, "truehd": true, "dts": true, "dts-hd": true,
	"ac3": true, "eac3": true, "aac": true, "flac": true,
	"ddp": true, "dd": true, "dd+": true, "multi": true, "dual": true,
	"latino": true, "castellano": true, "spanish": true, "english": true,
	"eng": true, "spa": true, "subs": true, "sub": true,
	"x264": true, "x265": true, "h264": true, "h265": true,
	"hevc": true, "avc": true, "cbr": true, "vbr": true,
}

// Parsed es el resultado de interpretar el nombre de un archivo.
type Parsed struct {
	Title        string
	Year         int
	Season       int
	Episode      int
	EpisodeTitle string
}

// Parse interpreta una ruta relativa a la carpeta de biblioteca.
func Parse(rel, kind string) Parsed {
	rel = filepath.ToSlash(rel)
	parts := strings.Split(rel, "/")
	base := parts[len(parts)-1]
	stem := strings.TrimSuffix(base, filepath.Ext(base))

	p := Parsed{Year: yearOf(stem)}

	if kind == "series" {
		season, episode, before, after := splitEpisode(stem)
		p.Season = season
		p.Episode = episode

		if p.Year == 0 {
			p.Year = yearOfParts(parts[:len(parts)-1])
		}
		p.Title = seriesTitleFromParts(parts[:len(parts)-1])
		if p.Title == "" {
			p.Title = cleanTitle(before)
		}
		p.EpisodeTitle = cleanTitle(after)
		if p.Title == "" {
			p.Title = cleanTitle(stem)
		}
		return p
	}

	p.Title = cleanTitle(stem)
	if p.Title == "" {
		// Títulos que parecen un año ("1917") se quedan sin texto al quitarlo.
		p.Title = strings.TrimSpace(stem)
	}
	return p
}

func splitEpisode(stem string) (season, episode int, before, after string) {
	if m := reSxxEyy.FindStringSubmatchIndex(stem); m != nil {
		season, _ = strconv.Atoi(stem[m[2]:m[3]])
		episode, _ = strconv.Atoi(stem[m[4]:m[5]])
		return season, episode, stem[:m[0]], stem[m[1]:]
	}
	if m := reNxNN.FindStringSubmatchIndex(stem); m != nil {
		season, _ = strconv.Atoi(stem[m[2]:m[3]])
		episode, _ = strconv.Atoi(stem[m[4]:m[5]])
		return season, episode, stem[:m[0]], stem[m[1]:]
	}
	return 0, 0, stem, ""
}

func seriesTitleFromParts(parts []string) string {
	for i := len(parts) - 1; i >= 0; i-- {
		name := parts[i]
		if name == "" || isSeasonFolder(name) || genericFolders[strings.ToLower(name)] {
			continue
		}
		title := cleanTitle(name)
		if title != "" {
			return title
		}
	}
	return ""
}

func isSeasonFolder(name string) bool {
	return reSeasonFolder.MatchString(strings.TrimSpace(name))
}

func yearOf(s string) int {
	_, _, year := lastYear(s)
	return year
}

func yearOfParts(parts []string) int {
	for i := len(parts) - 1; i >= 0; i-- {
		if year := yearOf(parts[i]); year != 0 {
			return year
		}
	}
	return 0
}

func lastYear(s string) (start, end, year int) {
	matches := reYear.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return -1, -1, 0
	}
	m := matches[len(matches)-1]
	y, _ := strconv.Atoi(s[m[2]:m[3]])
	return m[0], m[1], y
}

func cleanTitle(s string) string {
	raw := strings.TrimSpace(s)
	if raw == "" {
		return ""
	}

	work := raw
	if start, end, _ := lastYear(work); start >= 0 {
		work = work[:start] + " " + work[end:]
	}
	work = reBracket.ReplaceAllString(work, " ")

	replacer := strings.NewReplacer(
		".", " ", "_", " ", "-", " ", "–", " ", "—", " ",
		"|", " ", "(", " ", ")", " ", "[", " ", "]", " ",
		"{", " ", "}", " ", ":", " ", "+", " ",
	)
	fields := strings.Fields(replacer.Replace(work))

	cut := len(fields)
	for i, field := range fields {
		if isNoise(field) {
			cut = i
			break
		}
	}
	title := strings.Join(fields[:cut], " ")
	title = strings.Trim(title, " -–—·|.")
	return strings.Join(strings.Fields(title), " ")
}

func isNoise(token string) bool {
	t := strings.ToLower(strings.Trim(token, "[](){}.,_-"))
	if t == "" {
		return false
	}
	if noiseTokens[t] {
		return true
	}
	return reNoisePattern.MatchString(t)
}
