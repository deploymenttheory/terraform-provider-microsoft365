package graphBetaNetworkSecureEnterpriseBrowser

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/microsoft/kiota-abstractions-go/authentication"
	kiotahttp "github.com/microsoft/kiota-http-go"
	msgraphbetasdk "github.com/microsoftgraph/msgraph-beta-sdk-go"
	"github.com/stretchr/testify/require"
)

func testModel(internet, private bool) NetworkSecureEnterpriseBrowserResourceModel {
	return NetworkSecureEnterpriseBrowserResourceModel{
		ID:             types.StringValue(singletonID),
		InternetAccess: &AccessResourceModel{IsEnabled: types.BoolValue(internet)},
		PrivateAccess:  &AccessResourceModel{IsEnabled: types.BoolValue(private)},
		Timeouts: timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
			"create": types.StringType, "read": types.StringType, "update": types.StringType, "delete": types.StringType,
		})},
	}
}

func testState(t *testing.T, r *NetworkSecureEnterpriseBrowserResource, m NetworkSecureEnterpriseBrowserResourceModel) tfsdk.State {
	t.Helper()
	var s resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &s)
	state := tfsdk.State{Schema: s.Schema}
	require.False(t, state.Set(context.Background(), m).HasError())
	return state
}

func testClient(t *testing.T, h http.HandlerFunc) *NetworkSecureEnterpriseBrowserResource {
	t.Helper()
	server := httptest.NewServer(h)
	t.Cleanup(server.Close)
	a, err := kiotahttp.NewNetHttpRequestAdapter(&authentication.AnonymousAuthenticationProvider{})
	require.NoError(t, err)
	a.SetBaseUrl(server.URL)
	r := NewNetworkSecureEnterpriseBrowserResource().(*NetworkSecureEnterpriseBrowserResource)
	r.client = msgraphbetasdk.NewGraphServiceClient(a)
	return r
}

func respond(t *testing.T, w http.ResponseWriter, code int, body string) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if body != "" {
		_, err := io.WriteString(w, body)
		require.NoError(t, err)
	}
}

func TestUnitResourceNetworkSecureEnterpriseBrowser_10_ReadErrorsPreserveState(t *testing.T) {
	for _, code := range []int{400, 401, 403, 404} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			r := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
				respond(t, w, code, `{"error":{"code":"test","message":"synthetic error"}}`)
			})
			state := testState(t, r, testModel(true, false))
			resp := resource.ReadResponse{State: state}
			r.Read(context.Background(), resource.ReadRequest{State: state}, &resp)
			require.True(t, resp.Diagnostics.HasError())
			require.True(t, state.Raw.Equal(resp.State.Raw))
		})
	}
}

func TestUnitResourceNetworkSecureEnterpriseBrowser_11_InvalidResponsePreservesState(t *testing.T) {
	for _, body := range []string{`{}`, `null`, ``, `{"internetAccess":{"isEnabled":true}}`, `{"internetAccess":{},"privateAccess":{}}`} {
		t.Run(body, func(t *testing.T) {
			r := testClient(t, func(w http.ResponseWriter, _ *http.Request) { respond(t, w, 200, body) })
			state := testState(t, r, testModel(true, false))
			resp := resource.ReadResponse{State: state}
			r.Read(context.Background(), resource.ReadRequest{State: state}, &resp)
			require.True(t, resp.Diagnostics.HasError())
			require.True(t, state.Raw.Equal(resp.State.Raw))
		})
	}
}

func TestUnitResourceNetworkSecureEnterpriseBrowser_12_FailedUpdateRetainsState(t *testing.T) {
	r := testClient(t, func(w http.ResponseWriter, q *http.Request) {
		require.Equal(t, http.MethodPatch, q.Method)
		respond(t, w, 403, `{"error":{"code":"Forbidden","message":"synthetic"}}`)
	})
	state := testState(t, r, testModel(false, false))
	planned := testState(t, r, testModel(true, false))
	resp := resource.UpdateResponse{State: state}
	r.Update(context.Background(), resource.UpdateRequest{State: state, Plan: tfsdk.Plan{Schema: planned.Schema, Raw: planned.Raw}}, &resp)
	require.True(t, resp.Diagnostics.HasError())
	require.True(t, state.Raw.Equal(resp.State.Raw))
}

func TestUnitResourceNetworkSecureEnterpriseBrowser_13_ImportValidation(t *testing.T) {
	r := NewNetworkSecureEnterpriseBrowserResource().(*NetworkSecureEnterpriseBrowserResource)
	resp := resource.ImportStateResponse{State: testState(t, r, testModel(false, false))}
	r.ImportState(context.Background(), resource.ImportStateRequest{ID: "wrong"}, &resp)
	require.True(t, resp.Diagnostics.HasError())
}

func TestUnitResourceNetworkSecureEnterpriseBrowser_14_Payloads(t *testing.T) {
	body, err := constructResource(testModel(true, false), nil)
	require.NoError(t, err)
	require.Equal(t, map[string]any{
		"internetAccess": map[string]any{"isEnabled": true},
		"privateAccess":  map[string]any{"isEnabled": false},
	}, body)

	state := testModel(true, false)
	body, err = constructResource(testModel(false, false), &state)
	require.NoError(t, err)
	require.Equal(t, map[string]any{"internetAccess": map[string]any{"isEnabled": false}}, body)

	body, err = constructResource(state, &state)
	require.NoError(t, err)
	require.Empty(t, body)

	plan := testModel(true, false)
	plan.PrivateAccess.IsEnabled = types.BoolUnknown()
	_, err = constructResource(plan, nil)
	require.Error(t, err)
}
