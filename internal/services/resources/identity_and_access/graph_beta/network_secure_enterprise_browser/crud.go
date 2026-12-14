// Package graphBetaNetworkSecureEnterpriseBrowser manages the Global Secure Access with Microsoft Edge settings.
//
// SDK deviation: missing type
//
// Evidence:
//   - SDK: github.com/microsoftgraph/msgraph-beta-sdk-go@v0.169.0 has no secureEnterpriseBrowserConfig request builder
//     or model in networkaccess.
//   - Learn: no Graph API page. The endpoint and its internetAccess/privateAccess shape follow the Entra admin center's
//     requests to /networkAccess/secureEnterpriseBrowserConfig.
//   - Observed: live GET and PATCH on 2026-11-30. A PATCH with one key leaves the other setting unchanged; an empty
//     body returns 400, so updates with no change skip the request.
//
// Removal condition: the beta SDK ships a /networkAccess/secureEnterpriseBrowserConfig request builder and model.
package graphBetaNetworkSecureEnterpriseBrowser

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/crud"
	customrequests "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/custom_requests"
	kiotaerrors "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/errors/kiota"
)

// readbackMatch is what the read-back after a write waits for. Unconfigured settings are unknown in the plan and skipped.
var readbackMatch = crud.AttributeMatchOptions{Paths: crud.RootPaths("id", "internet_access_enabled", "private_access_enabled")}

// patchBrowserSettings sends the changed Microsoft Edge settings, and nothing when none changed: Graph rejects an
// empty body with 400.
func (r *NetworkSecureEnterpriseBrowserResource) patchBrowserSettings(ctx context.Context, body map[string]any) error {
	if len(body) == 0 {
		return nil
	}
	err := customrequests.PatchRequestByResourceId(ctx, r.client.GetAdapter(), customrequests.PatchRequestConfig{
		Endpoint:          r.ResourcePath,
		ResourceIDPattern: customrequests.ResourceIDPatternNone,
		RawBody:           body,
	})
	if err != nil {
		return fmt.Errorf("patch Microsoft Edge settings: %w", err)
	}
	return nil
}

// Create handles the Create operation for the Global Secure Access with Microsoft Edge settings.
//
// Operation: Adopts the tenant singleton and writes the configured settings
// API Calls:
//   - PATCH /networkAccess/secureEnterpriseBrowserConfig (skipped when no setting is configured)
//   - GET /networkAccess/secureEnterpriseBrowserConfig
//
// Note: There is no create API; the settings always exist. The id is saved before the read-back so a lagging replica
// cannot lose the adoption, and the read-back fills the settings left unconfigured.
func (r *NetworkSecureEnterpriseBrowserResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan NetworkSecureEnterpriseBrowserResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := crud.HandleTimeout(ctx, plan.Timeouts.Create, CreateTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	if err := r.patchBrowserSettings(ctx, constructResource(plan, NetworkSecureEnterpriseBrowserResourceModel{})); err != nil {
		kiotaerrors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationCreate, r.WritePermissions)
		return
	}
	plan.ID = types.StringValue(singletonID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	opts := crud.NewReadWithRetryOptions(constants.TfOperationCreate, ResourceName,
		crud.ReadWithConsistencyPredicate(crud.AttributesMatchPredicate(req.Plan, readbackMatch)))
	readRequest := resource.ReadRequest{State: resp.State, ProviderMeta: req.ProviderMeta}
	if err := crud.ReadWithRetry(ctx, r.Read, readRequest, &crud.CreateResponseContainer{CreateResponse: resp}, opts); err != nil {
		resp.Diagnostics.AddError("Error reading Microsoft Edge settings after create", err.Error())
	}
}

// Read handles the Read operation for the Global Secure Access with Microsoft Edge settings.
//
// Operation: Retrieves the tenant singleton
// API Calls:
//   - GET /networkAccess/secureEnterpriseBrowserConfig
//
// Note: The singleton cannot be deleted, so an error response or a body without both settings keeps the existing
// state instead of removing the resource.
func (r *NetworkSecureEnterpriseBrowserResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state NetworkSecureEnterpriseBrowserResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := crud.HandleTimeout(ctx, state.Timeouts.Read, ReadTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	var remote browserSettings
	getConfig := customrequests.GetRequestConfig{
		Endpoint:          r.ResourcePath,
		ResourceIDPattern: customrequests.ResourceIDPatternNone,
		RawResponse:       &remote,
	}
	if _, err := customrequests.GetRequestByResourceId(ctx, r.client.GetAdapter(), getConfig); err != nil {
		options := kiotaerrors.GraphErrorOptions{PreserveStateOnReadBadRequest: true, PreserveStateOnReadNotFound: true}
		kiotaerrors.HandleKiotaGraphErrorWithOptions(ctx, err, resp, constants.TfOperationRead, r.ReadPermissions, options)
		return
	}
	if err := MapRemoteStateToTerraform(&state, remote); err != nil {
		resp.Diagnostics.AddError("Invalid Graph response", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles the Update operation for the Global Secure Access with Microsoft Edge settings.
//
// Operation: Writes the settings that changed
// API Calls:
//   - PATCH /networkAccess/secureEnterpriseBrowserConfig (only the changed settings; skipped when none changed)
//   - GET /networkAccess/secureEnterpriseBrowserConfig
//
// Note: The read-back waits until Graph reflects the plan, so the next refresh does not see a stale replica as drift.
func (r *NetworkSecureEnterpriseBrowserResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state NetworkSecureEnterpriseBrowserResourceModel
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

	if err := r.patchBrowserSettings(ctx, constructResource(plan, state)); err != nil {
		kiotaerrors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationUpdate, r.WritePermissions)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	opts := crud.NewReadWithRetryOptions(constants.TfOperationUpdate, ResourceName,
		crud.ReadWithConsistencyPredicate(crud.AttributesMatchPredicate(req.Plan, readbackMatch)))
	readRequest := resource.ReadRequest{State: resp.State, ProviderMeta: req.ProviderMeta}
	if err := crud.ReadWithRetry(ctx, r.Read, readRequest, &crud.UpdateResponseContainer{UpdateResponse: resp}, opts); err != nil {
		resp.Diagnostics.AddError("Error reading Microsoft Edge settings after update", err.Error())
	}
}

// Delete handles the Delete operation for the Global Secure Access with Microsoft Edge settings.
//
// Operation: Removes the settings from Terraform state
// API Calls: none; the singleton cannot be deleted, so the tenant keeps its current settings
func (r *NetworkSecureEnterpriseBrowserResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.State.RemoveResource(ctx)
}
