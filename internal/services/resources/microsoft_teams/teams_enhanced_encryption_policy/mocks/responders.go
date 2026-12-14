package mocks

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/jarcoal/httpmock"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	commonmocks "github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
)

const (
	policyEndpoint = "https://api.interfaces.records.teams.microsoft.com/Skype.Policy/configurations/TeamsEnhancedEncryptionPolicy"
	policyURL      = policyEndpoint + "/configuration/Tag:fixture-policy"
)

// TeamsEnhancedEncryptionPolicyMock simulates the lifecycle of the custom policy in the unit fixtures.
type TeamsEnhancedEncryptionPolicyMock struct {
	mu       sync.Mutex
	current  map[string]any
	previous map[string]any
}

var _ commonmocks.MockRegistrar = (*TeamsEnhancedEncryptionPolicyMock)(nil)

func init() {
	commonmocks.GlobalRegistry.Register("teams_enhanced_encryption_policy", &TeamsEnhancedEncryptionPolicyMock{})
}

// RegisterMocks installs the SDK endpoints exercised by the Terraform lifecycle.
func (m *TeamsEnhancedEncryptionPolicyMock) RegisterMocks() {
	m.CleanupMockState()
	commonmocks.RegisterTeamsAdminServiceDiscovery()
	const notFound = `{"code":"NotFound","message":"Policy does not exist."}`

	httpmock.RegisterResponder(http.MethodPost, policyEndpoint, func(req *http.Request) (*http.Response, error) {
		payload := map[string]any{}
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
			return nil, fmt.Errorf("decode Teams policy create: %w", err)
		}

		fixture, err := helpers.ParseJSONFile("../tests/responses/validate_create/post_teams_policy.json")
		if err != nil {
			return nil, fmt.Errorf("load Teams policy create fixture: %w", err)
		}
		var created map[string]any
		if err := json.Unmarshal([]byte(fixture), &created); err != nil {
			return nil, fmt.Errorf("decode Teams policy create fixture: %w", err)
		}
		delete(payload, "Identity")
		for field, value := range payload {
			created[field] = value
		}

		m.mu.Lock()
		defer m.mu.Unlock()
		m.current = created
		return httpmock.NewStringResponse(http.StatusCreated, ""), nil
	})

	httpmock.RegisterResponder(http.MethodGet, policyEndpoint, func(_ *http.Request) (*http.Response, error) {
		m.mu.Lock()
		defer m.mu.Unlock()
		policies := []map[string]any{}
		if m.current != nil {
			policies = append(policies, m.current)
		}
		return httpmock.NewJsonResponse(http.StatusOK, policies)
	})

	httpmock.RegisterResponder(http.MethodGet, policyURL, func(_ *http.Request) (*http.Response, error) {
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.current == nil {
			return httpmock.NewStringResponse(http.StatusNotFound, notFound), nil
		}
		if m.previous != nil {
			stale := m.previous
			m.previous = nil
			response, err := httpmock.NewJsonResponse(http.StatusOK, stale)
			if err != nil {
				return nil, fmt.Errorf("encode stale Teams policy response: %w", err)
			}
			return response, nil
		}
		response, err := httpmock.NewJsonResponse(http.StatusOK, m.current)
		if err != nil {
			return nil, fmt.Errorf("encode Teams policy response: %w", err)
		}
		return response, nil
	})

	httpmock.RegisterResponder(http.MethodPut, policyURL, func(req *http.Request) (*http.Response, error) {
		payload := map[string]any{}
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
			return nil, fmt.Errorf("decode Teams policy update: %w", err)
		}

		m.mu.Lock()
		defer m.mu.Unlock()
		if m.current == nil {
			return httpmock.NewStringResponse(http.StatusNotFound, notFound), nil
		}
		m.previous = m.current
		m.current = make(map[string]any, len(m.previous))
		for field, value := range m.previous {
			m.current[field] = value
		}
		for field, value := range payload {
			m.current[field] = value
		}
		return httpmock.NewStringResponse(http.StatusNoContent, ""), nil
	})

	httpmock.RegisterResponder(http.MethodDelete, policyURL, func(_ *http.Request) (*http.Response, error) {
		m.CleanupMockState()
		return httpmock.NewStringResponse(http.StatusNoContent, ""), nil
	})
}

// RegisterErrorMocks installs the permission-denied create response.
func (m *TeamsEnhancedEncryptionPolicyMock) RegisterErrorMocks() {
	commonmocks.RegisterTeamsAdminServiceDiscovery()
	body, err := helpers.ParseJSONFile("../tests/responses/validate_error/post_teams_policy_forbidden.json")
	if err != nil {
		panic(err)
	}
	httpmock.RegisterResponder(http.MethodPost, policyEndpoint, httpmock.NewStringResponder(http.StatusForbidden, body))
}

// CleanupMockState resets the unit-test policy and pending read-back responses.
func (m *TeamsEnhancedEncryptionPolicyMock) CleanupMockState() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.current = nil
	m.previous = nil
}
