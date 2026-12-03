package library

import (
	"os"
	"testing"
)

func writeFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}

func TestParseMovie(t *testing.T) {
	cases := []struct {
		rel   string
		title string
		year  int
	}{
		{"Pleasantville (1998).mkv", "Pleasantville", 1998},
		{"Dune.Part.Two.2024.2160p.WEB-DL.x265.mkv", "Dune Part Two", 2024},
		{"Blade Runner 2049 (2017).mkv", "Blade Runner 2049", 2017},
		{"1917 (2019).mkv", "1917", 2019},
		{"El señor de los anillos (2001).mkv", "El señor de los anillos", 2001},
		{"Some.Movie.1080p.BluRay.x264-GROUP.mkv", "Some Movie", 0},
		{"2001 A Space Odyssey (1968).mkv", "2001 A Space Odyssey", 1968},
		{"Amelie.mkv", "Amelie", 0},
	}

	for _, tc := range cases {
		got := Parse(tc.rel, "movie")
		if got.Title != tc.title || got.Year != tc.year {
			t.Errorf("Parse(%q) = {title:%q year:%d}, esperado {title:%q year:%d}",
				tc.rel, got.Title, got.Year, tc.title, tc.year)
		}
	}
}

func TestParseSeries(t *testing.T) {
	cases := []struct {
		rel          string
		title        string
		year         int
		season       int
		episode      int
		episodeTitle string
	}{
		{
			"Breaking Bad/Season 01/Breaking Bad - S01E02 - Cat's in the Bag.mkv",
			"Breaking Bad", 0, 1, 2, "Cat's in the Bag",
		},
		{"Dark/1x03.mkv", "Dark", 0, 1, 3, ""},
		{
			"The Office (2005)/Season 02/The Office S02E01.mkv",
			"The Office", 2005, 2, 1, "",
		},
		{"Show/S01E01.mkv", "Show", 0, 1, 1, ""},
		{"Severance.S02E03.1080p.WEB-DL.mkv", "Severance", 0, 2, 3, ""},
	}

	for _, tc := range cases {
		got := Parse(tc.rel, "series")
		if got.Title != tc.title || got.Year != tc.year ||
			got.Season != tc.season || got.Episode != tc.episode ||
			got.EpisodeTitle != tc.episodeTitle {
			t.Errorf("Parse(%q) = %+v, esperado {title:%q year:%d season:%d episode:%d episodeTitle:%q}",
				tc.rel, got, tc.title, tc.year, tc.season, tc.episode, tc.episodeTitle)
		}
	}
}

func TestExternalSubtitles(t *testing.T) {
	dir := t.TempDir()
	video := dir + "/Pleasantville (1998).mkv"
	for _, name := range []string{
		"Pleasantville (1998).mkv",
		"Pleasantville (1998).es.srt",
		"Pleasantville (1998).en.ass",
		"Pleasantville (1998).trailer.srt",
		"Other.en.srt",
	} {
		if err := writeFile(dir+"/"+name, "x"); err != nil {
			t.Fatal(err)
		}
	}

	tracks := ExternalSubtitles(video)
	if len(tracks) != 2 {
		t.Fatalf("esperaba 2 subtítulos, obtenidos %d: %+v", len(tracks), tracks)
	}
	if tracks[0].Language != "en" || tracks[1].Language != "es" {
		t.Errorf("idiomas inesperados: %+v", tracks)
	}
	if tracks[0].Index != 1000 || tracks[1].Index != 1001 {
		t.Errorf("índices inesperados: %+v", tracks)
	}
}
