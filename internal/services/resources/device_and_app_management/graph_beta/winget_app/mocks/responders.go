package mocks

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/jarcoal/httpmock"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
)

const endpoint = "https://graph.microsoft.com/beta/deviceAppManagement/mobileApps"

type WinGetAppMock struct {
	mu             sync.Mutex
	createDefaults map[string]any
	app            map[string]any
}

var (
	_                       mocks.MockRegistrar = (*WinGetAppMock)(nil)
	errMissingFixtureSource                     = errors.New("WinGet response fixture source path is unavailable")
)

func init() {
	mocks.GlobalRegistry.Register("winget_app", &WinGetAppMock{})
}

func (m *WinGetAppMock) RegisterMocks() {
	m.CleanupMockState()

	response, err := helpers.ParseJSONFile("../tests/responses/validate_create/post_winget_app.json")
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal([]byte(response), &m.createDefaults); err != nil {
		panic(err)
	}
	repositoryTypeError, err := helpers.ParseJSONFile("../tests/responses/validate_error/patch_repository_type.json")
	if err != nil {
		panic(err)
	}
	id, ok := m.createDefaults["id"].(string)
	if !ok {
		panic("WinGet app create fixture requires a string ID")
	}

	httpmock.RegisterResponder(http.MethodPost, endpoint, m.create)
	appURL := endpoint + "/" + id
	httpmock.RegisterResponder(http.MethodGet, appURL, m.read)
	httpmock.RegisterResponder(http.MethodPatch, appURL, m.update(repositoryTypeError))
	httpmock.RegisterResponder(http.MethodDelete, appURL, m.delete)

	registerStoreMocks()
}

func (m *WinGetAppMock) RegisterErrorMocks() {
	m.CleanupMockState()
	httpmock.RegisterResponder(http.MethodPost, endpoint, httpmock.NewJsonResponderOrPanic(http.StatusBadRequest, map[string]any{
		"error": map[string]string{"code": "BadRequest", "message": "Invalid request"},
	}))
}

func (m *WinGetAppMock) CleanupMockState() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.app = nil
	m.createDefaults = nil
}

func registerStoreMocks() {
	httpmock.RegisterResponder(http.MethodGet, "https://apps.microsoft.com/detail/9nzvdkpmr9rd?hl=en-gb&gl=GB",
		storeResponse("product_page.html", "text/html"))
	httpmock.RegisterResponder(http.MethodGet, "https://storeedgefd.dsx.mp.microsoft.com/v9.0/packageManifests/9NZVDKPMR9RD",
		storeResponse("package_manifest.json", "application/json"))
	httpmock.RegisterResponder(http.MethodGet, "https://store-images.s-microsoft.com/image/apps/winget-test-icon",
		storeResponse("icon.png", "image/png"))
}

func storeResponse(name, contentType string) httpmock.Responder {
	return func(_ *http.Request) (*http.Response, error) {
		_, source, _, ok := runtime.Caller(0)
		if !ok {
			return nil, errMissingFixtureSource
		}
		// The responder selects the file name when it is registered.
		body, err := os.ReadFile(filepath.Join(filepath.Dir(source), "..", "tests", "responses", "store", name))
		if err != nil {
			return nil, fmt.Errorf("read Store fixture %s: %w", name, err)
		}
		response := httpmock.NewBytesResponse(http.StatusOK, body)
		response.Header.Set("Content-Type", contentType)
		return response, nil
	}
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
