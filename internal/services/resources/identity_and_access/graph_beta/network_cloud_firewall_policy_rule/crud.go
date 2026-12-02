package graphBetaNetworkCloudFirewallPolicyRule

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	abstractions "github.com/microsoft/kiota-abstractions-go"
	"github.com/microsoftgraph/msgraph-beta-sdk-go/networkaccess"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/crud"
	errors "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/errors/kiota"
)

// Create handles the Create operation for Global Secure Access cloud firewall policy rule resources.
//
// Operation: Creates a cloud firewall rule and reads it back
// API Calls:
//   - POST /networkAccess/cloudFirewallPolicies/{policyId}/policyRules
//   - GET /networkAccess/cloudFirewallPolicies/{policyId}/policyRules/{id} (read-back)
//
// Reference: https://learn.microsoft.com/en-us/graph/api/networkaccess-cloudfirewallpolicy-post-policyrules?view=graph-rest-beta
// Note: The POST retries only on 429, because a retried ambiguous failure can leave an untracked duplicate
func (r *NetworkCloudFirewallPolicyRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var object NetworkCloudFirewallPolicyRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := crud.HandleTimeout(ctx, object.Timeouts.Create, CreateTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()
	body, err := constructResource(ctx, &object, nil)
	if err != nil {
		errors.HandleKiotaGraphError(ctx, fmt.Errorf("build cloud firewall create request: %w", err), resp, constants.TfOperationCreate, r.WritePermissions)
		return
	}
	// Retry explicit throttling only: ambiguous server failures can leave an untracked duplicate.
	createRetryOptions := r.retryOptions
	createRetryOptions.ShouldRetry = func(_ time.Duration, _ int, _ *http.Request, response *http.Response) bool {
		return response.StatusCode == http.StatusTooManyRequests
	}
	createConfig := &networkaccess.CloudFirewallPoliciesItemPolicyRulesRequestBuilderPostRequestConfiguration{Options: []abstractions.RequestOption{&createRetryOptions}}
	created, err := r.client.NetworkAccess().CloudFirewallPolicies().ByCloudFirewallPolicyId(object.PolicyID.ValueString()).PolicyRules().Post(ctx, body, createConfig)
	if err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationCreate, r.WritePermissions)
		return
	}
	if created == nil || created.GetId() == nil || *created.GetId() == "" {
		resp.Diagnostics.AddError("Invalid cloud firewall create response", "The API did not return a resource ID.")
		return
	}
	object.ID = types.StringValue(*created.GetId())
	object.Status = types.StringNull()
	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
	if resp.Identity != nil {
		resp.Diagnostics.Append(resp.Identity.Set(ctx, ruleIdentity{PolicyID: object.PolicyID.ValueString(), ID: object.ID.ValueString()})...)
	}
	if resp.Diagnostics.HasError() {
		return
	}
	remote, err := r.client.NetworkAccess().CloudFirewallPolicies().ByCloudFirewallPolicyId(object.PolicyID.ValueString()).PolicyRules().ByPolicyRuleId(object.ID.ValueString()).Get(ctx, nil)
	if err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationCreate, r.ReadPermissions)
		return
	}
	if err := MapRemoteStateToTerraform(ctx, &object, remote); err != nil {
		resp.Diagnostics.AddError("Invalid cloud firewall readback", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
}

// Read handles the Read operation for Global Secure Access cloud firewall policy rule resources.
//
// Operation: Retrieves a cloud firewall rule by ID
// API Calls:
//   - GET /networkAccess/cloudFirewallPolicies/{policyId}/policyRules/{id}
//
// Reference: https://learn.microsoft.com/en-us/graph/api/networkaccess-cloudfirewallrule-get?view=graph-rest-beta
func (r *NetworkCloudFirewallPolicyRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var object NetworkCloudFirewallPolicyRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := crud.HandleTimeout(ctx, object.Timeouts.Read, ReadTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()
	remote, err := r.client.NetworkAccess().CloudFirewallPolicies().ByCloudFirewallPolicyId(object.PolicyID.ValueString()).PolicyRules().ByPolicyRuleId(object.ID.ValueString()).Get(ctx, nil)
	if err != nil {
		errors.HandleKiotaGraphErrorWithOptions(ctx, err, resp, constants.TfOperationRead, r.ReadPermissions, errors.GraphErrorOptions{PreserveStateOnReadBadRequest: true})
		return
	}
	if err := MapRemoteStateToTerraform(ctx, &object, remote); err != nil {
		resp.Diagnostics.AddError("Invalid cloud firewall response", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
	if resp.Identity != nil {
		resp.Diagnostics.Append(resp.Identity.Set(ctx, ruleIdentity{PolicyID: object.PolicyID.ValueString(), ID: object.ID.ValueString()})...)
	}
}

// Update handles the Update operation for Global Secure Access cloud firewall policy rule resources.
//
// Operation: Updates a cloud firewall rule and reads it back
// API Calls:
//   - PATCH /networkAccess/cloudFirewallPolicies/{policyId}/policyRules/{id} (only when a rule property changed)
//   - GET /networkAccess/cloudFirewallPolicies/{policyId}/policyRules/{id} (read-back)
//
// Reference: https://learn.microsoft.com/en-us/graph/api/networkaccess-cloudfirewallrule-update?view=graph-rest-beta
func (r *NetworkCloudFirewallPolicyRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state NetworkCloudFirewallPolicyRuleResourceModel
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
	body, err := constructResource(ctx, &plan, &state)
	if err != nil {
		resp.Diagnostics.AddError("Error constructing cloud firewall rule", err.Error())
		return
	}
	changed := !plan.Name.Equal(state.Name) || !plan.Description.Equal(state.Description) || !plan.Priority.Equal(state.Priority) ||
		!plan.Action.Equal(state.Action) || !plan.Enabled.Equal(state.Enabled) || !plan.Sources.Equal(state.Sources) ||
		!plan.Destinations.Equal(state.Destinations)
	if changed {
		if _, err := r.client.NetworkAccess().CloudFirewallPolicies().ByCloudFirewallPolicyId(state.PolicyID.ValueString()).PolicyRules().ByPolicyRuleId(state.ID.ValueString()).Patch(ctx, body, nil); err != nil {
			errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationUpdate, r.WritePermissions)
			return
		}
	}
	// Keep the prior known state if readback fails after a successful update.
	object := state
	object.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
	remote, err := r.client.NetworkAccess().CloudFirewallPolicies().ByCloudFirewallPolicyId(object.PolicyID.ValueString()).PolicyRules().ByPolicyRuleId(object.ID.ValueString()).Get(ctx, nil)
	if err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationUpdate, r.ReadPermissions)
		return
	}
	if err := MapRemoteStateToTerraform(ctx, &object, remote); err != nil {
		resp.Diagnostics.AddError("Invalid cloud firewall readback", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
}

// Delete handles the Delete operation for Global Secure Access cloud firewall policy rule resources.
//
// Operation: Deletes a cloud firewall rule
// API Calls:
//   - DELETE /networkAccess/cloudFirewallPolicies/{policyId}/policyRules/{id}
//
// Reference: https://learn.microsoft.com/en-us/graph/api/networkaccess-cloudfirewallrule-delete?view=graph-rest-beta
func (r *NetworkCloudFirewallPolicyRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var object NetworkCloudFirewallPolicyRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := crud.HandleTimeout(ctx, object.Timeouts.Delete, DeleteTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()
	if err := r.client.NetworkAccess().CloudFirewallPolicies().ByCloudFirewallPolicyId(object.PolicyID.ValueString()).PolicyRules().ByPolicyRuleId(object.ID.ValueString()).Delete(ctx, nil); err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationDelete, r.WritePermissions)
		return
	}
	resp.State.RemoveResource(ctx)
}
