package mocks

import (
	"encoding/json"
	"maps"
	"net/http"
	"strings"
	"sync"

	"github.com/jarcoal/httpmock"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
)

// ApplicationID is the application the unit test configurations publish.
const ApplicationID = "11111111-1111-1111-1111-111111111111"

const applicationPattern = `=~^https://graph\.microsoft\.com/beta/applications/[0-9a-fA-F-]{36}$`

var mockState struct {
	sync.Mutex
	applications map[string]map[string]any
	patches      []map[string]any
}

func init() {
	mockState.applications = make(map[string]map[string]any)
	mocks.GlobalRegistry.Register("application_on_premises_publishing", &OnPremisesPublishingMock{})
}

// OnPremisesPublishingMock serves GET and PATCH /applications/{id}, merging each PATCH into the stored onPremisesPublishing.
type OnPremisesPublishingMock struct{}

var _ mocks.MockRegistrar = (*OnPremisesPublishingMock)(nil)

func (m *OnPremisesPublishingMock) RegisterMocks() {
	mockState.Lock()
	mockState.applications = map[string]map[string]any{
		ApplicationID: {"id": ApplicationID, "onPremisesPublishing": map[string]any{}},
	}
	mockState.patches = nil
	mockState.Unlock()

	httpmock.RegisterResponder("GET", applicationPattern, func(req *http.Request) (*http.Response, error) {
		mockState.Lock()
		defer mockState.Unlock()
		application, exists := mockState.applications[applicationIDFromPath(req)]
		if !exists {
			return httpmock.NewStringResponse(404, `{"error":{"code":"Request_ResourceNotFound","message":"Application not found"}}`), nil
		}
		return httpmock.NewJsonResponse(200, application)
	})

	httpmock.RegisterResponder("PATCH", applicationPattern, func(req *http.Request) (*http.Response, error) {
		var body map[string]any
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			return httpmock.NewStringResponse(400, `{"error":{"code":"BadRequest","message":"Invalid request body"}}`), nil
		}
		mockState.Lock()
		defer mockState.Unlock()
		application, exists := mockState.applications[applicationIDFromPath(req)]
		if !exists {
			return httpmock.NewStringResponse(404, `{"error":{"code":"Request_ResourceNotFound","message":"Application not found"}}`), nil
		}
		mockState.patches = append(mockState.patches, body)
		switch published := body["onPremisesPublishing"].(type) {
		case nil:
			application["onPremisesPublishing"] = nil
		case map[string]any:
			stored, _ := application["onPremisesPublishing"].(map[string]any)
			if stored == nil {
				stored = map[string]any{}
			}
			maps.Copy(stored, published)
			application["onPremisesPublishing"] = stored
		}
		return httpmock.NewStringResponse(204, ""), nil
	})
}

func (m *OnPremisesPublishingMock) RegisterErrorMocks() {
	httpmock.RegisterResponder("GET", applicationPattern, httpmock.NewStringResponder(400, `{"error":{"code":"BadRequest","message":"Invalid request"}}`))
	httpmock.RegisterResponder("PATCH", applicationPattern, httpmock.NewStringResponder(400, `{"error":{"code":"BadRequest","message":"Invalid request"}}`))
}

func (m *OnPremisesPublishingMock) CleanupMockState() {
	mockState.Lock()
	mockState.applications = make(map[string]map[string]any)
	mockState.patches = nil
	mockState.Unlock()
}

// Patches returns the onPremisesPublishing object of every PATCH received, in order (nil for a PATCH that cleared it).
func (m *OnPremisesPublishingMock) Patches() []map[string]any {
	mockState.Lock()
	defer mockState.Unlock()
	result := make([]map[string]any, 0, len(mockState.patches))
	for _, body := range mockState.patches {
		published, _ := body["onPremisesPublishing"].(map[string]any)
		result = append(result, published)
	}
	return result
}

func applicationIDFromPath(req *http.Request) string {
	parts := strings.Split(req.URL.Path, "/")
	return parts[len(parts)-1]
}
