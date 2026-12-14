package teamsAdminAPIMicrosoftTeamsTeamsFeedbackPolicy_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/require"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/crud"
	teamsfeedbackpolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/microsoft_teams/teams_feedback_policy"
)

func TestUnitResourceTeamsFeedbackPolicy_ReadNotFoundByOperation(t *testing.T) {
	for _, test := range []struct {
		name      string
		operation string
	}{
		{name: "refresh"},
		{name: "after create", operation: constants.TfOperationCreate},
		{name: "after update", operation: constants.TfOperationUpdate},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx := t.Context()
			transport := httpmock.NewMockTransport()
			replies := []*http.Response{httpmock.NewStringResponse(http.StatusNotFound, `{"code":"NotFound"}`)}
			if test.operation != "" {
				replies = append(replies, httpmock.NewJsonResponseOrPanic(http.StatusOK, map[string]string{"Identity": "Tag:fixture-policy"}))
			}
			transport.RegisterNoResponder(httpmock.ResponderFromMultipleResponses(replies))
			policyResource := teamsfeedbackpolicy.NewTeamsFeedbackPolicyResource().(*teamsfeedbackpolicy.TeamsFeedbackPolicyResource)
			var configure resource.ConfigureResponse
			policyResource.Configure(ctx, resource.ConfigureRequest{
				ProviderData: client.NewMockGraphClients(&http.Client{Transport: transport}),
			}, &configure)
			require.False(t, configure.Diagnostics.HasError())

			var schema resource.SchemaResponse
			policyResource.Schema(ctx, resource.SchemaRequest{}, &schema)
			state := tfsdk.State{Schema: schema.Schema, Raw: tftypes.NewValue(schema.Schema.Type().TerraformType(ctx), nil)}
			require.False(t, state.SetAttribute(ctx, path.Root("name"), "fixture-policy").HasError())
			require.False(t, state.SetAttribute(ctx, path.Root("id"), "Tag:fixture-policy").HasError())

			request := resource.ReadRequest{State: state}
			if test.operation == "" {
				response := resource.ReadResponse{State: state}
				policyResource.Read(ctx, request, &response)
				require.False(t, response.Diagnostics.HasError())
				require.True(t, response.State.Raw.IsNull())
				require.Equal(t, 1, transport.GetTotalCallCount())
				return
			}

			ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			response := &crud.CreateResponseContainer{CreateResponse: &resource.CreateResponse{State: state}}
			options := crud.NewReadWithRetryOptions(test.operation, resourceType, crud.ReadWithMaxRetries(1), crud.ReadWithRetryInterval(time.Millisecond))
			require.NoError(t, crud.ReadWithRetry(ctx, policyResource.Read, request, response, options))
			var id string
			require.False(t, response.State.GetAttribute(ctx, path.Root("id"), &id).HasError())
			require.Equal(t, "Tag:fixture-policy", id)
			require.Equal(t, 2, transport.GetTotalCallCount())
		})
	}
}
