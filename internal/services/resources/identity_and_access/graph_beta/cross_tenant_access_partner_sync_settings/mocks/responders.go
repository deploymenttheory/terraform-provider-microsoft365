package mocks

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"github.com/jarcoal/httpmock"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
)

const (
	// MissingPartnerTenantID has no partner configuration, so its identity synchronization policy cannot be created.
	MissingPartnerTenantID = "00000000-0000-0000-0000-000000000404"

	// DeleteLagReads is how many GETs still return the policy after DELETE, as Graph does while the deletion propagates.
	DeleteLagReads = 2

	syncURLPattern = `=~^https://graph\.microsoft\.com/beta/policies/crossTenantAccessPolicy/partners/([^/]+)/identitySynchronization$`
)

// Request records one call to the identity synchronization endpoint.
type Request struct {
	Method   string
	TenantID string
	Body     map[string]any
	Status   int
}

var mockState struct {
	sync.Mutex
	policies   map[string]map[string]any
	deleteLag  map[string]int
	deletedAt  map[string]int
	missDelete map[string]bool
	requests   []Request
}

func init() {
	resetState()
	httpmock.RegisterNoResponder(httpmock.NewStringResponder(404, `{"error":{"code":"ResourceNotFound","message":"Resource not found"}}`))
	mocks.GlobalRegistry.Register("cross_tenant_access_partner_sync_settings", &CrossTenantAccessPartnerSyncSettingsMock{})
}

// CrossTenantAccessPartnerSyncSettingsMock emulates the Graph identity synchronization endpoint, including the
// behaviour recorded in tests/responses/validate_create/live_identity_sync_*.json.
type CrossTenantAccessPartnerSyncSettingsMock struct{}

var _ mocks.MockRegistrar = (*CrossTenantAccessPartnerSyncSettingsMock)(nil)

func resetState() {
	mockState.policies = make(map[string]map[string]any)
	mockState.deleteLag = make(map[string]int)
	mockState.deletedAt = make(map[string]int)
	mockState.missDelete = make(map[string]bool)
	mockState.requests = nil
}

func loadJSONResponse(filename string) (map[string]any, error) {
	jsonData, err := os.ReadFile(filepath.Join("tests", "responses", "validate_create", filename))
	if err != nil {
		return nil, fmt.Errorf("failed to load JSON response file %s: %w", filename, err)
	}
	var responseObj map[string]any
	if err := json.Unmarshal(jsonData, &responseObj); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}
	return responseObj, nil
}

func graphError(status int, code, message string) *http.Response {
	return httpmock.NewStringResponse(status, fmt.Sprintf(`{"error":{"code":"%s","message":"%s"}}`, code, message))
}

// groupSyncWithoutUserSync mirrors Graph, which rejects group sync unless user sync is allowed.
func groupSyncWithoutUserSync(policy map[string]any) bool {
	group, _ := policy["groupSyncInbound"].(map[string]any)
	user, _ := policy["userSyncInbound"].(map[string]any)
	return group["isSyncAllowed"] == true && user["isSyncAllowed"] != true
}

// missingSyncFlag reports a userSyncInbound or groupSyncInbound object without isSyncAllowed. Graph accepts it with 204
// but stores null in a non-nullable property, which breaks later reads (live_identity_sync_optional_bools.json), so the
// mock rejects it to make any regression fail.
func missingSyncFlag(body map[string]any) bool {
	for _, key := range []string{"userSyncInbound", "groupSyncInbound"} {
		if setting, ok := body[key].(map[string]any); ok {
			if _, set := setting["isSyncAllowed"]; !set {
				return true
			}
		}
	}
	return false
}

// deleting reports whether a DELETE is still propagating; Graph accepts a PUT during that window.
func deleting(tenantID string) bool {
	_, pending := mockState.deleteLag[tenantID]
	return pending
}

func record(method, tenantID string, body map[string]any, status int) {
	mockState.requests = append(mockState.requests, Request{Method: method, TenantID: tenantID, Body: body, Status: status})
}

func (m *CrossTenantAccessPartnerSyncSettingsMock) RegisterMocks() {
	mockState.Lock()
	resetState()
	mockState.Unlock()

	// PUT /policies/crossTenantAccessPolicy/partners/{tenantId}/identitySynchronization - create only
	httpmock.RegisterResponder("PUT", syncURLPattern, func(req *http.Request) (*http.Response, error) {
		tenantID := httpmock.MustGetSubmatch(req, 1)
		var body map[string]any
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			return graphError(400, "BadRequest", "Invalid request body"), nil
		}
		mockState.Lock()
		defer mockState.Unlock()
		switch {
		case missingSyncFlag(body):
			record("PUT", tenantID, body, 400)
			return graphError(400, "MockContractViolation", "isSyncAllowed is required in a sync object"), nil
		case tenantID == MissingPartnerTenantID:
			record("PUT", tenantID, body, 404)
			return graphError(404, "Directory_ObjectNotFound", "Unable to read the company information from the directory."), nil
		case mockState.policies[tenantID] != nil && !deleting(tenantID):
			record("PUT", tenantID, body, 409)
			return graphError(409, "Request_MultipleObjectsWithSameKeyValue", "A conflicting object is present in the directory."), nil
		case groupSyncWithoutUserSync(body):
			record("PUT", tenantID, body, 400)
			return graphError(400, "Request_BadRequest", "Group sync is not allowed without User sync."), nil
		}
		policy, err := loadJSONResponse("get_partner_sync_settings_success.json")
		if err != nil {
			return graphError(500, "InternalServerError", err.Error()), nil
		}
		delete(policy, "@odata.context")
		policy["userSyncInbound"] = nil
		maps.Copy(policy, body)
		policy["tenantId"] = tenantID
		mockState.policies[tenantID] = policy
		delete(mockState.deleteLag, tenantID)
		record("PUT", tenantID, body, 204)
		return httpmock.NewStringResponse(204, ""), nil
	})

	// PATCH /policies/crossTenantAccessPolicy/partners/{tenantId}/identitySynchronization - merge, null clears
	httpmock.RegisterResponder("PATCH", syncURLPattern, func(req *http.Request) (*http.Response, error) {
		tenantID := httpmock.MustGetSubmatch(req, 1)
		var body map[string]any
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			return graphError(400, "BadRequest", "Invalid request body"), nil
		}
		mockState.Lock()
		defer mockState.Unlock()
		if missingSyncFlag(body) {
			record("PATCH", tenantID, body, 400)
			return graphError(400, "MockContractViolation", "isSyncAllowed is required in a sync object"), nil
		}
		policy := mockState.policies[tenantID]
		if policy == nil {
			record("PATCH", tenantID, body, 404)
			return graphError(404, "Directory_ObjectNotFound", "Unable to read the company information from the directory."), nil
		}
		merged := maps.Clone(policy)
		maps.Copy(merged, body)
		if groupSyncWithoutUserSync(merged) {
			record("PATCH", tenantID, body, 400)
			return graphError(400, "Request_BadRequest", "Group sync is not allowed without User sync."), nil
		}
		mockState.policies[tenantID] = merged
		record("PATCH", tenantID, body, 204)
		return httpmock.NewStringResponse(204, ""), nil
	})

	// GET /policies/crossTenantAccessPolicy/partners/{tenantId}/identitySynchronization
	httpmock.RegisterResponder("GET", syncURLPattern, func(req *http.Request) (*http.Response, error) {
		tenantID := httpmock.MustGetSubmatch(req, 1)
		mockState.Lock()
		defer mockState.Unlock()
		policy := mockState.policies[tenantID]
		if policy == nil {
			record("GET", tenantID, nil, 404)
			return graphError(404, "Directory_ObjectNotFound", "Unable to read the company information from the directory."), nil
		}
		if lag, deleting := mockState.deleteLag[tenantID]; deleting {
			if lag == 0 {
				delete(mockState.policies, tenantID)
				delete(mockState.deleteLag, tenantID)
				record("GET", tenantID, nil, 404)
				return graphError(404, "Directory_ObjectNotFound", "Unable to read the company information from the directory."), nil
			}
			mockState.deleteLag[tenantID] = lag - 1
		}
		record("GET", tenantID, nil, 200)
		return httpmock.NewJsonResponse(200, policy)
	})

	// DELETE /policies/crossTenantAccessPolicy/partners/{tenantId}/identitySynchronization - propagates after DeleteLagReads GETs
	httpmock.RegisterResponder("DELETE", syncURLPattern, func(req *http.Request) (*http.Response, error) {
		tenantID := httpmock.MustGetSubmatch(req, 1)
		mockState.Lock()
		defer mockState.Unlock()
		if mockState.missDelete[tenantID] {
			// Live behaviour: DELETE returned 404 while GET kept returning the policy (live_identity_sync_optional_bools.json, 21b).
			delete(mockState.missDelete, tenantID)
			record("DELETE", tenantID, nil, 404)
			return graphError(404, "Directory_ObjectNotFound", "Unable to read the company information from the directory."), nil
		}
		if mockState.policies[tenantID] == nil {
			record("DELETE", tenantID, nil, 404)
			return graphError(404, "Directory_ObjectNotFound", "Unable to read the company information from the directory."), nil
		}
		mockState.deleteLag[tenantID] = DeleteLagReads
		mockState.deletedAt[tenantID] = len(mockState.requests)
		record("DELETE", tenantID, nil, 204)
		return httpmock.NewStringResponse(204, ""), nil
	})
}

func (m *CrossTenantAccessPartnerSyncSettingsMock) RegisterErrorMocks() {
	mockState.Lock()
	resetState()
	mockState.Unlock()

	forbidden := httpmock.NewStringResponder(403, `{"error":{"code":"Authorization_RequestDenied","message":"Insufficient privileges to complete the operation."}}`)
	for _, method := range []string{"GET", "PUT", "PATCH", "DELETE"} {
		httpmock.RegisterResponder(method, syncURLPattern, forbidden)
	}
}

// CleanupMockState resets the emulated policies and the request log.
func (m *CrossTenantAccessPartnerSyncSettingsMock) CleanupMockState() {
	mockState.Lock()
	defer mockState.Unlock()
	resetState()
}

// SeedPolicy stores a policy as if it had been created outside Terraform.
func (m *CrossTenantAccessPartnerSyncSettingsMock) SeedPolicy(tenantID string, policy map[string]any) {
	mockState.Lock()
	defer mockState.Unlock()
	seeded := maps.Clone(policy)
	seeded["tenantId"] = tenantID
	mockState.policies[tenantID] = seeded
}

// MissNextDelete makes the next DELETE for the tenant return 404 without removing the policy.
func (m *CrossTenantAccessPartnerSyncSettingsMock) MissNextDelete(tenantID string) {
	mockState.Lock()
	defer mockState.Unlock()
	mockState.missDelete[tenantID] = true
}

// Requests returns the recorded calls with the given method, in order.
func (m *CrossTenantAccessPartnerSyncSettingsMock) Requests(method string) []Request {
	mockState.Lock()
	defer mockState.Unlock()
	var matched []Request
	for _, request := range mockState.requests {
		if request.Method == method {
			matched = append(matched, request)
		}
	}
	return matched
}

// ReadsAfterDelete returns the statuses of the GETs made after the last DELETE of the tenant's policy.
func (m *CrossTenantAccessPartnerSyncSettingsMock) ReadsAfterDelete(tenantID string) []int {
	mockState.Lock()
	defer mockState.Unlock()
	start, deleted := mockState.deletedAt[tenantID]
	if !deleted {
		return nil
	}
	var statuses []int
	for _, request := range mockState.requests[start:] {
		if request.Method == "GET" && request.TenantID == tenantID {
			statuses = append(statuses, request.Status)
		}
	}
	return statuses
}
