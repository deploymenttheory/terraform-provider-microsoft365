package mocks

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"sync"

	"github.com/jarcoal/httpmock"
)

const endpoint = "https://graph.microsoft.com/beta/deviceAppManagement/mobileApps"

type WinGetAppMock struct {
	mu             sync.Mutex
	createDefaults map[string]any
	app            map[string]any
}

func (m *WinGetAppMock) RegisterMocks(createDefaults map[string]any, repositoryTypeError string) {
	m.createDefaults = createDefaults

	httpmock.RegisterResponder(http.MethodPost, endpoint, m.create)
	appURL := endpoint + "/" + createDefaults["id"].(string)
	httpmock.RegisterResponder(http.MethodGet, appURL, m.read)
	httpmock.RegisterResponder(http.MethodPatch, appURL, m.update(repositoryTypeError))
	httpmock.RegisterResponder(http.MethodDelete, appURL, m.delete)
}

func (m *WinGetAppMock) create(req *http.Request) (*http.Response, error) {
	var body map[string]any
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("decode WinGet app create: %w", err)
	}
	if body["repositoryType"] != "microsoftStore" {
		return jsonResponse(http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "BadRequest", "message": "A Microsoft Store repository type is required"},
		})
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.app = maps.Clone(m.createDefaults)
	maps.Copy(m.app, body)
	return jsonResponse(http.StatusCreated, m.app)
}

func (m *WinGetAppMock) read(_ *http.Request) (*http.Response, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.app == nil {
		return jsonResponse(http.StatusNotFound, map[string]any{
			"error": map[string]string{"code": "ResourceNotFound", "message": "WinGet app was not found"},
		})
	}
	return jsonResponse(http.StatusOK, m.app)
}

func (m *WinGetAppMock) update(repositoryTypeError string) httpmock.Responder {
	return func(req *http.Request) (*http.Response, error) {
		var body map[string]any
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			return nil, fmt.Errorf("decode WinGet app update: %w", err)
		}
		if _, present := body["repositoryType"]; present {
			response := httpmock.NewStringResponse(http.StatusBadRequest, repositoryTypeError)
			response.Header.Set("Content-Type", "application/json")
			return response, nil
		}

		m.mu.Lock()
		defer m.mu.Unlock()

		maps.Copy(m.app, body)
		m.app["lastModifiedDateTime"] = "2026-12-10T10:01:00Z"
		return httpmock.NewStringResponse(http.StatusNoContent, ""), nil
	}
}

func (m *WinGetAppMock) delete(_ *http.Request) (*http.Response, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.app = nil
	return httpmock.NewStringResponse(http.StatusNoContent, ""), nil
}

func jsonResponse(status int, body any) (*http.Response, error) {
	response, err := httpmock.NewJsonResponse(status, body)
	if err != nil {
		return nil, fmt.Errorf("encode WinGet mock response: %w", err)
	}
	return response, nil
}
