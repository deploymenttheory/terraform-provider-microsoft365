package client

import (
	"context"
	"net/http"
	"testing"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/require"
)

type teamsTestCredential struct {
	options policy.TokenRequestOptions
}

func (c *teamsTestCredential) GetToken(ctx context.Context, options policy.TokenRequestOptions) (azcore.AccessToken, error) {
	c.options = options
	return (&MockCredential{}).GetToken(ctx, options)
}

func TestUnitTeamsClientRequestsTeamsToken(t *testing.T) {
	const tenant = "00000000-0000-4000-8000-000000000001"
	credential := &teamsTestCredential{}
	transport := httpmock.NewMockTransport()
	transport.RegisterNoResponder(httpmock.NewStringResponder(http.StatusNotFound, ""))
	sdk, err := newTeamsSDKClient(tenant, "app-id", credential, msteams.WithTransport(transport))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sdk.Close()) })

	_, _, err = sdk.TeamsAdminAPI.TeamsAppPermissionPolicies.GetById(t.Context(), "Tag:example")
	require.Error(t, err)
	require.Equal(t, tenant, credential.options.TenantID)
	require.Equal(t, []string{auth.TeamsAdminAudience + "/.default"}, credential.options.Scopes)
}

func TestUnitTeamsClientUnsupportedConfigurationIsResourceLocal(t *testing.T) {
	for _, data := range []ProviderData{
		{Cloud: "gcc", AuthMethod: "client_secret"},
		{Cloud: "public", AuthMethod: "managed_identity"},
	} {
		clients := &GraphClients{TeamsClient: NewTeamsClient(t.Context(), &data, &MockCredential{})}
		var response resource.ConfigureResponse
		sdk := SetTeamsClientForResource(t.Context(), resource.ConfigureRequest{ProviderData: clients}, &response, "example")
		require.Nil(t, sdk)
		require.True(t, response.Diagnostics.HasError())
		require.Contains(t, response.Diagnostics.Errors()[0].Detail(), "public cloud, client secret or certificate")
	}
}
