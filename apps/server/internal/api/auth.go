package api

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	idgen "tvstream/internal/id"
	"tvstream/internal/store"
	"tvstream/internal/system"
)

type bootstrapInput struct {
	Body *struct {
		Name string `json:"name,omitempty"`
	}
}

type bootstrapBody struct {
	Token    string `json:"token"`
	DeviceID string `json:"deviceId"`
	ServerID string `json:"serverId"`
}

type bootstrapOutput struct {
	Body bootstrapBody
}

type pairingCodeInput struct {
	Body *struct {
		ClientID string `json:"clientId,omitempty"`
		Name     string `json:"name,omitempty"`
	}
}

type pairingCodeBody struct {
	Code      string `json:"code"`
	ClientID  string `json:"clientId"`
	ExpiresAt string `json:"expiresAt"`
	ServerURL string `json:"serverUrl"`
}

type pairingCodeOutput struct {
	Body pairingCodeBody
}

type pairInput struct {
	Body struct {
		Code       string `json:"code" required:"true" doc:"Código de seis dígitos"`
		DeviceName string `json:"deviceName,omitempty"`
		Kind       string `json:"kind,omitempty" enum:"remote,client"`
	}
}

type pairBody struct {
	Token    string `json:"token"`
	DeviceID string `json:"deviceId"`
	ServerID string `json:"serverId"`
	ClientID string `json:"clientId"`
}

type pairOutput struct {
	Body pairBody
}

type deviceView struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Kind      string  `json:"kind"`
	CreatedAt string  `json:"createdAt"`
	LastSeen  *string `json:"lastSeen,omitempty"`
}

type devicesBody struct {
	Items []deviceView `json:"items"`
}

type devicesOutput struct {
	Body devicesBody
}

type deleteDeviceInput struct {
	ID string `path:"id"`
}

func (s *Server) registerAuth() {
	huma.Register(s.api, huma.Operation{
		OperationID: "bootstrapClient",
		Method:      http.MethodPost,
		Path:        "/api/v1/clients/bootstrap",
		Summary:     "Alta del cliente local (solo loopback)",
		Tags:        []string{"auth"},
	}, func(ctx context.Context, in *bootstrapInput) (*bootstrapOutput, error) {
		request := requestFrom(ctx)
		if request == nil || !isLoopbackRequest(request) {
			return nil, huma.Error403Forbidden("solo disponible desde localhost")
		}

		name := "TV"
		if in.Body != nil && strings.TrimSpace(in.Body.Name) != "" {
			name = strings.TrimSpace(in.Body.Name)
		}

		token, err := idgen.Token()
		if err != nil {
			return nil, huma.Error500InternalServerError("no se pudo generar el token")
		}
		device, err := s.store.CreateDevice(name, "client", idgen.HashToken(token))
		if err != nil {
			s.log.Error("crear cliente", "err", err)
			return nil, huma.Error500InternalServerError("no se pudo crear el cliente")
		}

		return &bootstrapOutput{Body: bootstrapBody{
			Token:    token,
			DeviceID: device.ID,
			ServerID: s.serverID,
		}}, nil
	})

	huma.Register(s.api, huma.Operation{
		OperationID: "createPairingCode",
		Method:      http.MethodPost,
		Path:        "/api/v1/pairing/code",
		Summary:     "Crear un código de emparejamiento",
		Tags:        []string{"auth"},
	}, func(ctx context.Context, in *pairingCodeInput) (*pairingCodeOutput, error) {
		clientID := ""
		if in.Body != nil {
			clientID = strings.TrimSpace(in.Body.ClientID)
		}
		if clientID == "" {
			clientID = idgen.New()
		}

		code, err := idgen.Code()
		if err != nil {
			return nil, huma.Error500InternalServerError("no se pudo generar el código")
		}
		expires := time.Now().UTC().Add(5 * time.Minute)
		if err := s.store.CreatePairingCode(code, clientID, expires); err != nil {
			s.log.Error("crear código", "err", err)
			return nil, huma.Error500InternalServerError("no se pudo guardar el código")
		}

		return &pairingCodeOutput{Body: pairingCodeBody{
			Code:      code,
			ClientID:  clientID,
			ExpiresAt: expires.Format(time.RFC3339),
			ServerURL: s.publicURL(ctx),
		}}, nil
	})

	huma.Register(s.api, huma.Operation{
		OperationID: "pair",
		Method:      http.MethodPost,
		Path:        "/api/v1/pair",
		Summary:     "Canjear un código por un token de dispositivo",
		Tags:        []string{"auth"},
	}, func(ctx context.Context, in *pairInput) (*pairOutput, error) {
		clientID, err := s.store.ConsumePairingCode(strings.TrimSpace(in.Body.Code))
		switch {
		case errors.Is(err, store.ErrNotFound):
			return nil, huma.Error404NotFound("código no válido")
		case errors.Is(err, store.ErrCodeUsed):
			return nil, huma.Error409Conflict("código ya utilizado")
		case errors.Is(err, store.ErrCodeExpired):
			return nil, huma.Error410Gone("código caducado")
		case err != nil:
			s.log.Error("canjear código", "err", err)
			return nil, huma.Error500InternalServerError("no se pudo validar el código")
		}

		kind := in.Body.Kind
		if kind != "client" && kind != "remote" {
			kind = "remote"
		}
		name := strings.TrimSpace(in.Body.DeviceName)
		if name == "" {
			name = "Dispositivo"
		}

		token, err := idgen.Token()
		if err != nil {
			return nil, huma.Error500InternalServerError("no se pudo generar el token")
		}
		device, err := s.store.CreateDevice(name, kind, idgen.HashToken(token))
		if err != nil {
			s.log.Error("crear dispositivo", "err", err)
			return nil, huma.Error500InternalServerError("no se pudo crear el dispositivo")
		}

		return &pairOutput{Body: pairBody{
			Token:    token,
			DeviceID: device.ID,
			ServerID: s.serverID,
			ClientID: clientID,
		}}, nil
	})

	huma.Register(s.api, huma.Operation{
		OperationID: "listDevices",
		Method:      http.MethodGet,
		Path:        "/api/v1/devices",
		Summary:     "Listar dispositivos vinculados",
		Tags:        []string{"auth"},
	}, func(ctx context.Context, in *struct{}) (*devicesOutput, error) {
		devices, err := s.store.ListDevices()
		if err != nil {
			return nil, huma.Error500InternalServerError("no se pudo listar los dispositivos")
		}

		out := &devicesOutput{}
		out.Body.Items = make([]deviceView, 0, len(devices))
		for _, device := range devices {
			out.Body.Items = append(out.Body.Items, deviceView{
				ID:        device.ID,
				Name:      device.Name,
				Kind:      device.Kind,
				CreatedAt: device.CreatedAt,
				LastSeen:  device.LastSeen,
			})
		}
		return out, nil
	})

	huma.Register(s.api, huma.Operation{
		OperationID:   "deleteDevice",
		Method:        http.MethodDelete,
		Path:          "/api/v1/devices/{id}",
		Summary:       "Revocar un dispositivo",
		Tags:          []string{"auth"},
		DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, in *deleteDeviceInput) (*emptyOutput, error) {
		if err := s.store.DeleteDevice(in.ID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("dispositivo no encontrado")
			}
			return nil, huma.Error500InternalServerError("no se pudo revocar el dispositivo")
		}
		return &emptyOutput{}, nil
	})
}

func isLoopbackRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (s *Server) publicURL(ctx context.Context) string {
	if s.cfg.Server.PublicURL != "" {
		return s.cfg.Server.PublicURL
	}

	port := "8080"
	if _, p, err := net.SplitHostPort(s.cfg.Server.Listen); err == nil && p != "" {
		port = p
	}

	info := system.Collect(s.cfg.System.WOLMac, s.serverID, s.version)
	if len(info.Addresses) > 0 {
		return "http://" + net.JoinHostPort(info.Addresses[0], port)
	}
	if request := requestFrom(ctx); request != nil {
		return "http://" + request.Host
	}
	return "http://127.0.0.1:" + port
}
