package teamsAdminAPIMicrosoftTeamsTeamsMessagingPolicy

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	sdkclient "github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	teamsmessagingpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_messaging_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/crud"
)

// Create submits a new custom policy and waits for its settings to be readable.
// API: POST /Skype.Policy/configurations/TeamsMessagingPolicy, followed by a policy GET.
// Reference: https://github.com/deploymenttheory/go-sdk-msteams/blob/v0.3.0/msteams/teams_admin_api/teams_messaging_policy/api_docs.md
func (r *TeamsMessagingPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Debug(ctx, fmt.Sprintf("Starting Create method for %s", ResourceName))
	var config, plan TeamsMessagingPolicyResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, plan.Timeouts.Create, defaultTimeout, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	settings, writtenPaths := constructResource(config, plan)
	name := plan.Name.ValueString()
	_, response, err := r.client.Create(ctx, name, teamsmessagingpolicy.CreateRequest{Settings: settings})
	// A 201 can carry a body the SDK cannot decode. Read back the accepted create without replaying it.
	if err != nil && (response == nil || response.StatusCode() != http.StatusCreated || !errors.Is(err, sdkclient.ErrDecode)) {
		resp.Diagnostics.AddError("Error creating Teams messaging policy", err.Error())
		return
	}

	// Retain the identity of an accepted write if the follow-up read fails.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), customPolicyPrefix+name)...)
	if resp.Diagnostics.HasError() {
		return
	}
	readReq := resource.ReadRequest{State: resp.State, ProviderMeta: req.ProviderMeta}
	resp.Diagnostics.Append(crud.SetTimeoutsFromPlan(ctx, req.Plan, &readReq.State)...)
	if resp.Diagnostics.HasError() {
		return
	}

	container := &crud.CreateResponseContainer{CreateResponse: resp}
	readback := crud.AttributesMatchPredicate(req.Plan, crud.AttributeMatchOptions{Paths: writtenPaths})
	options := crud.NewReadWithRetryOptions(constants.TfOperationCreate, ResourceName, crud.ReadWithConsistencyPredicate(readback))
	if err := crud.ReadWithRetry(ctx, r.Read, readReq, container, options); err != nil {
		resp.Diagnostics.AddError("Error reading Teams messaging policy after create", err.Error())
	}
}

// Read refreshes the custom policy and clears state when Teams confirms that it is absent.
// API: GET /Skype.Policy/configurations/TeamsMessagingPolicy/configuration/{identity}.
func (r *TeamsMessagingPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Debug(ctx, fmt.Sprintf("Starting Read method for %s", ResourceName))
	var state TeamsMessagingPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, state.Timeouts.Read, defaultTimeout, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	id := state.ID.ValueString()
	remote, _, err := r.client.GetById(ctx, id)
	if err != nil {
		var apiError *sdkclient.APIError
		if errors.As(err, &apiError) && apiError.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading Teams messaging policy", err.Error())
		return
	}
	if remote == nil || remote.Identity == nil || !strings.EqualFold(*remote.Identity, id) {
		resp.Diagnostics.AddError("Unexpected Teams messaging policy response", "Teams returned no policy with the requested identity.")
		return
	}

	state.Name = types.StringValue(strings.TrimPrefix(id, customPolicyPrefix))
	MapRemoteStateToTerraform(&state, remote)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update sends configured settings and confirms that Teams persisted them.
// API: PATCH /Skype.Policy/configurations/TeamsMessagingPolicy/configuration/{identity}.
func (r *TeamsMessagingPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	tflog.Debug(ctx, fmt.Sprintf("Starting Update method for %s", ResourceName))
	var config, plan, state TeamsMessagingPolicyResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, plan.Timeouts.Update, defaultTimeout, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	settings, writtenPaths := constructResource(config, plan)
	if len(writtenPaths) > 0 {
		_, response, err := r.client.UpdateById(ctx, state.ID.ValueString(), teamsmessagingpolicy.UpdateRequest{Settings: settings})
		if err != nil && (response == nil || response.StatusCode() != http.StatusOK || !errors.Is(err, sdkclient.ErrDecode)) {
			resp.Diagnostics.AddError("Error updating Teams messaging policy", err.Error())
			return
		}
	}

	readReq := resource.ReadRequest{State: req.State, ProviderMeta: req.ProviderMeta}
	resp.Diagnostics.Append(crud.SetTimeoutsFromPlan(ctx, req.Plan, &readReq.State)...)
	if resp.Diagnostics.HasError() {
		return
	}

	container := &crud.UpdateResponseContainer{UpdateResponse: resp}
	readback := crud.AttributesMatchPredicate(req.Plan, crud.AttributeMatchOptions{Paths: writtenPaths})
	options := crud.NewReadWithRetryOptions(constants.TfOperationUpdate, ResourceName, crud.ReadWithConsistencyPredicate(readback))
	if err := crud.ReadWithRetry(ctx, r.Read, readReq, container, options); err != nil {
		resp.Diagnostics.AddError("Error reading Teams messaging policy after update", err.Error())
	}
}

// Delete removes the custom policy and treats an already-absent policy as deleted.
// API: DELETE /Skype.Policy/configurations/TeamsMessagingPolicy/configuration/{identity}.
func (r *TeamsMessagingPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Debug(ctx, fmt.Sprintf("Starting Delete method for %s", ResourceName))
	var state TeamsMessagingPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, state.Timeouts.Delete, defaultTimeout, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	_, _, err := r.client.DeleteById(ctx, state.ID.ValueString(), policy.Controls{})
	if err != nil {
		var apiError *sdkclient.APIError
		if !errors.As(err, &apiError) || apiError.StatusCode != http.StatusNotFound {
			resp.Diagnostics.AddError("Error deleting Teams messaging policy", err.Error())
			return
		}
	}
	resp.State.RemoveResource(ctx)
}
