package mocks

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"

	"github.com/jarcoal/httpmock"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
)

const (
	DefaultConnectorGroupID = "d45b8113-f74e-478b-8f6b-d94458a8f6f1"
	OtherConnectorGroupID   = "11111111-1111-1111-1111-111111111111"

	collectionURL = `=~^https://graph\.microsoft\.com/beta/onPremisesPublishingProfiles/applicationProxy/connectorGroups$`
	itemURL       = `=~^https://graph\.microsoft\.com/beta/onPremisesPublishingProfiles/applicationProxy/connectorGroups/[0-9a-fA-F-]{36}$`
	notFound      = `{"error":{"code":"ConnectorGroup_NotFound","message":"ConnectorGroup not found."}}`
)

var mockState struct {
	sync.Mutex
	connectorGroups map[string]map[string]any
}

func init() {
	mocks.GlobalRegistry.Register("on_premises_default_connector_group", &OnPremisesDefaultConnectorGroupMock{})
}

type OnPremisesDefaultConnectorGroupMock struct{}

var _ mocks.MockRegistrar = (*OnPremisesDefaultConnectorGroupMock)(nil)

func jsonResponse(status int, body any) *http.Response {
	resp, _ := httpmock.NewJsonResponse(status, body)
	return resp
}

func errorResponse(status int, body string) *http.Response {
	resp := httpmock.NewStringResponse(status, body)
	resp.Header.Set("Content-Type", "application/json")
	return resp
}

func (m *OnPremisesDefaultConnectorGroupMock) RegisterMocks() {
	mockState.Lock()
	mockState.connectorGroups = map[string]map[string]any{
		DefaultConnectorGroupID: {"id": DefaultConnectorGroupID, "name": "Default", "connectorGroupType": "applicationProxy", "isDefault": true, "region": "japan"},
		OtherConnectorGroupID:   {"id": OtherConnectorGroupID, "name": "unit-test-connector-group", "connectorGroupType": "applicationProxy", "isDefault": false, "region": "nam"},
	}
	mockState.Unlock()

	httpmock.RegisterResponder("GET", collectionURL, func(*http.Request) (*http.Response, error) {
		mockState.Lock()
		defer mockState.Unlock()
		value := make([]any, 0, len(mockState.connectorGroups))
		for _, id := range []string{OtherConnectorGroupID, DefaultConnectorGroupID} {
			if group, ok := mockState.connectorGroups[id]; ok {
				value = append(value, group)
			}
		}
		return jsonResponse(200, map[string]any{"value": value}), nil
	})

	httpmock.RegisterResponder("GET", itemURL, func(req *http.Request) (*http.Response, error) {
		id := req.URL.Path[strings.LastIndex(req.URL.Path, "/")+1:]
		mockState.Lock()
		defer mockState.Unlock()
		// Graph returns 404 for uppercase IDs.
		group, ok := mockState.connectorGroups[id]
		if !ok {
			return errorResponse(404, notFound), nil
		}
		return jsonResponse(200, group), nil
	})

	httpmock.RegisterResponder("PATCH", itemURL, func(req *http.Request) (*http.Response, error) {
		id := req.URL.Path[strings.LastIndex(req.URL.Path, "/")+1:]
		var body map[string]any
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			return errorResponse(400, `{"error":{"code":"BadRequest","message":"Invalid request body"}}`), nil
		}
		mockState.Lock()
		defer mockState.Unlock()
		group, ok := mockState.connectorGroups[id]
		if !ok {
			return errorResponse(404, notFound), nil
		}
		for key, value := range body {
			group[key] = value
		}
		return httpmock.NewStringResponse(204, ""), nil
	})

	// The resource must never delete the default connector group.
	httpmock.RegisterResponder("DELETE", itemURL, func(*http.Request) (*http.Response, error) {
		return errorResponse(500, `{"error":{"code":"UnexpectedDelete","message":"DELETE must not be sent."}}`), nil
	})
}

// RegisterNoDefaultMocks makes the collection return only a non-default connector group.
func (m *OnPremisesDefaultConnectorGroupMock) RegisterNoDefaultMocks() {
	m.RegisterMocks()
	mockState.Lock()
	delete(mockState.connectorGroups, DefaultConnectorGroupID)
	mockState.Unlock()
}

func (m *OnPremisesDefaultConnectorGroupMock) RegisterErrorMocks() {
	httpmock.RegisterResponder("GET", collectionURL, httpmock.NewStringResponder(403, `{"error":{"code":"Forbidden","message":"Forbidden"}}`))
}

func (m *OnPremisesDefaultConnectorGroupMock) CleanupMockState() {
	mockState.Lock()
	mockState.connectorGroups = make(map[string]map[string]any)
	mockState.Unlock()
}

// DefaultConnectorGroup returns a copy of the mocked default connector group, or nil if it is gone.
func DefaultConnectorGroup() map[string]any {
	mockState.Lock()
	defer mockState.Unlock()
	group, ok := mockState.connectorGroups[DefaultConnectorGroupID]
	if !ok {
		return nil
	}
	out := make(map[string]any, len(group))
	for k, v := range group {
		out[k] = v
	}
	return out
}
