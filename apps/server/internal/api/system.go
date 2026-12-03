package api

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"tvstream/internal/system"
)

type systemInfoBody struct {
	ServerID  string   `json:"serverId"`
	Version   string   `json:"version"`
	Hostname  string   `json:"hostname"`
	Addresses []string `json:"addresses"`
	MAC       string   `json:"mac,omitempty"`
	Broadcast string   `json:"broadcast,omitempty"`
}

type systemInfoOutput struct {
	Body systemInfoBody
}

func (s *Server) registerSystem() {
	huma.Register(s.api, huma.Operation{
		OperationID: "systemInfo",
		Method:      http.MethodGet,
		Path:        "/api/v1/system/info",
		Summary:     "Información de red y sistema",
		Tags:        []string{"system"},
	}, func(ctx context.Context, in *struct{}) (*systemInfoOutput, error) {
		info := system.Collect(s.cfg.System.WOLMac, s.serverID, s.version)
		return &systemInfoOutput{Body: systemInfoBody{
			ServerID:  info.ServerID,
			Version:   info.Version,
			Hostname:  info.Hostname,
			Addresses: info.Addresses,
			MAC:       info.MAC,
			Broadcast: info.Broadcast,
		}}, nil
	})

	huma.Register(s.api, huma.Operation{
		OperationID:   "shutdown",
		Method:        http.MethodPost,
		Path:          "/api/v1/system/shutdown",
		Summary:       "Apagar el equipo",
		Tags:          []string{"system"},
		DefaultStatus: http.StatusAccepted,
	}, func(ctx context.Context, in *struct{}) (*emptyOutput, error) {
		if !s.cfg.System.AllowShutdown {
			return nil, huma.Error403Forbidden("el apagado remoto está deshabilitado")
		}
		go func() {
			time.Sleep(1500 * time.Millisecond)
			if err := system.PowerOff(); err != nil {
				s.log.Error("apagar equipo", "err", err)
			}
		}()
		return &emptyOutput{}, nil
	})

	huma.Register(s.api, huma.Operation{
		OperationID:   "reboot",
		Method:        http.MethodPost,
		Path:          "/api/v1/system/reboot",
		Summary:       "Reiniciar el equipo",
		Tags:          []string{"system"},
		DefaultStatus: http.StatusAccepted,
	}, func(ctx context.Context, in *struct{}) (*emptyOutput, error) {
		if !s.cfg.System.AllowShutdown {
			return nil, huma.Error403Forbidden("el reinicio remoto está deshabilitado")
		}
		go func() {
			time.Sleep(1500 * time.Millisecond)
			if err := system.Reboot(); err != nil {
				s.log.Error("reiniciar equipo", "err", err)
			}
		}()
		return &emptyOutput{}, nil
	})
}
