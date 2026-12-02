package graphBetaNetworkForwardingProfilePolicyLink

import (
	"context"
	"fmt"
	"time"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/crud"
	errors "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/errors/kiota"
	sharedmodels "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/shared_models/graph_beta"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Create handles the Create operation for Global Secure Access forwarding profile policy link resources.
//
// Operation: Adopts a Microsoft-managed forwarding policy link and sets its state
// API Calls:
//   - PATCH /networkAccess/forwardingProfiles/{forwardingProfileId}/policies/{policyLinkId}
//
// Reference: https://learn.microsoft.com/en-us/graph/api/networkaccess-forwardingpolicylink-update?view=graph-rest-beta
// Note: The link is Microsoft-managed; there is no create API
func (r *NetworkForwardingProfilePolicyLinkResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var object NetworkForwardingProfilePolicyLinkResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, object.Timeouts.Create, CreateTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	// The link is Microsoft-managed, so Create adopts it by setting its state.
	requestBody, err := constructResource(&object)
	if err != nil {
		resp.Diagnostics.AddError("Error constructing forwarding policy link", err.Error())
		return
	}
	profileBuilder := r.client.NetworkAccess().ForwardingProfiles().ByForwardingProfileId(object.ForwardingProfileID.ValueString())
	linkBuilder := profileBuilder.Policies().ByPolicyLinkId(object.PolicyLinkID.ValueString())
	if _, err := linkBuilder.Patch(ctx, requestBody, nil); err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationCreate, r.WritePermissions)
		return
	}

	object.ID = types.StringNull()
	if object.ForwardingProfileID.ValueString() != "" && object.PolicyLinkID.ValueString() != "" {
		object.ID = types.StringValue(object.ForwardingProfileID.ValueString() + "/" + object.PolicyLinkID.ValueString())
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readReq := resource.ReadRequest{State: resp.State, ProviderMeta: req.ProviderMeta}
	stateContainer := &crud.CreateResponseContainer{CreateResponse: resp}
	opts := crud.NewReadWithRetryOptions(constants.TfOperationCreate, ResourceName)
	if err := crud.ReadWithRetry(ctx, r.Read, readReq, stateContainer, opts); err != nil {
		resp.Diagnostics.AddError("Error reading forwarding policy link state after create", err.Error())
	}
}

// Read handles the Read operation for Global Secure Access forwarding profile policy link resources.
//
// Operation: Retrieves a forwarding policy link by ID
// API Calls:
//   - GET /networkAccess/forwardingProfiles/{forwardingProfileId}/policies/{policyLinkId}
//
// Reference: https://learn.microsoft.com/en-us/graph/api/networkaccess-forwardingpolicylink-get?view=graph-rest-beta
func (r *NetworkForwardingProfilePolicyLinkResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var object NetworkForwardingProfilePolicyLinkResourceModel
	var identity sharedmodels.ResourceIdentity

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

	identity.ID = object.ID.ValueString()
	if resp.Identity != nil {
		resp.Diagnostics.Append(resp.Identity.Set(ctx, identity)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	profileBuilder := r.client.NetworkAccess().ForwardingProfiles().ByForwardingProfileId(object.ForwardingProfileID.ValueString())
	link, err := profileBuilder.Policies().ByPolicyLinkId(object.PolicyLinkID.ValueString()).Get(ctx, nil)
	if err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, operation, r.ReadPermissions)
		return
	}
	if link == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	MapRemoteStateToTerraform(ctx, &object, object.ForwardingProfileID.ValueString(), link)
	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
}

// Update handles the Update operation for Global Secure Access forwarding profile policy link resources.
//
// Operation: Updates a forwarding policy link
// API Calls:
//   - PATCH /networkAccess/forwardingProfiles/{forwardingProfileId}/policies/{policyLinkId}
//
// Reference: https://learn.microsoft.com/en-us/graph/api/networkaccess-forwardingpolicylink-update?view=graph-rest-beta
func (r *NetworkForwardingProfilePolicyLinkResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan NetworkForwardingProfilePolicyLinkResourceModel
	var state NetworkForwardingProfilePolicyLinkResourceModel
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

	requestBody, err := constructResource(&plan)
	if err != nil {
		resp.Diagnostics.AddError("Error constructing forwarding policy link update", err.Error())
		return
	}
	profileBuilder := r.client.NetworkAccess().ForwardingProfiles().ByForwardingProfileId(state.ForwardingProfileID.ValueString())
	linkBuilder := profileBuilder.Policies().ByPolicyLinkId(state.PolicyLinkID.ValueString())
	if _, err := linkBuilder.Patch(ctx, requestBody, nil); err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationUpdate, r.WritePermissions)
		return
	}

	plan.ID = state.ID
	plan.ForwardingProfileID = state.ForwardingProfileID
	plan.PolicyLinkID = state.PolicyLinkID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readReq := resource.ReadRequest{State: resp.State, ProviderMeta: req.ProviderMeta}
	stateContainer := &crud.UpdateResponseContainer{UpdateResponse: resp}
	opts := crud.NewReadWithRetryOptions(constants.TfOperationUpdate, ResourceName)
	if err := crud.ReadWithRetry(ctx, r.Read, readReq, stateContainer, opts); err != nil {
		resp.Diagnostics.AddError("Error reading forwarding policy link state after update", err.Error())
	}
}

// Delete handles the Delete operation for Global Secure Access forwarding profile policy link resources.
//
// Operation: Removes the forwarding policy link from Terraform state
// API Calls: none; the link is Microsoft-managed, so it is removed from state without being deleted
//
// Reference: https://learn.microsoft.com/en-us/graph/api/resources/networkaccess-forwardingpolicylink?view=graph-rest-beta
func (r *NetworkForwardingProfilePolicyLinkResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var object NetworkForwardingProfilePolicyLinkResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, fmt.Sprintf("Removing %s from Terraform state without deleting Microsoft-managed forwarding policy link", ResourceName), map[string]any{
		"forwarding_profile_id": object.ForwardingProfileID.ValueString(),
		"policy_link_id":        object.PolicyLinkID.ValueString(),
	})
	resp.State.RemoveResource(ctx)
}
