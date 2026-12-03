package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"tvstream/internal/store"
	"tvstream/internal/tmdb"
)

type getMediaInput struct {
	ID string `path:"id"`
}

type getMediaOutput struct {
	Body mediaDetail
}

type patchMediaInput struct {
	ID   string `path:"id"`
	Body struct {
		Title  *string `json:"title,omitempty"`
		Year   *int    `json:"year,omitempty"`
		TMDBID *int    `json:"tmdbId,omitempty"`
	}
}

type patchMediaOutput struct {
	Body mediaDetail
}

type putProgressInput struct {
	ID   string `path:"id"`
	Body struct {
		PositionMS int64 `json:"positionMs" minimum:"0"`
		DurationMS int64 `json:"durationMs" minimum:"0"`
	}
}

type emptyOutput struct{}

type subtitlesInput struct {
	ID string `path:"id"`
}

type subtitlesBody struct {
	Items []subtitleView `json:"items"`
}

type subtitlesOutput struct {
	Body subtitlesBody
}

func (s *Server) registerMedia() {
	huma.Register(s.api, huma.Operation{
		OperationID: "getMedia",
		Method:      http.MethodGet,
		Path:        "/api/v1/media/{id}",
		Summary:     "Detalle de un medio",
		Tags:        []string{"media"},
	}, func(ctx context.Context, in *getMediaInput) (*getMediaOutput, error) {
		media, err := s.store.GetMedia(in.ID)
		if errors.Is(err, store.ErrNotFound) {
			return nil, huma.Error404NotFound("medio no encontrado")
		}
		if err != nil {
			s.log.Error("detalle de medio", "err", err)
			return nil, huma.Error500InternalServerError("no se pudo cargar el medio")
		}
		return &getMediaOutput{Body: s.toMediaDetail(media)}, nil
	})

	huma.Register(s.api, huma.Operation{
		OperationID: "listSubtitles",
		Method:      http.MethodGet,
		Path:        "/api/v1/media/{id}/subtitles",
		Summary:     "Subtítulos disponibles de un medio",
		Tags:        []string{"media"},
	}, func(ctx context.Context, in *subtitlesInput) (*subtitlesOutput, error) {
		media, err := s.store.GetMedia(in.ID)
		if errors.Is(err, store.ErrNotFound) {
			return nil, huma.Error404NotFound("medio no encontrado")
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("no se pudo cargar el medio")
		}
		return &subtitlesOutput{Body: subtitlesBody{
			Items: parseSubtitles(media.ID, media.SubtitleTracksJSON),
		}}, nil
	})

	huma.Register(s.api, huma.Operation{
		OperationID: "patchMedia",
		Method:      http.MethodPatch,
		Path:        "/api/v1/media/{id}",
		Summary:     "Corregir metadatos de un medio",
		Tags:        []string{"media"},
	}, func(ctx context.Context, in *patchMediaInput) (*patchMediaOutput, error) {
		if in.Body.TMDBID != nil {
			if s.meta == nil || !s.meta.Enabled() {
				return nil, huma.Error400BadRequest("TMDB no está configurado")
			}
			tmdbCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
			defer cancel()
			if _, err := s.meta.ApplyMovie(tmdbCtx, in.ID, *in.Body.TMDBID); err != nil {
				if errors.Is(err, store.ErrNotFound) {
					return nil, huma.Error404NotFound("medio no encontrado")
				}
				if errors.Is(err, tmdb.ErrDisabled) {
					return nil, huma.Error400BadRequest("TMDB no está configurado")
				}
				var apiErr *tmdb.APIError
				if errors.As(err, &apiErr) {
					s.log.Warn("TMDB rechazó la corrección", "media_id", in.ID, "status", apiErr.Status)
					return nil, huma.Error502BadGateway("no se pudo consultar TMDB")
				}
				s.log.Error("aplicar metadatos TMDB", "err", err)
				return nil, huma.Error500InternalServerError("no se pudieron aplicar los metadatos")
			}
		}

		if in.Body.Title != nil || in.Body.Year != nil || in.Body.TMDBID == nil {
			err := s.store.PatchMedia(in.ID, in.Body.Title, in.Body.Year, nil)
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("medio no encontrado")
			}
			if err != nil {
				s.log.Error("corregir medio", "err", err)
				return nil, huma.Error500InternalServerError("no se pudo actualizar el medio")
			}
		}

		media, err := s.store.GetMedia(in.ID)
		if err != nil {
			return nil, huma.Error500InternalServerError("no se pudo recargar el medio")
		}
		return &patchMediaOutput{Body: s.toMediaDetail(media)}, nil
	})

	huma.Register(s.api, huma.Operation{
		OperationID:   "putProgress",
		Method:        http.MethodPut,
		Path:          "/api/v1/media/{id}/progress",
		Summary:       "Guardar el progreso de reproducción",
		Tags:          []string{"media"},
		DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, in *putProgressInput) (*emptyOutput, error) {
		if _, err := s.store.GetMedia(in.ID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("medio no encontrado")
			}
			return nil, huma.Error500InternalServerError("no se pudo comprobar el medio")
		}
		if err := s.store.SetProgress(in.ID, in.Body.PositionMS, in.Body.DurationMS); err != nil {
			s.log.Error("guardar progreso", "err", err)
			return nil, huma.Error500InternalServerError("no se pudo guardar el progreso")
		}
		return &emptyOutput{}, nil
	})
}
