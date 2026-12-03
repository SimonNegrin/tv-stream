package store

import (
	"testing"
	"time"
)

func TestTMDBDiskCache(t *testing.T) {
	st := openTestStore(t)
	key := "movie:/movie/1?language=es-ES"
	payload := []byte(`{"id":1,"title":"Prueba"}`)

	if _, _, ok, err := st.GetTMDB(key); err != nil || ok {
		t.Fatalf("caché inicial inesperada: ok=%v err=%v", ok, err)
	}
	if err := st.PutTMDB(key, "movie", payload, time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("guardar caché: %v", err)
	}
	body, expiresAt, ok, err := st.GetTMDB(key)
	if err != nil || !ok {
		t.Fatalf("leer caché: ok=%v err=%v", ok, err)
	}
	if string(body) != string(payload) || !expiresAt.After(time.Now()) {
		t.Fatalf("caché inesperada: body=%s expires=%s", body, expiresAt)
	}

	if err := st.PutTMDB(key, "movie", []byte(`{"id":2}`), time.Now().Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	removed, err := st.PurgeExpiredTMDB(time.Now())
	if err != nil || removed != 1 {
		t.Fatalf("purga inesperada: removed=%d err=%v", removed, err)
	}
	if _, _, ok, _ := st.GetTMDB(key); ok {
		t.Fatal("la entrada caducada debería haberse eliminado")
	}
}

func TestUpsertPreservesEnrichedMetadata(t *testing.T) {
	st := openTestStore(t)
	media := NewMedia("movie", "/media/Dune (2021).mkv")
	media.Title = "Dune: Parte dos"
	media.SortTitle = "dune parte dos"
	media.SizeBytes = 10
	media.Mtime = 1
	tmdbID := 693134
	year := 2024
	media.TMDBID = &tmdbID
	media.Year = &year
	media.Overview = "Sinopsis TMDB"
	media.PosterPath = "poster.webp"
	media.BackdropPath = "backdrop.webp"
	media.MatchStatus = "auto"
	if err := st.UpsertMedia(media); err != nil {
		t.Fatal(err)
	}

	rescan := NewMedia("movie", media.Path)
	rescan.Title = "Dune"
	rescan.SizeBytes = 11
	rescan.Mtime = 2
	if err := st.UpsertMedia(rescan); err != nil {
		t.Fatal(err)
	}
	stored, err := st.GetMedia(media.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Title != "Dune: Parte dos" || stored.Overview != "Sinopsis TMDB" ||
		stored.PosterPath != "poster.webp" || stored.TMDBID == nil || *stored.TMDBID != tmdbID {
		t.Fatalf("se perdieron metadatos en el re-escaneo: %+v", stored)
	}
}

func TestSeriesPathKeepsIdentityAfterManualRename(t *testing.T) {
	st := openTestStore(t)
	year := 2008
	id, err := st.FindOrCreateSeriesForPath("Breaking Bad", &year, "/series/Breaking Bad")
	if err != nil {
		t.Fatal(err)
	}
	corrected := "Breaking Bad (corregida)"
	if err := st.PatchSeries(id, &corrected, nil, nil); err != nil {
		t.Fatal(err)
	}

	again, err := st.FindOrCreateSeriesForPath("Breaking Bad", &year, "/series/Breaking Bad")
	if err != nil {
		t.Fatal(err)
	}
	if again != id {
		t.Fatalf("la serie cambió de ID: %s != %s", again, id)
	}
	series, err := st.GetSeriesByID(id)
	if err != nil {
		t.Fatal(err)
	}
	if series.Title != corrected || series.MatchStatus != "manual" {
		t.Fatalf("serie inesperada: %+v", series)
	}
}
