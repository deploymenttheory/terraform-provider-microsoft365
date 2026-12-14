package mocks

import (
	"net/http"

	"github.com/jarcoal/httpmock"
)

// RegisterTeamsAdminServiceDiscovery supplies forest discovery for Teams ConfigAPI unit tests.
func RegisterTeamsAdminServiceDiscovery() {
	const discoveryURL = "https://api.interfaces.records.teams.microsoft.com/Teams.Tenant/serviceDiscovery"
	const discovery = `{
		"Endpoints": {
			"ConfigApiEndpoint": "api.interfaces.records.teams.microsoft.com",
			"AdminServiceEndpoint": "admin.example.invalid"
		},
		"Headers": {
			"X-MS-Forest": "gb1"
		}
	}`
	httpmock.RegisterResponder(http.MethodGet, discoveryURL, httpmock.NewStringResponder(http.StatusOK, discovery))
}
