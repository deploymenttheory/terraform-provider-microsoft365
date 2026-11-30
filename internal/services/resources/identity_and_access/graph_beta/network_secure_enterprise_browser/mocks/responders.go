package mocks

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"

	"github.com/jarcoal/httpmock"

	common "github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
)

const endpoint = "https://graph.microsoft.com/beta/networkAccess/secureEnterpriseBrowserConfig"

type Mock struct {
	sync.Mutex
	State   map[string]any
	Patches []map[string]any
}

var _ common.MockRegistrar = (*Mock)(nil)

func init() { common.GlobalRegistry.Register("network_secure_enterprise_browser", &Mock{}) }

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

func (m *Mock) RegisterMocks() {
	m.CleanupMockState()
	httpmock.RegisterResponder("GET", endpoint, func(_ *http.Request) (*http.Response, error) {
		m.Lock()
		defer m.Unlock()
		return httpmock.NewJsonResponse(200, m.State)
	})
	httpmock.RegisterResponder("PATCH", endpoint, func(q *http.Request) (*http.Response, error) {
		body, err := decode(q)
		if err != nil {
			return nil, err
		}
		m.Lock()
		defer m.Unlock()
		m.Patches = append(m.Patches, body)
		for k, v := range body {
			m.State[k] = v
		}
		return httpmock.NewStringResponse(204, ""), nil
	})
}

func (m *Mock) RegisterErrorMocks() {
	for _, method := range []string{"GET", "PATCH"} {
		httpmock.RegisterResponder(method, endpoint, httpmock.NewStringResponder(403, `{"error":{"code":"Forbidden","message":"Synthetic denied request"}}`))
	}
}

func (m *Mock) CleanupMockState() {
	m.Lock()
	defer m.Unlock()
	m.Patches = nil
	m.State = map[string]any{
		"internetAccess": map[string]any{"isEnabled": false},
		"privateAccess":  map[string]any{"isEnabled": false},
	}
}
