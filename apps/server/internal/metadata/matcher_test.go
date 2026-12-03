package metadata

import "testing"

func TestNormalizeTitle(t *testing.T) {
	cases := map[string]string{
		"Dune: Parte dos":                 "dune parte dos",
		"El señor de los anillos (2001)":  "el senor de los anillos",
		"Dune.Part.Two.2024.2160p.WEB-DL": "dune part two",
		"Amélie":                          "amelie",
		"1917":                            "1917",
	}
	for input, want := range cases {
		if got := NormalizeTitle(input); got != want {
			t.Errorf("NormalizeTitle(%q) = %q, esperado %q", input, got, want)
		}
	}
}

func TestDecideExactTitleAndYear(t *testing.T) {
	decision := Decide("Pleasantville", 1998, []Candidate{
		{TMDBID: 2657, Title: "Pleasantville", OriginalTitle: "Pleasantville", Year: 1998, Popularity: 18},
	})
	if decision.Status != StatusAuto {
		t.Fatalf("esperaba auto, obtenido %+v", decision)
	}
	if decision.Candidate.TMDBID != 2657 {
		t.Fatalf("candidato inesperado: %+v", decision.Candidate)
	}
}

func TestDecideYearOffByOne(t *testing.T) {
	decision := Decide("Dune: Parte dos", 2023, []Candidate{
		{TMDBID: 693134, Title: "Dune: Parte dos", OriginalTitle: "Dune: Part Two", Year: 2024, Popularity: 120},
	})
	if decision.Status != StatusAuto {
		t.Fatalf("un año de diferencia debería ser auto: %+v", decision)
	}
}

func TestDecideYearTooFarIsReview(t *testing.T) {
	decision := Decide("Pleasantville", 1960, []Candidate{
		{TMDBID: 2657, Title: "Pleasantville", OriginalTitle: "Pleasantville", Year: 1998, Popularity: 18},
	})
	if decision.Status != StatusReview {
		t.Fatalf("esperaba review, obtenido %+v", decision)
	}
}

func TestDecideAmbiguousTitles(t *testing.T) {
	decision := Decide("The Office", 2005, []Candidate{
		{TMDBID: 2316, Title: "The Office", OriginalTitle: "The Office", Year: 2005, Popularity: 80},
		{TMDBID: 2996, Title: "The Office", OriginalTitle: "The Office", Year: 2005, Popularity: 65},
	})
	if decision.Status != StatusReview || !decision.Ambiguous {
		t.Fatalf("esperaba review por empate: %+v", decision)
	}
}

func TestDecideReleaseNoise(t *testing.T) {
	decision := Decide("Dune.Part.Two.2024.2160p.WEB-DL.x265", 2024, []Candidate{
		{TMDBID: 693134, Title: "Dune: Parte dos", OriginalTitle: "Dune: Part Two", Year: 2024, Popularity: 120},
	})
	if decision.Status != StatusAuto {
		t.Fatalf("el ruido de release no debería impedir el match: %+v", decision)
	}
}

func TestDecideNoCandidates(t *testing.T) {
	decision := Decide("Desconocida", 2020, nil)
	if decision.Status != StatusReview {
		t.Fatalf("esperaba review: %+v", decision)
	}
}
