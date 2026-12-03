package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	idgen "tvstream/internal/id"
	"tvstream/internal/store"
)

type listMoviesInput struct {
	Q      string `query:"q" doc:"Filtro por título"`
	Limit  int    `query:"limit" default:"50" minimum:"1" maximum:"100"`
	Offset int    `query:"offset" default:"0" minimum:"0"`
}

type mediaListBody struct {
	Items []mediaSummary `json:"items"`
	Total int            `json:"total"`
}

type mediaListOutput struct {
	Body mediaListBody
}

type listSeriesInput struct {
	Q      string `query:"q" doc:"Filtro por título"`
	Limit  int    `query:"limit" default:"50" minimum:"1" maximum:"100"`
	Offset int    `query:"offset" default:"0" minimum:"0"`
}

type seriesListBody struct {
	Items []seriesSummary `json:"items"`
	Total int             `json:"total"`
}

type seriesListOutput struct {
	Body seriesListBody
}

type recentInput struct {
	Limit int `query:"limit" default:"20" minimum:"1" maximum:"100"`
}

type recentOutput struct {
	Body mediaListBody
}

type continueItem struct {
	Media      mediaSummary `json:"media"`
	PositionMS int64        `json:"positionMs"`
	DurationMS int64        `json:"durationMs"`
}

type continueBody struct {
	Items []continueItem `json:"items"`
}

type continueOutput struct {
	Body continueBody
}

type seriesInput struct {
	ID string `path:"id"`
}

type seriesOutput struct {
	Body seriesDetail
}

type scanInput struct {
	Full bool `query:"full" doc:"Fuerza el reprocesado de todos los archivos"`
}

type scanBody struct {
	JobID  string `json:"jobId"`
	Status string `json:"status"`
}

type scanOutput struct {
	Body scanBody
}

type scanJobInput struct {
	ID string `path:"id"`
}

type scanJobView struct {
	ID         string         `json:"id"`
	Status     string         `json:"status"`
	StartedAt  *string        `json:"startedAt,omitempty"`
	FinishedAt *string        `json:"finishedAt,omitempty"`
	Stats      map[string]any `json:"stats,omitempty"`
}

type scanJobOutput struct {
	Body scanJobView
}

func (s *Server) registerLibrary() {
	huma.Register(s.api, huma.Operation{
		OperationID: "listMovies",
		Method:      http.MethodGet,
		Path:        "/api/v1/library/movies",
		Summary:     "Listar películas",
		Tags:        []string{"library"},
	}, func(ctx context.Context, in *listMoviesInput) (*mediaListOutput, error) {
		items, total, err := s.store.ListMovies(in.Q, in.Limit, in.Offset)
		if err != nil {
			s.log.Error("listar películas", "err", err)
			return nil, huma.Error500InternalServerError("no se pudo listar la biblioteca")
		}

		out := &mediaListOutput{}
		out.Body.Total = total
		out.Body.Items = make([]mediaSummary, 0, len(items))
		for _, media := range items {
			out.Body.Items = append(out.Body.Items, s.toMediaSummary(media))
		}
		return out, nil
	})

	huma.Register(s.api, huma.Operation{
		OperationID: "listSeries",
		Method:      http.MethodGet,
		Path:        "/api/v1/library/series",
		Summary:     "Listar series",
		Tags:        []string{"library"},
	}, func(ctx context.Context, in *listSeriesInput) (*seriesListOutput, error) {
		items, total, err := s.store.ListSeries(in.Q, in.Limit, in.Offset)
		if err != nil {
			s.log.Error("listar series", "err", err)
			return nil, huma.Error500InternalServerError("no se pudo listar la biblioteca")
		}

		out := &seriesListOutput{}
		out.Body.Total = total
		out.Body.Items = make([]seriesSummary, 0, len(items))
		for _, series := range items {
			out.Body.Items = append(out.Body.Items, s.toSeriesSummary(series))
		}
		return out, nil
	})

	huma.Register(s.api, huma.Operation{
		OperationID: "getSeries",
		Method:      http.MethodGet,
		Path:        "/api/v1/library/series/{id}",
		Summary:     "Detalle de una serie con temporadas y episodios",
		Tags:        []string{"library"},
	}, func(ctx context.Context, in *seriesInput) (*seriesOutput, error) {
		series, episodes, err := s.store.GetSeries(in.ID)
		if errors.Is(err, store.ErrNotFound) {
			return nil, huma.Error404NotFound("serie no encontrada")
		}
		if err != nil {
			s.log.Error("detalle de serie", "err", err)
			return nil, huma.Error500InternalServerError("no se pudo cargar la serie")
		}
		return &seriesOutput{Body: s.toSeriesDetail(series, episodes)}, nil
	})

	huma.Register(s.api, huma.Operation{
		OperationID: "recentMedia",
		Method:      http.MethodGet,
		Path:        "/api/v1/library/recent",
		Summary:     "Añadidos recientemente",
		Tags:        []string{"library"},
	}, func(ctx context.Context, in *recentInput) (*recentOutput, error) {
		items, err := s.store.Recent(in.Limit)
		if err != nil {
			s.log.Error("recientes", "err", err)
			return nil, huma.Error500InternalServerError("no se pudo cargar la biblioteca")
		}

		out := &recentOutput{}
		out.Body.Total = len(items)
		out.Body.Items = make([]mediaSummary, 0, len(items))
		for _, media := range items {
			out.Body.Items = append(out.Body.Items, s.toMediaSummary(media))
		}
		return out, nil
	})

	huma.Register(s.api, huma.Operation{
		OperationID: "continueWatching",
		Method:      http.MethodGet,
		Path:        "/api/v1/library/continue",
		Summary:     "Continuar viendo",
		Tags:        []string{"library"},
	}, func(ctx context.Context, in *recentInput) (*continueOutput, error) {
		items, err := s.store.Continue(in.Limit)
		if err != nil {
			s.log.Error("continuar viendo", "err", err)
			return nil, huma.Error500InternalServerError("no se pudo cargar la lista")
		}

		out := &continueOutput{}
		out.Body.Items = make([]continueItem, 0, len(items))
		for _, item := range items {
			out.Body.Items = append(out.Body.Items, continueItem{
				Media:      s.toMediaSummary(item.Media),
				PositionMS: item.PositionMS,
				DurationMS: item.DurationMS,
			})
		}
		return out, nil
	})

	huma.Register(s.api, huma.Operation{
		OperationID:   "startScan",
		Method:        http.MethodPost,
		Path:          "/api/v1/library/scan",
		Summary:       "Lanzar un escaneo de la biblioteca",
		Tags:          []string{"library"},
		DefaultStatus: http.StatusAccepted,
	}, func(ctx context.Context, in *scanInput) (*scanOutput, error) {
		if !s.scanning.CompareAndSwap(false, true) {
			return nil, huma.Error409Conflict("ya hay un escaneo en curso")
		}

		jobID := idgen.New()
		if err := s.store.CreateScanJob(jobID); err != nil {
			s.scanning.Store(false)
			s.log.Error("crear trabajo de escaneo", "err", err)
			return nil, huma.Error500InternalServerError("no se pudo crear el trabajo")
		}

		go s.runScan(jobID, in.Full)

		return &scanOutput{Body: scanBody{JobID: jobID, Status: "queued"}}, nil
	})

	huma.Register(s.api, huma.Operation{
		OperationID: "getScan",
		Method:      http.MethodGet,
		Path:        "/api/v1/library/scan/{id}",
		Summary:     "Estado de un escaneo",
		Tags:        []string{"library"},
	}, func(ctx context.Context, in *scanJobInput) (*scanJobOutput, error) {
		job, err := s.store.GetScanJob(in.ID)
		if errors.Is(err, store.ErrNotFound) {
			return nil, huma.Error404NotFound("trabajo no encontrado")
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("no se pudo consultar el trabajo")
		}

		view := scanJobView{
			ID:         job.ID,
			Status:     job.Status,
			StartedAt:  job.StartedAt,
			FinishedAt: job.FinishedAt,
			Stats:      map[string]any{},
		}
		if job.Stats != "" {
			_ = json.Unmarshal([]byte(job.Stats), &view.Stats)
		}
		return &scanJobOutput{Body: view}, nil
	})
}

func (s *Server) runScan(jobID string, full bool) {
	defer s.scanning.Store(false)

	if err := s.store.StartScanJob(jobID); err != nil {
		s.log.Error("iniciar escaneo", "err", err)
	}

	stats, err := s.scanner.ScanFull(context.Background(), full)
	status := "done"
	if err != nil {
		status = "failed"
		s.log.Error("escaneo fallido", "err", err)
	}

	body, _ := json.Marshal(stats)
	if err := s.store.FinishScanJob(jobID, status, string(body)); err != nil {
		s.log.Error("guardar resultado del escaneo", "err", err)
	}
	s.log.Info("escaneo terminado",
		"status", status,
		"added", stats.Added,
		"updated", stats.Updated,
		"skipped", stats.Skipped,
		"missing", stats.Missing,
		"errors", len(stats.Errors),
	)
}
