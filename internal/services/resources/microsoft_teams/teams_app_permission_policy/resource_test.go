package teamsAdminAPIMicrosoftTeamsTeamsAppPermissionPolicy_test

import (
	"fmt"
	"io"
	"net/http"
	"sync"
	"testing"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
	teamspolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/microsoft_teams/teams_app_permission_policy"
	"github.com/hashicorp/terraform-plugin-framework/path"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const resourceAddress = teamspolicy.ResourceName + ".test"

func TestUnitTeamsAppPermissionPolicyLifecycle(t *testing.T) {
	httpmock.Activate()
	t.Cleanup(httpmock.DeactivateAndReset)

	const policyPath = "/Skype.Policy/configurations/TeamsAppPermissionPolicy"
	const taggedPath = policyPath + "/configuration/Tag%3Afixture-policy"
	const initial = `{"Identity":"Tag:fixture-policy","Description":"Initial","DefaultCatalogAppsType":"AllowedAppList","DefaultCatalogApps":[{"Id":"app-b"},{"Id":"app-a"},{"Id":"app-a"}],"GlobalCatalogApps":[{"Id":"third-party"}],"PrivateCatalogApps":[]}`
	const updated = `{"Identity":"Tag:fixture-policy","Description":"Updated","DefaultCatalogAppsType":"AllowedAppList","DefaultCatalogApps":[],"GlobalCatalogApps":[{"Id":"third-party"}],"PrivateCatalogApps":[]}`
	var (
		mu                                    sync.Mutex
		snapshot                              string
		createCount, updateCount, deleteCount int
		updatePending                         bool
	)
	httpmock.RegisterNoResponder(func(req *http.Request) (*http.Response, error) {
		mu.Lock()
		defer mu.Unlock()
		assert.Equal(t, "api.interfaces.records.teams.microsoft.com", req.URL.Host)
		assert.Equal(t, "Bearer mock-access-token", req.Header.Get("Authorization"))
		if req.Method == http.MethodPost || (req.Method == http.MethodGet && req.URL.Path == policyPath) {
			assert.Equal(t, policyPath, req.URL.EscapedPath())
		} else {
			assert.Equal(t, taggedPath, req.URL.EscapedPath())
		}
		if req.Body != nil {
			defer req.Body.Close()
		}
		switch req.Method {
		case http.MethodPost:
			createCount++
			assert.Equal(t, "New-CsTeamsAppPermissionPolicy", req.Header.Get("X-MS-CmdletName"))
			body, err := io.ReadAll(req.Body)
			if err != nil {
				return nil, err
			}
			assert.JSONEq(t, `{"Identity":"fixture-policy","Description":"Initial","DefaultCatalogAppsType":"AllowedAppList","DefaultCatalogApps":[{"Identity":null,"Id":"app-a"},{"Identity":null,"Id":"app-b"}]}`, string(body))
			snapshot = initial
			return teamsResponse(http.StatusCreated, ""), nil
		case http.MethodGet:
			assert.Equal(t, "Get-CsTeamsAppPermissionPolicy", req.Header.Get("X-MS-CmdletName"))
			if req.URL.Path == policyPath {
				return teamsResponse(http.StatusOK, "["+snapshot+"]"), nil
			}
			if snapshot == "" {
				return teamsResponse(http.StatusNotFound, `{"code":"NotFound"}`), nil
			}
			if updatePending {
				updatePending = false
				return teamsResponse(http.StatusOK, initial), nil
			}
			return teamsResponse(http.StatusOK, snapshot), nil
		case http.MethodPatch:
			updateCount++
			assert.Equal(t, "Set-CsTeamsAppPermissionPolicy", req.Header.Get("X-MS-CmdletName"))
			body, err := io.ReadAll(req.Body)
			if err != nil {
				return nil, err
			}
			assert.JSONEq(t, `{"Identity":"Tag:fixture-policy","Description":"Updated","DefaultCatalogApps":[]}`, string(body))
			snapshot, updatePending = updated, true
			return teamsResponse(http.StatusNoContent, ""), nil
		case http.MethodDelete:
			deleteCount++
			assert.Equal(t, "Remove-CsTeamsAppPermissionPolicy", req.Header.Get("X-MS-CmdletName"))
			body, err := io.ReadAll(req.Body)
			if err != nil {
				return nil, err
			}
			assert.JSONEq(t, `{"Identity":"Tag:fixture-policy"}`, string(body))
			snapshot = ""
			return teamsResponse(http.StatusNoContent, ""), nil
		default:
			return nil, fmt.Errorf("unexpected Teams request method %s", req.Method)
		}
	})

	updatedConfig := policyConfig("fixture-policy", "Updated", "[]")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		CheckDestroy: func(_ *terraform.State) error {
			mu.Lock()
			defer mu.Unlock()
			if snapshot != "" || createCount != 1 || updateCount != 1 || deleteCount != 1 {
				return fmt.Errorf("expected one create, update and delete and an absent policy, got %d, %d, %d", createCount, updateCount, deleteCount)
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: policyConfig("fixture-policy", "Initial", `["app-b", "app-a"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceAddress, "id", "Tag:fixture-policy"),
					resource.TestCheckResourceAttr(resourceAddress, "default_catalog_apps.#", "2"),
					resource.TestCheckResourceAttr(resourceAddress, "global_catalog_apps.#", "1"),
					resource.TestCheckResourceAttr(resourceAddress, "timeouts.read", "30s"),
				),
			},
			{Config: policyConfig("fixture-policy", "Initial", `["app-a", "app-b"]`), PlanOnly: true},
			{
				Config: updatedConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceAddress, "description", "Updated"),
					resource.TestCheckResourceAttr(resourceAddress, "default_catalog_apps.#", "0"),
					resource.TestCheckResourceAttr(resourceAddress, "global_catalog_apps.#", "1"),
				),
			},
			{ResourceName: resourceAddress, ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"timeouts"}},
		},
	})
}

func TestUnitTeamsAppPermissionPolicyReadAndDeleteStatus(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
	}{
		{name: "not found", status: http.StatusNotFound},
		{name: "forbidden", status: http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			transport := httpmock.NewMockTransport()
			transport.RegisterNoResponder(func(*http.Request) (*http.Response, error) {
				return teamsResponse(tc.status, ""), nil
			})
			policyResource := teamspolicy.NewTeamsAppPermissionPolicyResource().(*teamspolicy.TeamsAppPermissionPolicyResource)
			var configure frameworkresource.ConfigureResponse
			policyResource.Configure(ctx, frameworkresource.ConfigureRequest{
				ProviderData: client.NewMockGraphClients(&http.Client{Transport: transport}),
			}, &configure)
			require.False(t, configure.Diagnostics.HasError())
			var schema frameworkresource.SchemaResponse
			policyResource.Schema(ctx, frameworkresource.SchemaRequest{}, &schema)
			state := tfsdk.State{Schema: schema.Schema, Raw: tftypes.NewValue(schema.Schema.Type().TerraformType(ctx), nil)}
			require.False(t, state.SetAttribute(ctx, path.Root("name"), "fixture-policy").HasError())
			require.False(t, state.SetAttribute(ctx, path.Root("id"), "Tag:fixture-policy").HasError())

			readResponse := frameworkresource.ReadResponse{State: state}
			policyResource.Read(ctx, frameworkresource.ReadRequest{State: state}, &readResponse)
			deleteResponse := frameworkresource.DeleteResponse{State: state}
			policyResource.Delete(ctx, frameworkresource.DeleteRequest{State: state}, &deleteResponse)

			missing := tc.status == http.StatusNotFound
			require.Equal(t, missing, readResponse.State.Raw.IsNull())
			require.Equal(t, missing, deleteResponse.State.Raw.IsNull())
			require.Equal(t, !missing, readResponse.Diagnostics.HasError())
			require.Equal(t, !missing, deleteResponse.Diagnostics.HasError())
			require.Equal(t, 2, transport.GetTotalCallCount())
		})
	}
}

func teamsResponse(status int, body string) *http.Response {
	response := httpmock.NewStringResponse(status, body)
	response.Header.Set("Content-Type", "application/json")
	return response
}

func policyConfig(name, description, apps string) string {
	return fmt.Sprintf(`
resource "%s" "test" {
  name                      = %q
  description               = %q
  default_catalog_apps_type = "AllowedAppList"
  default_catalog_apps      = %s
  timeouts = {
    read = "30s"
  }
}
`, teamspolicy.ResourceName, name, description, apps)
}
