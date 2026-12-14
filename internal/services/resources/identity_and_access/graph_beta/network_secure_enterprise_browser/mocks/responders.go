package mocks

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"github.com/jarcoal/httpmock"

	common "github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks/factories"
)

const endpoint = "https://graph.microsoft.com/beta/networkAccess/secureEnterpriseBrowserConfig"

// Mock serves the singleton from tests/responses and merges PATCH bodies into it, as Graph does.
type Mock struct {
	sync.Mutex
	State     map[string]any
	Patches   []map[string]any
	Methods   []string
	overrides map[string]override
}

type override struct {
	status  int
	fixture string
}

var _ common.MockRegistrar = (*Mock)(nil)

func init() { common.GlobalRegistry.Register("network_secure_enterprise_browser", &Mock{}) }

// loadFixture reads a response fixture relative to tests/responses.
func loadFixture(name string) ([]byte, error) {
	data, err := os.ReadFile(filepath.Join("tests", "responses", name))
	if err != nil {
		return nil, fmt.Errorf("read response fixture: %w", err)
	}
	return data, nil
}

func decode(q *http.Request) (map[string]any, error) {
	var reader io.Reader = q.Body
	if q.Header.Get("Content-Encoding") == "gzip" {
		gz, err := gzip.NewReader(q.Body)
		if err != nil {
			return nil, fmt.Errorf("decompress request: %w", err)
		}
		defer gz.Close()
		reader = gz
	}
	var body map[string]any
	if err := json.NewDecoder(reader).Decode(&body); err != nil {
		return nil, fmt.Errorf("decode request: %w", err)
	}
	return body, nil
}

// RespondWith makes method return the response fixture with status until ClearOverrides.
func (m *Mock) RespondWith(method string, status int, fixture string) {
	m.Lock()
	defer m.Unlock()
	m.overrides[method] = override{status: status, fixture: fixture}
}

// ClearOverrides restores the stateful responses.
func (m *Mock) ClearOverrides() {
	m.Lock()
	defer m.Unlock()
	m.overrides = map[string]override{}
}

// SetEnabled sets the remote values, as a change made outside Terraform would.
func (m *Mock) SetEnabled(internet, private bool) {
	m.Lock()
	defer m.Unlock()
	m.State["internetAccess"] = map[string]any{"isEnabled": internet}
	m.State["privateAccess"] = map[string]any{"isEnabled": private}
}

func (m *Mock) RegisterMocks() {
	m.CleanupMockState()
	for _, method := range []string{"GET", "PATCH", "POST", "DELETE"} {
		httpmock.RegisterResponder(method, endpoint, m.respond)
	}
}

func (m *Mock) RegisterErrorMocks() {
	m.RegisterMocks()
	m.RespondWith("GET", 403, "validate_error/error_403.json")
	m.RespondWith("PATCH", 403, "validate_error/error_403.json")
}

func (m *Mock) respond(q *http.Request) (*http.Response, error) {
	m.Lock()
	defer m.Unlock()
	m.Methods = append(m.Methods, q.Method)
	if o, ok := m.overrides[q.Method]; ok {
		data, err := loadFixture(o.fixture)
		if err != nil {
			return nil, err
		}
		resp := httpmock.NewBytesResponse(o.status, data)
		resp.Header.Set("Content-Type", "application/json")
		return resp, nil
	}
	switch q.Method {
	case "GET":
		resp, err := httpmock.NewJsonResponse(200, m.State)
		if err != nil {
			return nil, fmt.Errorf("encode mock state: %w", err)
		}
		return resp, nil
	case "PATCH":
		body, err := decode(q)
		if err != nil {
			return nil, err
		}
		if len(body) == 0 {
			return factories.ErrorResponse(400, "BadRequest", "Empty PATCH body")(q)
		}
		m.Patches = append(m.Patches, body)
		for k, v := range body {
			m.State[k] = v
		}
		return httpmock.NewStringResponse(204, ""), nil
	default:
		return factories.ErrorResponse(405, "MethodNotAllowed", "No create or delete operation")(q)
	}
}

func (m *Mock) CleanupMockState() {
	m.Lock()
	defer m.Unlock()
	m.Patches = nil
	m.Methods = nil
	m.overrides = map[string]override{}
	// The registry may activate this mock outside the package directory, where the fixture is absent.
	m.State = map[string]any{
		"internetAccess": map[string]any{"isEnabled": false},
		"privateAccess":  map[string]any{"isEnabled": false},
	}
	if data, err := loadFixture("validate_get/get_secure_enterprise_browser_config_success.json"); err == nil {
		var state map[string]any
		if json.Unmarshal(data, &state) == nil {
			delete(state, "@odata.context")
			m.State = state
		}
	}
}
