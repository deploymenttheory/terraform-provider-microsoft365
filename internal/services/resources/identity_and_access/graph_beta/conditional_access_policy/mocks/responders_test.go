package mocks

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNullAgentPrincipalListResponse_MatchesLiveGraphValidation(t *testing.T) {
	for _, tc := range []struct {
		name    string
		clients map[string]any
		reject  bool
	}{
		{name: "omitted_client_applications"},
		{name: "omitted_agent_lists", clients: map[string]any{"includeServicePrincipals": []any{"ServicePrincipalsInMyTenant"}}},
		{name: "empty_agent_lists", clients: map[string]any{"includeAgentIdServicePrincipals": []any{}, "excludeAgentIdServicePrincipals": []any{}}},
		{name: "configured_agent_lists", clients: map[string]any{"includeAgentIdServicePrincipals": []any{"All"}}},
		{name: "include_null", clients: map[string]any{"includeAgentIdServicePrincipals": nil}, reject: true},
		{name: "exclude_null", clients: map[string]any{"excludeAgentIdServicePrincipals": nil}, reject: true},
		{name: "both_null", clients: map[string]any{"includeAgentIdServicePrincipals": nil, "excludeAgentIdServicePrincipals": nil}, reject: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := map[string]any{"conditions": map[string]any{"clientApplications": tc.clients}}
			response := nullAgentPrincipalListResponse(request)
			if !tc.reject {
				require.Nil(t, response, "passing this schema check does not imply authorization or licensing")
				return
			}
			require.NotNil(t, response)
			defer response.Body.Close()
			require.Equal(t, http.StatusBadRequest, response.StatusCode)
			var payload map[string]any
			require.NoError(t, json.NewDecoder(response.Body).Decode(&payload))
			errorBody := payload["error"].(map[string]any)
			require.Equal(t, "BadRequest", errorBody["code"])
			require.Contains(t, errorBody["innerError"].(map[string]any)["message"], "1007:")
		})
	}
}
