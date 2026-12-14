package teamsAdminAPIMicrosoftTeamsTeamsWorkLocationDetectionPolicy

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	sdkclient "github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	teamsworklocationdetectionpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_work_location_detection_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/crud"
	sharedmodels "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/shared_models/graph_beta"
)

// Create handles the Create operation for Microsoft Teams work location detection policy resources.
//
// Operation: Creates a custom policy and reads back the configured settings
// API Calls:
//   - POST /Skype.Policy/configurations/TeamsWorkLocationDetectionPolicy
//   - GET /Skype.Policy/configurations/TeamsWorkLocationDetectionPolicy (SDK lookup when the POST response is empty)
//   - GET /Skype.Policy/configurations/TeamsWorkLocationDetectionPolicy/configuration/{identity}
//
// Reference: https://github.com/deploymenttheory/go-sdk-msteams/blob/v0.3.1/msteams/teams_admin_api/teams_work_location_detection_policy/api_docs.md
func (r *TeamsWorkLocationDetectionPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Debug(ctx, fmt.Sprintf("Starting Create method for %s", ResourceName))
	var config, plan TeamsWorkLocationDetectionPolicyResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, plan.Timeouts.Create, CreateTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	settings, writtenPaths := constructResource(config, plan)
	name := plan.Name.ValueString()
	remote, _, err := r.client.Create(ctx, name, teamsworklocationdetectionpolicy.CreateRequest{Settings: settings})
	if err != nil {
		resp.Diagnostics.AddError("Error creating Teams work location detection policy", err.Error())
		return
	}
	if remote == nil || remote.Identity == nil || !strings.EqualFold(*remote.Identity, "Tag:"+name) {
		resp.Diagnostics.AddError("Unexpected Teams work location detection policy response", "Teams returned no custom policy with the configured name.")
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), *remote.Identity)...)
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
		resp.Diagnostics.AddError("Error reading Teams work location detection policy after create", err.Error())
	}
}

// Read handles the Read operation for Microsoft Teams work location detection policy resources.
//
// Operation: Retrieves the custom policy by its full configuration identity and maps it to Terraform state
// API Calls:
//   - GET /Skype.Policy/configurations/TeamsWorkLocationDetectionPolicy/configuration/{identity}
//
// Reference: https://github.com/deploymenttheory/go-sdk-msteams/blob/v0.3.1/msteams/teams_admin_api/teams_work_location_detection_policy/api_docs.md
func (r *TeamsWorkLocationDetectionPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TeamsWorkLocationDetectionPolicyResourceModel

	tflog.Debug(ctx, fmt.Sprintf("Starting Read method for: %s", ResourceName))

	operation := constants.TfOperationRead
	if ctxOp := ctx.Value("retry_operation"); ctxOp != nil {
		if opStr, ok := ctxOp.(string); ok {
			operation = opStr
		}
	}

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, state.Timeouts.Read, ReadTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	id := state.ID.ValueString()
	remote, _, err := r.client.GetById(ctx, id)
	if err != nil {
		var apiError *sdkclient.APIError
		if errors.As(err, &apiError) && apiError.StatusCode == http.StatusNotFound && operation == constants.TfOperationRead {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading Teams work location detection policy", err.Error())
		return
	}
	if remote == nil || remote.Identity == nil || !strings.EqualFold(*remote.Identity, id) {
		resp.Diagnostics.AddError("Unexpected Teams work location detection policy response", "Teams returned no policy with the requested identity.")
		return
	}

	state.Name = types.StringValue(strings.TrimPrefix(id, "Tag:"))
	MapRemoteStateToTerraform(&state, remote)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	if !resp.Diagnostics.HasError() && resp.Identity != nil {
		resp.Diagnostics.Append(resp.Identity.Set(ctx, sharedmodels.ResourceIdentity{ID: id})...)
	}
}

// Update handles the Update operation for Microsoft Teams work location detection policy resources.
//
// Operation: Updates changed settings on the custom policy and reads back the persisted values
// API Calls:
//   - PATCH /Skype.Policy/configurations/TeamsWorkLocationDetectionPolicy/configuration/{identity}
//   - GET /Skype.Policy/configurations/TeamsWorkLocationDetectionPolicy/configuration/{identity}
//
// Reference: https://github.com/deploymenttheory/go-sdk-msteams/blob/v0.3.1/msteams/teams_admin_api/teams_work_location_detection_policy/api_docs.md
func (r *TeamsWorkLocationDetectionPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	tflog.Debug(ctx, fmt.Sprintf("Starting Update method for %s", ResourceName))
	var config, plan, state TeamsWorkLocationDetectionPolicyResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, plan.Timeouts.Update, UpdateTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	settings, writtenPaths := constructResource(config, plan)
	if len(writtenPaths) > 0 {
		_, _, err := r.client.UpdateById(ctx, state.ID.ValueString(), teamsworklocationdetectionpolicy.UpdateRequest{Settings: settings})
		if err != nil {
			resp.Diagnostics.AddError("Error updating Teams work location detection policy", err.Error())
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
		resp.Diagnostics.AddError("Error reading Teams work location detection policy after update", err.Error())
	}
}

// Delete handles the Delete operation for Microsoft Teams work location detection policy resources.
//
// Operation: Deletes the custom policy by its full configuration identity
// API Calls:
//   - DELETE /Skype.Policy/configurations/TeamsWorkLocationDetectionPolicy/configuration/{identity}
//
// Reference: https://github.com/deploymenttheory/go-sdk-msteams/blob/v0.3.1/msteams/teams_admin_api/teams_work_location_detection_policy/api_docs.md
func (r *TeamsWorkLocationDetectionPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Debug(ctx, fmt.Sprintf("Starting Delete method for %s", ResourceName))
	var state TeamsWorkLocationDetectionPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, state.Timeouts.Delete, DeleteTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	_, _, err := r.client.DeleteById(ctx, state.ID.ValueString(), policy.Controls{})
	if err != nil {
		var apiError *sdkclient.APIError
		if !errors.As(err, &apiError) || apiError.StatusCode != http.StatusNotFound {
			resp.Diagnostics.AddError("Error deleting Teams work location detection policy", err.Error())
			return
		}
	}
	resp.State.RemoveResource(ctx)
}
