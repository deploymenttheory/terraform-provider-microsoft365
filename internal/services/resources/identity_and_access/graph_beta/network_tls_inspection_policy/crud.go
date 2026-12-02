// SDK deviation: missing property
//
// Evidence:
//   - SDK: github.com/microsoftgraph/msgraph-beta-sdk-go@v0.168.0, models/networkaccess.TlsInspectionPolicySettings — the model
//     has no defaultAction property, so the generated serializer cannot send it and the parser leaves it in additional data.
//   - Learn: https://learn.microsoft.com/en-us/graph/api/resources/networkaccess-tlsinspectionpolicysettings?view=graph-rest-beta
//     documents settings.defaultAction (bypass or inspect).
//   - Observed: checked by reading the SDK source on 2026-11-24 (no live call: the test tenant has no Global Secure Access
//     licence). The resource keeps the generated request builders and TlsInspectionPolicy model, writes defaultAction into
//     settings' additional data in constructResource, and reads it back from additional data in MapRemoteStateToTerraform.
//
// Removal condition: TlsInspectionPolicySettings gains GetDefaultAction/SetDefaultAction, so defaultAction can be set and read
// through the generated model.
package graphBetaNetworkTLSInspectionPolicy

import (
	"context"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/crud"
	errors "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/errors/kiota"
)

// Create handles the Create operation for Global Secure Access TLS inspection policy resources.
//
// Operation: Creates a TLS inspection policy and reads it back
// API Calls:
//   - POST /networkAccess/tlsInspectionPolicies
//   - GET /networkAccess/tlsInspectionPolicies/{id} (read-back)
//
// Reference: https://learn.microsoft.com/en-us/graph/api/networkaccess-networkaccessroot-post-tlsinspectionpolicies?view=graph-rest-beta
func (r *NetworkTLSInspectionPolicyResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var object NetworkTLSInspectionPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := crud.HandleTimeout(
		ctx,
		object.Timeouts.Create,
		CreateTimeout*time.Second,
		&resp.Diagnostics,
	)
	if cancel == nil {
		return
	}
	defer cancel()
	body, err := constructResource(ctx, &object, nil)
	if err != nil {
		resp.Diagnostics.AddError("Error constructing TLS inspection resource", err.Error())
		return
	}
	created, err := r.client.NetworkAccess().TlsInspectionPolicies().Post(ctx, body, nil)
	if err == nil && created == nil {
		err = errEmptyResponse
	}
	if err != nil {
		errors.HandleKiotaGraphError(
			ctx,
			err,
			resp,
			constants.TfOperationCreate,
			r.WritePermissions,
		)
		return
	}
	if created == nil || created.GetId() == nil || *created.GetId() == "" {
		resp.Diagnostics.AddError(
			"Invalid create response",
			"The API returned no resource id. Check Graph before retrying creation.",
		)
		return
	}
	// Persist the response body identity before readback. The API Location header may contain a placeholder.
	object.ID = types.StringValue(*created.GetId())
	object.Version = types.StringNull()
	object.LastModifiedDateTime = types.StringNull()
	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
	if resp.Identity != nil {
		resp.Diagnostics.Append(resp.Identity.Set(ctx, struct {
			ID string `tfsdk:"id"`
		}{ID: object.ID.ValueString()})...)
	}
	if resp.Diagnostics.HasError() {
		return
	}
	remote, err := r.client.NetworkAccess().TlsInspectionPolicies().ByTlsInspectionPolicyId(object.ID.ValueString()).Get(ctx, nil)
	if err == nil && remote == nil {
		err = errEmptyResponse
	}
	// This is a create readback, not a refresh: even a 404 must retain the created id.
	if err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationCreate, r.ReadPermissions)
		return
	}
	if err := MapRemoteStateToTerraform(ctx, &object, remote); err != nil {
		resp.Diagnostics.AddError("Invalid TLS inspection resource response", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
}

// Read handles the Read operation for Global Secure Access TLS inspection policy resources.
//
// Operation: Retrieves a TLS inspection policy by ID
// API Calls:
//   - GET /networkAccess/tlsInspectionPolicies/{id}
//
// Reference: https://learn.microsoft.com/en-us/graph/api/networkaccess-tlsinspectionpolicy-get?view=graph-rest-beta
func (r *NetworkTLSInspectionPolicyResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var object NetworkTLSInspectionPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := crud.HandleTimeout(
		ctx,
		object.Timeouts.Read,
		ReadTimeout*time.Second,
		&resp.Diagnostics,
	)
	if cancel == nil {
		return
	}
	defer cancel()
	remote, err := r.client.NetworkAccess().TlsInspectionPolicies().ByTlsInspectionPolicyId(object.ID.ValueString()).Get(ctx, nil)
	if err == nil && remote == nil {
		err = errEmptyResponse
	}
	if err != nil {
		errors.HandleKiotaGraphErrorWithOptions(
			ctx,
			err,
			resp,
			constants.TfOperationRead,
			r.ReadPermissions,
			errors.GraphErrorOptions{PreserveStateOnReadBadRequest: true},
		)
		return
	}
	if err := MapRemoteStateToTerraform(ctx, &object, remote); err != nil {
		resp.Diagnostics.AddError("Invalid TLS inspection resource response", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
	if resp.Identity != nil {
		resp.Diagnostics.Append(resp.Identity.Set(ctx, struct {
			ID string `tfsdk:"id"`
		}{ID: object.ID.ValueString()})...)
	}
}

// Update handles the Update operation for Global Secure Access TLS inspection policy resources.
//
// Operation: Updates a TLS inspection policy and reads it back
// API Calls:
//   - PATCH /networkAccess/tlsInspectionPolicies/{id} (only when name, description or default_action changed)
//   - GET /networkAccess/tlsInspectionPolicies/{id} (read-back)
//
// Reference: https://learn.microsoft.com/en-us/graph/api/networkaccess-tlsinspectionpolicy-update?view=graph-rest-beta
func (r *NetworkTLSInspectionPolicyResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var plan, state NetworkTLSInspectionPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := crud.HandleTimeout(
		ctx,
		plan.Timeouts.Update,
		UpdateTimeout*time.Second,
		&resp.Diagnostics,
	)
	if cancel == nil {
		return
	}
	defer cancel()
	body, err := constructResource(ctx, &plan, &state)
	if err != nil {
		resp.Diagnostics.AddError("Error constructing TLS inspection update", err.Error())
		return
	}
	if !plan.Name.Equal(state.Name) || !plan.Description.Equal(state.Description) || !plan.DefaultAction.Equal(state.DefaultAction) {
		if _, err := r.client.NetworkAccess().TlsInspectionPolicies().ByTlsInspectionPolicyId(state.ID.ValueString()).Patch(ctx, body, nil); err != nil {
			errors.HandleKiotaGraphError(
				ctx,
				err,
				resp,
				constants.TfOperationUpdate,
				r.WritePermissions,
			)
			return
		}
	}
	// Keep the previous known state if readback fails after a successful PATCH.
	resp.State = req.State
	object := plan
	object.ID = state.ID
	remote, err := r.client.NetworkAccess().TlsInspectionPolicies().ByTlsInspectionPolicyId(object.ID.ValueString()).Get(ctx, nil)
	if err == nil && remote == nil {
		err = errEmptyResponse
	}
	if err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationUpdate, r.ReadPermissions)
		return
	}
	if err := MapRemoteStateToTerraform(ctx, &object, remote); err != nil {
		resp.Diagnostics.AddError("Invalid TLS inspection resource response", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
	if resp.Identity != nil {
		resp.Diagnostics.Append(resp.Identity.Set(ctx, struct {
			ID string `tfsdk:"id"`
		}{ID: object.ID.ValueString()})...)
	}
}

// Delete handles the Delete operation for Global Secure Access TLS inspection policy resources.
//
// Operation: Deletes a TLS inspection policy
// API Calls:
//   - DELETE /networkAccess/tlsInspectionPolicies/{id}
//
// Reference: https://learn.microsoft.com/en-us/graph/api/networkaccess-tlsinspectionpolicy-delete?view=graph-rest-beta
func (r *NetworkTLSInspectionPolicyResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var object NetworkTLSInspectionPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := crud.HandleTimeout(
		ctx,
		object.Timeouts.Delete,
		DeleteTimeout*time.Second,
		&resp.Diagnostics,
	)
	if cancel == nil {
		return
	}
	defer cancel()
	if err := r.client.NetworkAccess().TlsInspectionPolicies().ByTlsInspectionPolicyId(object.ID.ValueString()).Delete(ctx, nil); err != nil {
		errors.HandleKiotaGraphError(
			ctx,
			err,
			resp,
			constants.TfOperationDelete,
			r.WritePermissions,
		)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	resp.State.RemoveResource(ctx)
}
