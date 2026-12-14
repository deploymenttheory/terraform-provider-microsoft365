package teamsAdminAPIMicrosoftTeamsTeamsAppPermissionPolicy

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	sdkclient "github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	teamsapppermissionpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_app_permission_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/crud"
	sharedmodels "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/shared_models/graph_beta"
)

// Create handles the Create operation for Microsoft Teams app permission policy resources.
//
// Operation: Creates a custom policy and reads back the configured settings
// API Calls:
//   - POST /Skype.Policy/configurations/TeamsAppPermissionPolicy
//   - GET /Skype.Policy/configurations/TeamsAppPermissionPolicy (SDK lookup when the POST response is empty)
//   - GET /Skype.Policy/configurations/TeamsAppPermissionPolicy/configuration/{identity}
//
// Reference: https://github.com/deploymenttheory/go-sdk-msteams/blob/v0.3.1/msteams/teams_admin_api/teams_app_permission_policy/api_docs.md
func (r *TeamsAppPermissionPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var object TeamsAppPermissionPolicyResourceModel
	var config TeamsAppPermissionPolicyResourceModel

	tflog.Debug(ctx, fmt.Sprintf("Starting creation of resource: %s", ResourceName))

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, object.Timeouts.Create, CreateTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	settings, writtenPaths, diags := constructResource(ctx, config, object, TeamsAppPermissionPolicyResourceModel{})
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := object.Name.ValueString()
	requestBody := teamsapppermissionpolicy.CreateRequest{Settings: settings}

	createdResource, _, err := r.client.
		TeamsAdminAPI.
		TeamsAppPermissionPolicies.
		Create(ctx, name, requestBody)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Teams app permission policy", err.Error())
		return
	}

	if createdResource == nil || createdResource.Identity == nil || !strings.EqualFold(*createdResource.Identity, "Tag:"+name) {
		resp.Diagnostics.AddError("Unexpected Teams app permission policy response", "Teams returned no custom policy with the configured name.")
		return
	}

	object.ID = types.StringValue(*createdResource.Identity)

	tflog.Debug(ctx, fmt.Sprintf("Successfully created %s with ID: %s", ResourceName, object.ID.ValueString()))

	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readReq := resource.ReadRequest{State: resp.State, ProviderMeta: req.ProviderMeta}
	stateContainer := &crud.CreateResponseContainer{CreateResponse: resp}

	opts := crud.DefaultReadWithRetryOptions()
	opts.Operation = constants.TfOperationCreate
	opts.ResourceTypeName = ResourceName
	opts.ConsistencyPredicate = crud.AttributesMatchPredicate(req.Plan, crud.AttributeMatchOptions{Paths: writtenPaths})

	err = crud.ReadWithRetry(ctx, r.Read, readReq, stateContainer, opts)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading resource state after create",
			fmt.Sprintf("Could not read resource state: %s: %s", ResourceName, err.Error()),
		)
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished Create Method: %s", ResourceName))
}

// Read handles the Read operation for Microsoft Teams app permission policy resources.
//
// Operation: Retrieves the custom policy by its full configuration identity and maps it to Terraform state
// API Calls:
//   - GET /Skype.Policy/configurations/TeamsAppPermissionPolicy/configuration/{identity}
//
// Reference: https://github.com/deploymenttheory/go-sdk-msteams/blob/v0.3.1/msteams/teams_admin_api/teams_app_permission_policy/api_docs.md
func (r *TeamsAppPermissionPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var object TeamsAppPermissionPolicyResourceModel
	var identity sharedmodels.ResourceIdentity

	tflog.Debug(ctx, fmt.Sprintf("Starting Read method for: %s", ResourceName))

	operation := constants.TfOperationRead
	if ctxOp := ctx.Value("retry_operation"); ctxOp != nil {
		if opStr, ok := ctxOp.(string); ok {
			operation = opStr
		}
	}

	resp.Diagnostics.Append(req.State.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Reading %s with ID: %s", ResourceName, object.ID.ValueString()))

	ctx, cancel := crud.HandleTimeout(ctx, object.Timeouts.Read, ReadTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	id := object.ID.ValueString()
	remoteResource, _, err := r.client.
		TeamsAdminAPI.
		TeamsAppPermissionPolicies.
		GetById(ctx, id)
	if err != nil {
		var apiError *sdkclient.APIError
		if errors.As(err, &apiError) && apiError.StatusCode == http.StatusNotFound && operation == constants.TfOperationRead {
			tflog.Debug(ctx, fmt.Sprintf("Removing absent %s with ID %s from Terraform state", ResourceName, id))
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading Teams app permission policy", err.Error())
		return
	}

	if remoteResource == nil || remoteResource.Identity == nil || !strings.EqualFold(*remoteResource.Identity, id) {
		resp.Diagnostics.AddError("Unexpected Teams app permission policy response", "Teams returned no policy with the requested identity.")
		return
	}

	object.Name = types.StringValue(strings.TrimPrefix(id, "Tag:"))
	MapRemoteStateToTerraform(ctx, &object, remoteResource)
	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	identity.ID = id
	if resp.Identity != nil {
		resp.Diagnostics.Append(resp.Identity.Set(ctx, identity)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished Read Method: %s", ResourceName))
}

// Update handles the Update operation for Microsoft Teams app permission policy resources.
//
// Operation: Updates changed settings on the custom policy and reads back the persisted values
// API Calls:
//   - PATCH /Skype.Policy/configurations/TeamsAppPermissionPolicy/configuration/{identity}
//   - GET /Skype.Policy/configurations/TeamsAppPermissionPolicy/configuration/{identity}
//
// Reference: https://github.com/deploymenttheory/go-sdk-msteams/blob/v0.3.1/msteams/teams_admin_api/teams_app_permission_policy/api_docs.md
func (r *TeamsAppPermissionPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TeamsAppPermissionPolicyResourceModel
	var state TeamsAppPermissionPolicyResourceModel
	var config TeamsAppPermissionPolicyResourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Updating %s with ID: %s", ResourceName, state.ID.ValueString()))

	ctx, cancel := crud.HandleTimeout(ctx, plan.Timeouts.Update, UpdateTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	settings, writtenPaths, diags := constructResource(ctx, config, plan, state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if len(writtenPaths) > 0 {
		_, response, err := r.client.
			TeamsAdminAPI.
			TeamsAppPermissionPolicies.
			UpdateById(ctx, state.ID.ValueString(), teamsapppermissionpolicy.UpdateRequest{Settings: settings})
		if err != nil && (response == nil || response.StatusCode() != http.StatusOK || !errors.Is(err, sdkclient.ErrDecode)) {
			resp.Diagnostics.AddError("Error updating Teams app permission policy", err.Error())
			return
		}
	}

	readReq := resource.ReadRequest{State: req.State, ProviderMeta: req.ProviderMeta}
	resp.Diagnostics.Append(crud.SetTimeoutsFromPlan(ctx, req.Plan, &readReq.State)...)
	if resp.Diagnostics.HasError() {
		return
	}

	stateContainer := &crud.UpdateResponseContainer{UpdateResponse: resp}

	opts := crud.DefaultReadWithRetryOptions()
	opts.Operation = constants.TfOperationUpdate
	opts.ResourceTypeName = ResourceName
	opts.ConsistencyPredicate = crud.AttributesMatchPredicate(req.Plan, crud.AttributeMatchOptions{Paths: writtenPaths})

	err := crud.ReadWithRetry(ctx, r.Read, readReq, stateContainer, opts)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading resource state after update",
			fmt.Sprintf("Could not read resource state: %s: %s", ResourceName, err.Error()),
		)
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished updating %s with ID: %s", ResourceName, state.ID.ValueString()))
}

// Delete handles the Delete operation for Microsoft Teams app permission policy resources.
//
// Operation: Deletes the custom policy by its full configuration identity
// API Calls:
//   - DELETE /Skype.Policy/configurations/TeamsAppPermissionPolicy/configuration/{identity}
//
// Reference: https://github.com/deploymenttheory/go-sdk-msteams/blob/v0.3.1/msteams/teams_admin_api/teams_app_permission_policy/api_docs.md
func (r *TeamsAppPermissionPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var object TeamsAppPermissionPolicyResourceModel

	tflog.Debug(ctx, fmt.Sprintf("Starting deletion of resource: %s", ResourceName))

	resp.Diagnostics.Append(req.State.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, object.Timeouts.Delete, DeleteTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	policyId := object.ID.ValueString()

	tflog.Info(ctx, fmt.Sprintf("Deleting %s with ID: %s", ResourceName, policyId))

	_, _, err := r.client.
		TeamsAdminAPI.
		TeamsAppPermissionPolicies.
		DeleteById(ctx, policyId, policy.Controls{})
	if err != nil {
		var apiError *sdkclient.APIError
		if !errors.As(err, &apiError) || apiError.StatusCode != http.StatusNotFound {
			resp.Diagnostics.AddError("Error deleting Teams app permission policy", err.Error())
			return
		}
	}

	tflog.Debug(ctx, fmt.Sprintf("Removing %s from Terraform state", ResourceName))

	resp.State.RemoveResource(ctx)

	tflog.Debug(ctx, fmt.Sprintf("Finished Delete Method: %s", ResourceName))
}
