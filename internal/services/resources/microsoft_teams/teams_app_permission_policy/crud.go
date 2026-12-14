package teamsAdminAPIMicrosoftTeamsTeamsAppPermissionPolicy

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
	var config, plan TeamsAppPermissionPolicyResourceModel
	tflog.Debug(ctx, fmt.Sprintf("Starting creation of resource: %s", ResourceName))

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

	settings, writtenPaths, diags := constructResource(ctx, config, plan, TeamsAppPermissionPolicyResourceModel{})
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	name := plan.Name.ValueString()
	remote, _, err := r.client.Create(ctx, name, teamsapppermissionpolicy.CreateRequest{Settings: settings})
	if err != nil {
		resp.Diagnostics.AddError("Error creating Teams app permission policy", err.Error())
		return
	}
	if remote == nil || remote.Identity == nil || !strings.EqualFold(*remote.Identity, "Tag:"+name) {
		resp.Diagnostics.AddError("Unexpected Teams app permission policy response", "Teams returned no custom policy with the configured name.")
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
	opts := crud.NewReadWithRetryOptions(constants.TfOperationCreate, ResourceName, crud.ReadWithConsistencyPredicate(readback))
	if err := crud.ReadWithRetry(ctx, r.Read, readReq, container, opts); err != nil {
		resp.Diagnostics.AddError("Error reading Teams app permission policy after create", err.Error())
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
	ctx, cancel := crud.HandleTimeout(ctx, object.Timeouts.Read, ReadTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	id := object.ID.ValueString()
	tflog.Debug(ctx, fmt.Sprintf("Reading %s with ID: %s", ResourceName, id))
	remote, _, err := r.client.GetById(ctx, id)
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
	if remote == nil || remote.Identity == nil || !strings.EqualFold(*remote.Identity, id) {
		resp.Diagnostics.AddError("Unexpected Teams app permission policy response", "Teams returned no policy with the requested identity.")
		return
	}
	object.Name = types.StringValue(strings.TrimPrefix(id, "Tag:"))
	MapRemoteStateToTerraform(ctx, &object, remote)
	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
	if !resp.Diagnostics.HasError() && resp.Identity != nil {
		resp.Diagnostics.Append(resp.Identity.Set(ctx, sharedmodels.ResourceIdentity{ID: id})...)
	}
	if !resp.Diagnostics.HasError() {
		tflog.Debug(ctx, fmt.Sprintf("Finished Read Method: %s", ResourceName))
	}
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
	var config, plan, object TeamsAppPermissionPolicyResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := crud.HandleTimeout(ctx, plan.Timeouts.Update, UpdateTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	tflog.Debug(ctx, fmt.Sprintf("Updating %s with ID: %s", ResourceName, object.ID.ValueString()))
	settings, writtenPaths, diags := constructResource(ctx, config, plan, object)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if len(writtenPaths) > 0 {
		_, response, err := r.client.UpdateById(ctx, object.ID.ValueString(), teamsapppermissionpolicy.UpdateRequest{Settings: settings})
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
	container := &crud.UpdateResponseContainer{UpdateResponse: resp}
	readback := crud.AttributesMatchPredicate(req.Plan, crud.AttributeMatchOptions{Paths: writtenPaths})
	opts := crud.NewReadWithRetryOptions(constants.TfOperationUpdate, ResourceName, crud.ReadWithConsistencyPredicate(readback))
	if err := crud.ReadWithRetry(ctx, r.Read, readReq, container, opts); err != nil {
		resp.Diagnostics.AddError("Error reading Teams app permission policy after update", err.Error())
		return
	}
	tflog.Debug(ctx, fmt.Sprintf("Finished updating %s with ID: %s", ResourceName, object.ID.ValueString()))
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

	id := object.ID.ValueString()
	tflog.Info(ctx, fmt.Sprintf("Deleting %s with ID: %s", ResourceName, id))
	_, _, err := r.client.DeleteById(ctx, id, policy.Controls{})
	if err != nil {
		var apiError *sdkclient.APIError
		if !errors.As(err, &apiError) || apiError.StatusCode != http.StatusNotFound {
			resp.Diagnostics.AddError("Error deleting Teams app permission policy", err.Error())
			return
		}
	}
	resp.State.RemoveResource(ctx)
	tflog.Debug(ctx, fmt.Sprintf("Finished Delete Method: %s", ResourceName))
}
