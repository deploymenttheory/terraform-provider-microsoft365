// Package graphBetaCrossTenantAccessPartnerSyncSettings manages the identity synchronization policy of a cross-tenant
// access partner.
//
// SDK deviation: missing operation
//
// Evidence:
//   - SDK: github.com/microsoftgraph/msgraph-beta-sdk-go@v0.168.0, policies.CrossTenantAccessPolicyPartnersItemIdentitySynchronizationRequestBuilder
//     exposes Get, Put and Delete but no Patch.
//   - Learn: https://learn.microsoft.com/en-us/graph/api/crosstenantidentitysyncpolicypartner-update?view=graph-rest-beta
//     documents PATCH /policies/crossTenantAccessPolicy/partners/{id}/identitySynchronization.
//   - Observed: 2026-11-30, PUT on an existing policy returned 409 Request_MultipleObjectsWithSameKeyValue, so PUT cannot
//     update. PATCH returned 204 and merged: a body with only groupSyncInbound left userSyncInbound unchanged, and
//     "groupSyncInbound": null cleared the group setting. Update therefore PATCHes through custom_requests.PatchRequestByResourceId.
//
// Removal condition: the SDK request builder gains Patch, so Update can call IdentitySynchronization().Patch.
package graphBetaCrossTenantAccessPartnerSyncSettings

import (
	"context"
	stderrors "errors"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/crud"
	customrequests "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/custom_requests"
	errors "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/errors/kiota"
)

// errDeletionPending reports that GET still returns the policy, or has not yet returned enough consecutive 404s, after DELETE.
var errDeletionPending = stderrors.New("identity synchronization policy deletion has not propagated")

// readbackConsecutiveReads is how many matching reads in a row a write's read-back needs. Three were not enough: on
// 2026-12-01 an update read back matching on three consecutive GETs and the refresh one second later returned the
// pre-update values (acceptance TestAccResourceCrossTenantAccessPartnerSyncSettings_03, step 2).
const readbackConsecutiveReads = 5

// readbackMatch is what the read-back after a write waits for: a populated id, the partner tenant and the written
// settings. A removed group_sync_inbound must read back null, so null expected values are compared.
var readbackMatch = crud.AttributeMatchOptions{
	Paths:        crud.RootPaths("tenant_id", "display_name", "user_sync_inbound", "group_sync_inbound"),
	RequireKnown: crud.RootPaths("id"),
}

// Create creates the identity synchronization policy for a partner tenant.
//
// PUT only creates: Graph returns 409 Request_MultipleObjectsWithSameKeyValue when the policy already exists, so an
// existing policy must be imported. The partner configuration must exist first; without it Graph returns 404
// Directory_ObjectNotFound.
//
// API Calls:
//   - PUT /policies/crossTenantAccessPolicy/partners/{tenantId}/identitySynchronization
//   - GET /policies/crossTenantAccessPolicy/partners/{tenantId}/identitySynchronization
//
// Reference: https://learn.microsoft.com/en-us/graph/api/crosstenantaccesspolicyconfigurationpartner-put-identitysynchronization?view=graph-rest-beta
func (r *CrossTenantAccessPartnerSyncSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var object CrossTenantAccessPartnerSyncSettingsResourceModel

	tflog.Debug(ctx, fmt.Sprintf("Starting creation of resource: %s", ResourceName))

	resp.Diagnostics.Append(req.Plan.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, object.Timeouts.Create, CreateTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	requestBody, err := constructResource(ctx, &object, true)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error constructing resource for Create Method",
			fmt.Sprintf("Could not construct resource: %s: %s", ResourceName, err.Error()),
		)
		return
	}

	tenantID := object.TenantID.ValueString()
	syncPolicy := r.client.Policies().CrossTenantAccessPolicy().Partners().ByCrossTenantAccessPolicyConfigurationPartnerTenantId(tenantID).IdentitySynchronization()

	_, err = syncPolicy.Put(ctx, requestBody, nil)
	if err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationCreate, r.WritePermissions)
		return
	}

	object.ID = types.StringValue(tenantID)

	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readReq := resource.ReadRequest{State: resp.State, ProviderMeta: req.ProviderMeta}
	stateContainer := &crud.CreateResponseContainer{CreateResponse: resp}

	predicate := crud.RequireConsecutiveReads(readbackConsecutiveReads, crud.AttributesMatchPredicate(resp.State, readbackMatch))
	opts := crud.NewReadWithRetryOptions(constants.TfOperationCreate, ResourceName, crud.ReadWithConsistencyPredicate(predicate))
	if deadline, ok := ctx.Deadline(); ok {
		opts.MaxRetries = int(time.Until(deadline) / opts.RetryInterval)
	}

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

// Read retrieves the identity synchronization policy for a partner tenant.
//
// API Calls:
//   - GET /policies/crossTenantAccessPolicy/partners/{tenantId}/identitySynchronization
//
// Reference: https://learn.microsoft.com/en-us/graph/api/crosstenantidentitysyncpolicypartner-get?view=graph-rest-beta
func (r *CrossTenantAccessPartnerSyncSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var object CrossTenantAccessPartnerSyncSettingsResourceModel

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

	tenantID := object.TenantID.ValueString()

	syncPolicy := r.client.Policies().CrossTenantAccessPolicy().Partners().ByCrossTenantAccessPolicyConfigurationPartnerTenantId(tenantID).IdentitySynchronization()

	remoteResource, err := syncPolicy.Get(ctx, nil)
	if err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, operation, r.ReadPermissions)
		return
	}

	MapRemoteStateToTerraform(ctx, &object, remoteResource)

	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished Read Method: %s", ResourceName))
}

// Update applies changes to the identity synchronization policy for a partner tenant.
//
// PATCH merges into the existing policy, unlike PUT which Graph rejects once the policy exists. The request carries
// both user and group settings so one apply can switch them together.
//
// API Calls:
//   - PATCH /policies/crossTenantAccessPolicy/partners/{tenantId}/identitySynchronization (custom_requests, see the package doc)
//   - GET /policies/crossTenantAccessPolicy/partners/{tenantId}/identitySynchronization
//
// Reference: https://learn.microsoft.com/en-us/graph/api/crosstenantidentitysyncpolicypartner-update?view=graph-rest-beta
func (r *CrossTenantAccessPartnerSyncSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CrossTenantAccessPartnerSyncSettingsResourceModel

	tflog.Debug(ctx, fmt.Sprintf("Starting Update Method: %s", ResourceName))

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, plan.Timeouts.Update, UpdateTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	requestBody, err := constructResource(ctx, &plan, false)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error constructing resource for Update Method",
			fmt.Sprintf("Could not construct resource: %s: %s", ResourceName, err.Error()),
		)
		return
	}

	tenantID := plan.TenantID.ValueString()

	// SDK deviation: missing operation (see the package doc).
	patchConfig := customrequests.PatchRequestConfig{
		APIVersion:        customrequests.GraphAPIBeta,
		Endpoint:          "policies/crossTenantAccessPolicy/partners",
		ResourceIDPattern: customrequests.ResourceIDPatternSegment,
		ResourceID:        tenantID,
		EndpointSuffix:    "/identitySynchronization",
		RequestBody:       requestBody,
	}
	err = customrequests.PatchRequestByResourceId(ctx, r.client.GetAdapter(), patchConfig)
	if err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationUpdate, r.WritePermissions)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readReq := resource.ReadRequest{State: resp.State, ProviderMeta: req.ProviderMeta}
	stateContainer := &crud.UpdateResponseContainer{UpdateResponse: resp}

	predicate := crud.RequireConsecutiveReads(readbackConsecutiveReads, crud.AttributesMatchPredicate(resp.State, readbackMatch))
	opts := crud.NewReadWithRetryOptions(constants.TfOperationUpdate, ResourceName, crud.ReadWithConsistencyPredicate(predicate))
	if deadline, ok := ctx.Deadline(); ok {
		opts.MaxRetries = int(time.Until(deadline) / opts.RetryInterval)
	}

	err = crud.ReadWithRetry(ctx, r.Read, readReq, stateContainer, opts)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading resource state after update",
			fmt.Sprintf("Could not read resource state: %s: %s", ResourceName, err.Error()),
		)
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished Update Method: %s", ResourceName))
}

// Delete removes the identity synchronization policy for a partner tenant.
//
// DELETE returns 204 before GET stops returning the policy (about 16 seconds when observed), and a PUT straight after
// can race the removal. State is only removed once three consecutive GETs return 404. DELETE has also been seen to
// return 404 while GET kept returning the policy for minutes, and a later DELETE then returned 204, so DELETE is re-sent
// every few reads while the policy stays readable.
//
// API Calls:
//   - DELETE /policies/crossTenantAccessPolicy/partners/{tenantId}/identitySynchronization
//   - GET /policies/crossTenantAccessPolicy/partners/{tenantId}/identitySynchronization
//
// Reference: https://learn.microsoft.com/en-us/graph/api/crosstenantidentitysyncpolicypartner-delete?view=graph-rest-beta
func (r *CrossTenantAccessPartnerSyncSettingsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var object CrossTenantAccessPartnerSyncSettingsResourceModel

	tflog.Debug(ctx, fmt.Sprintf("Starting Delete Method: %s", ResourceName))

	resp.Diagnostics.Append(req.State.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, object.Timeouts.Delete, DeleteTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	tenantID := object.TenantID.ValueString()
	syncPolicy := r.client.Policies().CrossTenantAccessPolicy().Partners().ByCrossTenantAccessPolicyConfigurationPartnerTenantId(tenantID).IdentitySynchronization()

	err := syncPolicy.Delete(ctx, nil)
	if err != nil && errors.GraphError(ctx, err).StatusCode != 404 {
		errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationDelete, r.WritePermissions)
		return
	}

	const requiredAbsentReads = 3
	const readsPerDeleteRetry = 5
	absentReads, presentReads := 0, 0
	err = crud.PollUntil(ctx, 2*time.Second, func(ctx context.Context) (bool, error) {
		_, getErr := syncPolicy.Get(ctx, nil)
		if getErr == nil {
			absentReads = 0
			presentReads++
			if presentReads%readsPerDeleteRetry == 0 {
				if retryErr := syncPolicy.Delete(ctx, nil); retryErr != nil && errors.GraphError(ctx, retryErr).StatusCode != 404 {
					return false, &crud.FatalPollError{Err: retryErr}
				}
			}
			return false, fmt.Errorf("%w: partner %s is still readable", errDeletionPending, tenantID)
		}
		if errors.GraphError(ctx, getErr).StatusCode != 404 {
			return false, &crud.FatalPollError{Err: getErr}
		}
		absentReads++
		if absentReads >= requiredAbsentReads {
			return true, nil
		}
		return false, fmt.Errorf("%w: partner %s returned %d of %d consecutive 404 reads", errDeletionPending, tenantID, absentReads, requiredAbsentReads)
	})
	if err != nil {
		resp.Diagnostics.AddError(
			"Identity synchronization policy deletion did not propagate",
			fmt.Sprintf("Could not confirm deletion of %s for partner %s: %s. Terraform state is retained so deletion can be retried.", ResourceName, tenantID, err.Error()),
		)
		return
	}

	resp.State.RemoveResource(ctx)

	tflog.Debug(ctx, fmt.Sprintf("Finished Delete Method: %s", ResourceName))
}
