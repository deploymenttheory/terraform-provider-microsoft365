// Package graphBetaApplicationsOnPremisesDefaultConnectorGroup manages the tenant default application proxy connector
// group.
//
// SDK deviation: unknown enum value
//
// Evidence:
//   - SDK: github.com/microsoftgraph/msgraph-beta-sdk-go@v0.171.0, models.ConnectorGroupRegion.
//     ParseConnectorGroupRegion knows nam, eur, aus, asia, ind and unknownFutureValue, and returns nil for anything else.
//   - Learn: https://learn.microsoft.com/en-us/graph/api/resources/connectorgroup?view=graph-rest-beta does not list
//     "japan" either.
//   - Observed: 2026-07-05 and 2027-01-01, GET /beta/onPremisesPublishingProfiles/applicationProxy/connectorGroups
//     returned the default connector group with "region": "japan". PATCH to "japan" succeeded. Requests therefore go
//     through custom_requests in raw JSON mode, as in the on_premises_connector_group resource.
//
// Removal condition: models.ConnectorGroupRegion includes every region Graph returns (at least japan).
package graphBetaApplicationsOnPremisesDefaultConnectorGroup

import (
	"context"
	stderrors "errors"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/crud"
	customrequests "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/custom_requests"
	errors "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/errors/kiota"
)

var errDefaultConnectorGroupNotFound = stderrors.New("no connector group with isDefault = true found, check that Application Proxy is enabled for the tenant")

// readbackPaths are the settings the read-back after a write waits for.
var readbackPaths = crud.RootPaths("name", "region")

// Create handles the Create operation for the default connector group resource.
//
// Operation: Finds and adopts the tenant default connector group, then applies configured differences
// API Calls:
//   - GET /onPremisesPublishingProfiles/applicationProxy/connectorGroups (finds isDefault = true)
//   - PATCH /onPremisesPublishingProfiles/applicationProxy/connectorGroups/{connectorGroupId} (only when settings differ)
//
// Reference: https://learn.microsoft.com/en-us/graph/api/connectorgroup-list?view=graph-rest-beta
func (r *OnPremisesDefaultConnectorGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan OnPremisesDefaultConnectorGroupResourceModel

	tflog.Debug(ctx, fmt.Sprintf("Starting creation of resource: %s", ResourceName))

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, plan.Timeouts.Create, CreateTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	var collection connectorGroupCollectionResponse
	listConfig := customrequests.GetRequestConfig{
		APIVersion:  customrequests.GraphAPIBeta,
		Endpoint:    r.ResourcePath,
		RawResponse: &collection,
	}
	if _, err := customrequests.GetRequest(ctx, r.client.GetAdapter(), listConfig, nil, nil); err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationCreate, r.ReadPermissions)
		return
	}

	var remote *connectorGroupResponse
	for i := range collection.Value {
		if group := &collection.Value[i]; group.IsDefault != nil && *group.IsDefault && group.ID != nil {
			remote = group
			break
		}
	}
	if remote == nil {
		resp.Diagnostics.AddError("Error adopting default connector group", errDefaultConnectorGroupNotFound.Error())
		return
	}

	var current OnPremisesDefaultConnectorGroupResourceModel
	MapRemoteStateToTerraform(&current, remote)

	body, patched := constructResource(&plan, &current)
	if patched && !r.patch(ctx, current.ID.ValueString(), body, constants.TfOperationCreate, resp) {
		return
	}

	// Build state from the adopted group, which is fully known, so a failed read-back leaves no unknown values.
	current.Timeouts = plan.Timeouts
	if body.Name != nil {
		current.Name = plan.Name
	}
	if body.Region != nil {
		current.Region = plan.Region
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &current)...)
	if resp.Diagnostics.HasError() {
		return
	}

	opts := readBackOptions(constants.TfOperationCreate, req.Plan, patched)
	readReq := resource.ReadRequest{State: resp.State, ProviderMeta: req.ProviderMeta}
	if err := crud.ReadWithRetry(ctx, r.Read, readReq, &crud.CreateResponseContainer{CreateResponse: resp}, opts); err != nil {
		resp.Diagnostics.AddError("Error reading resource state after create", fmt.Sprintf("Could not read resource state: %s: %s", ResourceName, err.Error()))
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished Create Method: %s", ResourceName))
}

// Read handles the Read operation for the default connector group resource.
//
// Operation: Retrieves the default connector group by ID and rejects a connector group that is not the default
// API Calls:
//   - GET /onPremisesPublishingProfiles/applicationProxy/connectorGroups/{connectorGroupId}
//
// Reference: https://learn.microsoft.com/en-us/graph/api/connectorgroup-get?view=graph-rest-beta
func (r *OnPremisesDefaultConnectorGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state OnPremisesDefaultConnectorGroupResourceModel

	tflog.Debug(ctx, fmt.Sprintf("Starting Read method for: %s", ResourceName))

	operation := constants.TfOperationRead
	if ctxOp, ok := ctx.Value("retry_operation").(string); ok {
		operation = ctxOp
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

	// A response with no body leaves remote nil.
	var remote *connectorGroupResponse
	getConfig := customrequests.GetRequestConfig{
		APIVersion:        customrequests.GraphAPIBeta,
		Endpoint:          r.ResourcePath,
		ResourceIDPattern: customrequests.ResourceIDPatternSegment,
		ResourceID:        state.ID.ValueString(),
		RawResponse:       &remote,
	}
	if _, err := customrequests.GetRequestByResourceId(ctx, r.client.GetAdapter(), getConfig); err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, operation, r.ReadPermissions)
		return
	}
	if remote == nil {
		resp.Diagnostics.AddError("Error reading default connector group", fmt.Sprintf("Received nil connector group for ID: %s", state.ID.ValueString()))
		return
	}
	if remote.IsDefault == nil || !*remote.IsDefault {
		resp.Diagnostics.AddError(
			"Not the default connector group",
			fmt.Sprintf(
				"Connector group %s is not the tenant default connector group. %s only manages the default; "+
					"use microsoft365_graph_beta_applications_on_premises_connector_group for other connector groups. "+
					"If this was previously the default, run terraform state rm on this resource.",
				state.ID.ValueString(), ResourceName,
			),
		)
		return
	}

	MapRemoteStateToTerraform(&state, remote)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished Read Method: %s", ResourceName))
}

// Update handles the Update operation for the default connector group resource.
//
// Operation: Updates the name, and the region when it changed, of the default connector group
// API Calls:
//   - PATCH /onPremisesPublishingProfiles/applicationProxy/connectorGroups/{connectorGroupId}
//
// Reference: https://learn.microsoft.com/en-us/graph/api/connectorgroup-update?view=graph-rest-beta
func (r *OnPremisesDefaultConnectorGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state OnPremisesDefaultConnectorGroupResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Starting update of resource: %s with ID: %s", ResourceName, state.ID.ValueString()))

	ctx, cancel := crud.HandleTimeout(ctx, plan.Timeouts.Update, UpdateTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	body, patched := constructResource(&plan, &state)
	if patched && !r.patch(ctx, state.ID.ValueString(), body, constants.TfOperationUpdate, resp) {
		return
	}

	plan.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	opts := readBackOptions(constants.TfOperationUpdate, req.Plan, patched)
	readReq := resource.ReadRequest{State: resp.State, ProviderMeta: req.ProviderMeta}
	if err := crud.ReadWithRetry(ctx, r.Read, readReq, &crud.UpdateResponseContainer{UpdateResponse: resp}, opts); err != nil {
		resp.Diagnostics.AddError("Error reading resource state after update", fmt.Sprintf("Could not read resource state: %s: %s", ResourceName, err.Error()))
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished updating %s with ID: %s", ResourceName, state.ID.ValueString()))
}

// Delete handles the Delete operation for the default connector group resource.
//
// Operation: Removes Terraform state while retaining the system-managed default connector group
// API Calls:
//   - None (state only)
//
// Reference: https://learn.microsoft.com/en-us/graph/api/resources/connectorgroup?view=graph-rest-beta
func (r *OnPremisesDefaultConnectorGroupResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Info(ctx, fmt.Sprintf("Removing %s from Terraform state; the default connector group is left unchanged", ResourceName))
	resp.State.RemoveResource(ctx)
}

// readBackOptions waits for stable reads that reflect the plan only after a PATCH; without one there is nothing to wait
// for.
func readBackOptions(operation string, plan crud.AttributeGetter, patched bool) crud.ReadWithRetryOptions {
	if !patched {
		return crud.NewReadWithRetryOptions(operation, ResourceName)
	}
	predicate := crud.RequireStableReads(crud.AttributesMatchPredicate(plan, crud.AttributeMatchOptions{Paths: readbackPaths}))
	return crud.NewReadWithRetryOptions(operation, ResourceName, crud.ReadWithConsistencyPredicate(predicate))
}

// patch sends the PATCH body and reports errors on resp. PATCH returns 204 with no body.
func (r *OnPremisesDefaultConnectorGroupResource) patch(ctx context.Context, id string, body connectorGroupRequest, operation string, resp any) bool {
	patchConfig := customrequests.PatchRequestConfig{
		APIVersion:        customrequests.GraphAPIBeta,
		Endpoint:          r.ResourcePath,
		ResourceIDPattern: customrequests.ResourceIDPatternSegment,
		ResourceID:        id,
		RawBody:           body,
	}
	if err := customrequests.PatchRequestByResourceId(ctx, r.client.GetAdapter(), patchConfig); err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, operation, r.WritePermissions)
		return false
	}
	return true
}
