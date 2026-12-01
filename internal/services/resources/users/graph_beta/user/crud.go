package graphBetaUsersUser

import (
	"context"
	"fmt"
	"time"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/crud"
	graphBetaDirectory "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/crud/graph_beta/directory"
	errors "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/errors/kiota"
	sharedmodels "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/shared_models/graph_beta"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	graphmodels "github.com/microsoftgraph/msgraph-beta-sdk-go/models"
	"github.com/microsoftgraph/msgraph-beta-sdk-go/users"
)

// readbackAttributes are the attributes readbackMatch compares.
var readbackAttributes = []string{
	"display_name", "account_enabled", "age_group", "business_phones", "city", "company_name", "consent_provided_for_minor", "country", "department",
	"employee_hire_date", "employee_id", "employee_type", "fax_number", "given_name", "job_title", "mail_nickname", "manager_id", "mobile_phone",
	"office_location", "on_premises_immutable_id", "other_mails", "password_policies", "postal_code", "preferred_data_location", "preferred_language",
	"preferred_name", "show_in_address_list", "state", "street_address", "surname", "usage_location", "user_principal_name", "user_type",
}

// readbackMatch is what the read-back after Update waits for: a populated id and user principal name, and the written fields.
var readbackMatch = crud.AttributeMatchOptions{
	Paths:              crud.RootPaths(readbackAttributes...),
	RequireKnown:       crud.RootPaths("id", "user_principal_name"),
	IgnoreNullExpected: true,
}

// Create handles the Create operation for user resources.
//
// Operation: Creates a new user
// API Calls:
//   - POST /users
//
// Reference: https://learn.microsoft.com/en-us/graph/api/user-post-users?view=graph-rest-beta
func (r *UserResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan UserResourceModel
	var hcl UserResourceModel

	tflog.Debug(ctx, fmt.Sprintf("Starting creation of resource: %s", ResourceName))

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Get hcl values for write-only password_profile fields
	resp.Diagnostics.Append(req.Config.Get(ctx, &hcl)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, plan.Timeouts.Create, CreateTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	// Merge write-only password_profile from config (all fields are write-only)
	constructModel := plan
	constructModel.PasswordProfile = hcl.PasswordProfile

	requestBody, err := constructResource(ctx, &constructModel)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error constructing resource",
			fmt.Sprintf("Could not construct resource: %s: %s", ResourceName, err.Error()),
		)
		return
	}

	user, err := r.client.
		Users().
		Post(ctx, requestBody, nil)

	if err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationCreate, r.WritePermissions)
		return
	}

	plan.ID = types.StringValue(*user.GetId())

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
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

// Read handles the Read operation for user resources.
//
// Operation: Retrieves user details including custom security attributes and manager
// API Calls:
//   - GET /users/{id}
//   - GET /users/{id}?$select=customSecurityAttributes
//   - GET /users/{id}/manager
//
// Reference: https://learn.microsoft.com/en-us/graph/api/user-get?view=graph-rest-beta
func (r *UserResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state UserResourceModel
	var identity sharedmodels.ResourceIdentity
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

	tflog.Debug(ctx, fmt.Sprintf("Reading %s with ID: %s", ResourceName, state.ID.ValueString()))

	ctx, cancel := crud.HandleTimeout(ctx, state.Timeouts.Read, ReadTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	identity.ID = state.ID.ValueString()

	if resp.Identity != nil {
		resp.Diagnostics.Append(resp.Identity.Set(ctx, identity)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	// First API call: get standard user properties
	user, err := r.client.
		Users().
		ByUserId(state.ID.ValueString()).
		Get(ctx, nil)

	if err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, operation, r.ReadPermissions)
		return
	}

	// Second API call: get custom security attributes (requires explicit $select)
	csaRequestConfig := &users.UserItemRequestBuilderGetRequestConfiguration{
		QueryParameters: &users.UserItemRequestBuilderGetQueryParameters{
			Select: []string{"customSecurityAttributes"},
		},
	}

	userWithCSA, err := r.client.
		Users().
		ByUserId(state.ID.ValueString()).
		Get(ctx, csaRequestConfig)

	if err != nil {
		// Log warning but don't fail - CSA might not be configured or user might not have permissions
		tflog.Warn(ctx, "Failed to fetch custom security attributes, continuing without them", map[string]any{
			"error": err.Error(),
		})
		userWithCSA = nil
	}

	// Third API call: get manager (separate endpoint)
	var manager graphmodels.DirectoryObjectable
	manager, err = r.client.
		Users().
		ByUserId(state.ID.ValueString()).
		Manager().
		Get(ctx, nil)

	if err != nil {
		// Log debug but don't fail - user might not have a manager assigned
		tflog.Debug(ctx, "Failed to fetch manager, continuing without it", map[string]any{
			"error": err.Error(),
		})
		manager = nil
	}

	MapRemoteStateToTerraform(ctx, &state, user, userWithCSA, manager)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished Read Method: %s", ResourceName))
}

// Update handles the Update operation for user resources.
//
// Operation: Updates user properties
// API Calls:
//   - PATCH /users/{id}
//
// Reference: https://learn.microsoft.com/en-us/graph/api/user-update?view=graph-rest-beta
// Note: password_profile is write-only and excluded from update requests
func (r *UserResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan UserResourceModel
	var state UserResourceModel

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

	plan.ID = state.ID

	// password_profile is write-only (used only for initial provisioning)
	// Never send password_profile on updates - set to nil to exclude from request
	plan.PasswordProfile = nil
	tflog.Debug(ctx, "Excluding write-only password_profile from update request")

	requestBody, err := constructResource(ctx, &plan)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error constructing resource for update method",
			fmt.Sprintf("Could not construct resource: %s: %s", ResourceName, err.Error()),
		)
		return
	}

	_, err = r.client.
		Users().
		ByUserId(state.ID.ValueString()).
		Patch(ctx, requestBody, nil)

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
	opts.ConsistencyPredicate = crud.AttributesMatchPredicate(req.Plan, readbackMatch)

	err = crud.ReadWithRetry(ctx, r.Read, readReq, stateContainer, opts)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading resource state after update",
			fmt.Sprintf("Could not read resource state: %s: %s", ResourceName, err.Error()),
		)
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished updating %s with ID: %s", ResourceName, state.ID.ValueString()))
}

// Delete handles the Delete operation for user resources.
//
// Operation: Deletes user with optional hard delete
// API Calls:
//   - DELETE /users/{id}
//   - GET /directory/deletedItems/{id} (verification after soft delete)
//   - DELETE /directory/deletedItems/{id} (if hard_delete is true)
//   - GET /directory/deletedItems/{id} (verification after hard delete)
//
// Reference: https://learn.microsoft.com/en-us/graph/api/user-delete?view=graph-rest-beta
// Note: When hard_delete is true, performs soft delete then permanent deletion from directory deleted items after eventual consistency delay
func (r *UserResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data UserResourceModel

	tflog.Debug(ctx, fmt.Sprintf("Starting deletion of resource: %s", ResourceName))

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, data.Timeouts.Delete, DeleteTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	userId := data.ID.ValueString()

	softDeleteFunc := func(ctx context.Context) error {
		return r.client.
			Users().
			ByUserId(userId).
			Delete(ctx, nil)
	}

	deleteOpts := graphBetaDirectory.DeleteOptions{
		ResourceType: graphBetaDirectory.ResourceTypeUser,
		ResourceID:   userId,
		ResourceName: data.DisplayName.ValueString(),
	}

	err := graphBetaDirectory.ExecuteDeleteWithVerification(
		ctx,
		r.client,
		softDeleteFunc,
		data.HardDelete.ValueBool(),
		deleteOpts,
	)

	if err != nil {
		resp.Diagnostics.AddError(
			"Delete Failed",
			fmt.Sprintf("Failed to delete %s: %s", ResourceName, err.Error()),
		)
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Removing %s from Terraform state", ResourceName))

	resp.State.RemoveResource(ctx)

	tflog.Debug(ctx, fmt.Sprintf("Finished Delete Method: %s", ResourceName))
}
