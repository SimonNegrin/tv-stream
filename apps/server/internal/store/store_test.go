package store

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	idgen "tvstream/internal/id"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	st, err := Open(filepath.Join(t.TempDir(), "tvstream.db"))
	if err != nil {
		t.Fatalf("abrir store: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

func TestMediaLifecycle(t *testing.T) {
	st := openTestStore(t)

	media := NewMedia("movie", "/media/Pleasantville (1998).mkv")
	media.Title = "Pleasantville"
	media.SortTitle = "pleasantville"
	year := 1998
	media.Year = &year
	media.SizeBytes = 100
	media.Mtime = 1000

	if err := st.UpsertMedia(media); err != nil {
		t.Fatalf("insertar medio: %v", err)
	}

	got, err := st.GetMedia(media.ID)
	if err != nil {
		t.Fatalf("obtener medio: %v", err)
	}
	if got.Title != "Pleasantville" || got.Year == nil || *got.Year != 1998 {
		t.Fatalf("medio inesperado: %+v", got)
	}

	items, total, err := st.ListMovies("", 10, 0)
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Fatalf("esperaba 1 película, total=%d items=%d", total, len(items))
	}

	if err := st.SetProgress(media.ID, 1000, 10000); err != nil {
		t.Fatalf("guardar progreso: %v", err)
	}
	continuing, err := st.Continue(10)
	if err != nil {
		t.Fatalf("continuar viendo: %v", err)
	}
	if len(continuing) != 1 || continuing[0].PositionMS != 1000 {
		t.Fatalf("progreso inesperado: %+v", continuing)
	}

	// Un reescaneo con otra identidad no debe cambiar el ID existente.
	updated := NewMedia("movie", media.Path)
	updated.SizeBytes = 200
	updated.Mtime = 2000
	if err := st.UpsertMedia(updated); err != nil {
		t.Fatalf("actualizar medio: %v", err)
	}
	got, err = st.GetMedia(media.ID)
	if err != nil {
		t.Fatalf("obtener medio actualizado: %v", err)
	}
	if got.ID != media.ID {
		t.Fatalf("el ID cambió: %s != %s", got.ID, media.ID)
	}
	if got.SizeBytes != 200 {
		t.Fatalf("tamaño no actualizado: %d", got.SizeBytes)
	}

	missing, err := st.MarkMissingExcept(map[string]bool{})
	if err != nil {
		t.Fatalf("marcar missing: %v", err)
	}
	if missing != 1 {
		t.Fatalf("esperaba 1 missing, obtenido %d", missing)
	}
	items, _, err = st.ListMovies("", 10, 0)
	if err != nil {
		t.Fatalf("listar tras missing: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("la película missing no debería listarse")
	}
}

func TestSeriesLifecycle(t *testing.T) {
	st := openTestStore(t)

	first, err := st.FindOrCreateSeries("Demo Show", nil)
	if err != nil {
		t.Fatalf("crear serie: %v", err)
	}
	second, err := st.FindOrCreateSeries("Demo Show", nil)
	if err != nil {
		t.Fatalf("reutilizar serie: %v", err)
	}
	if first != second {
		t.Fatalf("se creó una serie duplicada: %s != %s", first, second)
	}

	episode := NewMedia("episode", "/series/Demo Show/S01E01.mkv")
	episode.SeriesID = &first
	episode.Title = "Piloto"
	season, number := 1, 1
	episode.Season = &season
	episode.Episode = &number
	if err := st.UpsertMedia(episode); err != nil {
		t.Fatalf("insertar episodio: %v", err)
	}

	series, episodes, err := st.GetSeries(first)
	if err != nil {
		t.Fatalf("obtener serie: %v", err)
	}
	if series.Title != "Demo Show" || series.EpisodeCount != 1 {
		t.Fatalf("serie inesperada: %+v", series)
	}
	if len(episodes) != 1 || episodes[0].Episode == nil || *episodes[0].Episode != 1 {
		t.Fatalf("episodios inesperados: %+v", episodes)
	}
}

func TestPairingAndDevices(t *testing.T) {
	st := openTestStore(t)

	token := "token-de-prueba"
	hash := idgen.HashToken(token)
	device, err := st.CreateDevice("Test Phone", "remote", hash)
	if err != nil {
		t.Fatalf("crear dispositivo: %v", err)
	}

	found, err := st.DeviceByTokenHash(hash)
	if err != nil {
		t.Fatalf("buscar dispositivo: %v", err)
	}
	if found.ID != device.ID || found.Kind != "remote" {
		t.Fatalf("dispositivo inesperado: %+v", found)
	}

	code := "123456"
	if err := st.CreatePairingCode(code, "client-1", time.Now().Add(time.Minute)); err != nil {
		t.Fatalf("crear código: %v", err)
	}
	clientID, err := st.ConsumePairingCode(code)
	if err != nil {
		t.Fatalf("canjear código: %v", err)
	}
	if clientID != "client-1" {
		t.Fatalf("clientID inesperado: %s", clientID)
	}

	if _, err := st.ConsumePairingCode(code); !errors.Is(err, ErrCodeUsed) {
		t.Fatalf("esperaba ErrCodeUsed, obtenido %v", err)
	}

	if err := st.DeleteDevice(device.ID); err != nil {
		t.Fatalf("revocar dispositivo: %v", err)
	}
	if _, err := st.DeviceByTokenHash(hash); !errors.Is(err, ErrNotFound) {
		t.Fatalf("esperaba ErrNotFound, obtenido %v", err)
	}
}

func TestExpiredPairingCode(t *testing.T) {
	st := openTestStore(t)

	code := "654321"
	if err := st.CreatePairingCode(code, "client-1", time.Now().Add(-time.Minute)); err != nil {
		t.Fatalf("crear código: %v", err)
	}
	if _, err := st.ConsumePairingCode(code); !errors.Is(err, ErrCodeExpired) {
		t.Fatalf("esperaba ErrCodeExpired, obtenido %v", err)
	}
}
