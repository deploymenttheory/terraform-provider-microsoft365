package graphBetaIdentityAndAccessDeviceRegistrationPolicy

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	abstractions "github.com/microsoft/kiota-abstractions-go"
	graphmodels "github.com/microsoftgraph/msgraph-beta-sdk-go/models"
	"github.com/microsoftgraph/msgraph-beta-sdk-go/models/odataerrors"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/crud"
	errors "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/errors/kiota"
	sharedmodels "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/shared_models/graph_beta"
)

// readbackMatch is what the read-back after Update waits for: a populated id and the written settings.
var readbackMatch = crud.AttributeMatchOptions{
	Paths:        crud.RootPaths("user_device_quota", "multi_factor_auth_configuration", "local_admin_password", "azure_ad_registration", "azure_ad_join"),
	RequireKnown: crud.RootPaths("id"),
}

// Create handles the Create operation for device registration policy resources.
//
// Operation: The deviceRegistrationPolicy is a singleton that always exists in the tenant and has no POST
// endpoint. Create reads the current policy, merges the configured values over it and replaces it with PUT.
// API Calls:
//   - GET /policies/deviceRegistrationPolicy
//   - PUT /policies/deviceRegistrationPolicy
//
// Reference: https://learn.microsoft.com/en-us/graph/api/deviceregistrationpolicy-update?view=graph-rest-beta
func (r *DeviceRegistrationPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var object DeviceRegistrationPolicyResourceModel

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

	requestBody, err := constructResource(ctx, r.client, &object)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error constructing resource",
			fmt.Sprintf("Could not construct resource: %s: %s", ResourceName, err.Error()),
		)
		return
	}

	err = r.putDeviceRegistrationPolicy(ctx, requestBody)
	if err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationCreate, r.WritePermissions)
		return
	}

	// This is a singleton resource: set the static ID so the subsequent Read can locate the state entry.
	object.ID = types.StringValue(singletonID)

	tflog.Debug(ctx, fmt.Sprintf("Successfully adopted %s with ID: %s", ResourceName, object.ID.ValueString()))

	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readReq := resource.ReadRequest{State: resp.State, ProviderMeta: req.ProviderMeta}
	stateContainer := &crud.CreateResponseContainer{CreateResponse: resp}

	opts := crud.DefaultReadWithRetryOptions()
	opts.Operation = constants.TfOperationCreate
	opts.ResourceTypeName = ResourceName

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

// Read handles the Read operation for device registration policy resources.
//
// Operation: Retrieves the tenant device registration policy
// API Calls:
//   - GET /policies/deviceRegistrationPolicy
//
// Reference: https://learn.microsoft.com/en-us/graph/api/deviceregistrationpolicy-get?view=graph-rest-beta
func (r *DeviceRegistrationPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var object DeviceRegistrationPolicyResourceModel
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

	identity.ID = singletonID

	if resp.Identity != nil {
		resp.Diagnostics.Append(resp.Identity.Set(ctx, identity)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	remoteResource, err := r.client.
		Policies().
		DeviceRegistrationPolicy().
		Get(ctx, nil)
	if err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, operation, r.ReadPermissions)
		return
	}

	object = MapRemoteResourceStateToTerraform(ctx, object, remoteResource)

	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished Read Method: %s", ResourceName))
}

// Update handles the Update operation for device registration policy resources.
//
// Operation: Reads the current policy, merges the configured values over it and replaces it with PUT
// API Calls:
//   - GET /policies/deviceRegistrationPolicy
//   - PUT /policies/deviceRegistrationPolicy
//
// Reference: https://learn.microsoft.com/en-us/graph/api/deviceregistrationpolicy-update?view=graph-rest-beta
func (r *DeviceRegistrationPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan DeviceRegistrationPolicyResourceModel
	var state DeviceRegistrationPolicyResourceModel

	tflog.Debug(ctx, fmt.Sprintf("Updating %s", ResourceName))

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

	requestBody, err := constructResource(ctx, r.client, &plan)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error constructing resource",
			fmt.Sprintf("Could not construct resource: %s: %s", ResourceName, err.Error()),
		)
		return
	}

	err = r.putDeviceRegistrationPolicy(ctx, requestBody)
	if err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationUpdate, r.WritePermissions)
		return
	}

	resp.Diagnostics.Append(crud.CarryPlannedTimeouts(ctx, req.Plan, &resp.State)...)
	readReq := resource.ReadRequest{State: resp.State, ProviderMeta: req.ProviderMeta}
	stateContainer := &crud.UpdateResponseContainer{UpdateResponse: resp}

	opts := crud.DefaultReadWithRetryOptions()
	opts.Operation = constants.TfOperationUpdate
	opts.ResourceTypeName = ResourceName
	// The read-back must reflect the request body as Graph applies it, not the plan.
	expected := tfsdk.State{Schema: resp.State.Schema}
	resp.Diagnostics.Append(expected.Set(ctx, MapRemoteResourceStateToTerraform(ctx, plan, requestBody))...)
	if resp.Diagnostics.HasError() {
		return
	}
	opts.ConsistencyPredicate = crud.AttributesMatchPredicate(expected, readbackMatch)

	err = crud.ReadWithRetry(ctx, r.Read, readReq, stateContainer, opts)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading resource state after update",
			fmt.Sprintf("Could not read resource state: %s: %s", ResourceName, err.Error()),
		)
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished updating %s with ID: %s", ResourceName, singletonID))
}

// Delete handles the Delete operation for device registration policy resources.
//
// Operation: The singleton policy cannot be deleted. Delete only removes the resource from Terraform
// state and leaves the tenant policy as it is.
// API Calls:
//   - None (state only)
//
// Reference: https://learn.microsoft.com/en-us/graph/api/resources/deviceregistrationpolicy?view=graph-rest-beta
func (r *DeviceRegistrationPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Debug(ctx, fmt.Sprintf("Starting deletion of resource: %s", ResourceName))

	tflog.Info(ctx, fmt.Sprintf("Removing %s from Terraform state; the tenant device registration policy is left unchanged", ResourceName))

	resp.State.RemoveResource(ctx)

	tflog.Debug(ctx, fmt.Sprintf("Finished Delete Method: %s", ResourceName))
}

// putDeviceRegistrationPolicy replaces the tenant device registration policy.
//
// The SDK request builder exposes only GET for this singleton, so the PUT reuses the builder's request
// information with the method changed. Authentication, middleware and OData error mapping still go
// through the SDK adapter.
func (r *DeviceRegistrationPolicyResource) putDeviceRegistrationPolicy(ctx context.Context, requestBody graphmodels.DeviceRegistrationPolicyable) error {
	requestInfo, err := r.client.
		Policies().
		DeviceRegistrationPolicy().
		ToGetRequestInformation(ctx, nil)
	if err != nil {
		return fmt.Errorf("build device registration policy PUT request: %w", err)
	}

	requestInfo.Method = abstractions.PUT
	if err := requestInfo.SetContentFromParsable(ctx, r.client.GetAdapter(), "application/json", requestBody); err != nil {
		return fmt.Errorf("serialize device registration policy PUT request: %w", err)
	}

	errorMapping := abstractions.ErrorMappings{
		"XXX": odataerrors.CreateODataErrorFromDiscriminatorValue,
	}

	_, err = r.client.GetAdapter().Send(ctx, requestInfo, graphmodels.CreateDeviceRegistrationPolicyFromDiscriminatorValue, errorMapping)
	return err //nolint:wrapcheck // Keep the Kiota error type for shared Graph HTTP status handling.
}
