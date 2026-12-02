package graphBetaApplicationIdentifierUri

import (
	"context"
	stderrors "errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/crud"
	errors "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/errors/kiota"
	sharedmodels "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/shared_models/graph_beta"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// ErrIdentifierUriExists is returned when the identifier URI being added is already on the application.
var ErrIdentifierUriExists = stderrors.New("identifier URI already exists on the application")

// identifierUriRetryOptions retries a write Graph rejects with 412 Request_EtagMismatch. Each write replaces the
// application's full identifierUris list, and Graph rejects it when it follows another write to the application before
// that write has settled. Every attempt reads the list again, so a retry never sends a stale list.
func identifierUriRetryOptions(operation, applicationID string) crud.PreconditionRetryOptions {
	return crud.PreconditionRetryOptions{
		StatusCodes:      []int{http.StatusPreconditionFailed},
		ErrorCodes:       []string{"Request_EtagMismatch", "PreconditionFailed"},
		Operation:        operation,
		ResourceTypeName: ResourceName,
		LogFields:        map[string]any{"application_id": applicationID},
	}
}

// readbackMatch is what the read-back after Create waits for: a populated id and the written application and identifier URI.
var readbackMatch = crud.AttributeMatchOptions{Paths: crud.RootPaths("application_id", "identifier_uri"), RequireKnown: crud.RootPaths("id")}

// Create handles the Create operation for Application Identifier URI resources.
//
// Operation: Adds an identifier URI to an application
// API Calls:
//   - GET /applications/{applicationId} (to retrieve existing URIs)
//   - PATCH /applications/{applicationId} (to update with new URI)
//
// Reference: https://learn.microsoft.com/en-us/graph/api/application-update?view=graph-rest-beta
func (r *ApplicationIdentifierUriResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var object ApplicationIdentifierUriResourceModel

	tflog.Debug(ctx, fmt.Sprintf("Starting creation of resource: %s", ResourceName))

	resp.Diagnostics.Append(req.Plan.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	applicationID := object.ApplicationID.ValueString()
	identifierUri := object.IdentifierUri.ValueString()

	// Identifier URIs of one application are written one at a time, because each write replaces the full list. The lock
	// is taken before the operation timeout starts, so waiting on sibling URIs does not consume this resource's timeout.
	unlock, err := crud.AcquireKeyedLock(ctx, ResourceName, applicationID)
	if err != nil {
		resp.Diagnostics.AddError("Error waiting for application identifier URI lock", err.Error())
		return
	}
	defer unlock()

	ctx, cancel := crud.HandleTimeout(ctx, object.Timeouts.Create, CreateTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	tflog.Debug(ctx, fmt.Sprintf("Adding identifier URI to application_id: %s", applicationID))

	attempt := 0
	addIdentifierUri := func(ctx context.Context) error {
		attempt++
		application, err := r.client.Applications().ByApplicationId(applicationID).Get(ctx, nil)
		if err != nil {
			return fmt.Errorf("get application %s: %w", applicationID, err)
		}

		existingUris := application.GetIdentifierUris()
		if slices.Contains(existingUris, identifierUri) {
			// A PATCH that Graph answered with 412 can still have been applied
			if attempt > 1 {
				return nil
			}
			return fmt.Errorf("%w: %s", ErrIdentifierUriExists, identifierUri)
		}

		requestBody, err := constructResource(ctx, &object, existingUris)
		if err != nil {
			return err
		}

		if _, err := r.client.Applications().ByApplicationId(applicationID).Patch(ctx, requestBody, nil); err != nil {
			return fmt.Errorf("update identifier URIs of application %s: %w", applicationID, err)
		}
		return nil
	}

	err = crud.WriteWithPreconditionRetry(ctx, addIdentifierUri, identifierUriRetryOptions(constants.TfOperationCreate, applicationID))
	if stderrors.Is(err, ErrIdentifierUriExists) {
		resp.Diagnostics.AddError("Identifier URI already exists", fmt.Sprintf("The identifier URI %s already exists on the application", identifierUri))
		return
	}
	if err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationCreate, r.WritePermissions)
		return
	}

	object.Id = types.StringValue(fmt.Sprintf("%s/%s", object.ApplicationID.ValueString(), object.IdentifierUri.ValueString()))

	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readReq := resource.ReadRequest{State: resp.State, ProviderMeta: req.ProviderMeta}
	stateContainer := &crud.CreateResponseContainer{CreateResponse: resp}

	opts := crud.DefaultReadWithRetryOptions()
	opts.Operation = constants.TfOperationCreate
	opts.ResourceTypeName = ResourceName
	opts.ConsistencyPredicate = crud.AttributesMatchPredicate(resp.State, readbackMatch)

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

// Read handles the Read operation for Application Identifier URI resources.
//
// Operation: Retrieves application to verify identifier URI exists
// API Calls:
//   - GET /applications/{applicationId}
//
// Reference: https://learn.microsoft.com/en-us/graph/api/application-get?view=graph-rest-beta
func (r *ApplicationIdentifierUriResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var object ApplicationIdentifierUriResourceModel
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

	ctx, cancel := crud.HandleTimeout(ctx, object.Timeouts.Read, ReadTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	identity.ID = object.Id.ValueString()

	if resp.Identity != nil {
		resp.Diagnostics.Append(resp.Identity.Set(ctx, identity)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	applicationID := object.ApplicationID.ValueString()

	tflog.Debug(ctx, fmt.Sprintf("Reading %s with identifier_uri: %s", ResourceName, object.IdentifierUri.ValueString()))

	application, err := r.client.
		Applications().
		ByApplicationId(applicationID).
		Get(ctx, nil)

	if err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, operation, r.ReadPermissions)
		return
	}

	MapRemoteResourceStateToTerraform(ctx, &object, application)

	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished Read Method: %s", ResourceName))
}

// Update handles the Update operation for Application Identifier URI resources.
//
// Operation: Not supported - identifier URIs require recreation
// Note: Both application_id and identifier_uri are ForceNew, so updates will not be called
func (r *ApplicationIdentifierUriResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// This should never be called since both attributes are ForceNew
	resp.Diagnostics.AddError(
		"Update Not Supported",
		"Application identifier URI resources cannot be updated. Both application_id and identifier_uri require recreation.",
	)
}

// Delete handles the Delete operation for Application Identifier URI resources.
//
// Operation: Removes an identifier URI from an application
// API Calls:
//   - GET /applications/{applicationId} (to retrieve existing URIs)
//   - PATCH /applications/{applicationId} (to update without the URI)
//
// Reference: https://learn.microsoft.com/en-us/graph/api/application-update?view=graph-rest-beta
func (r *ApplicationIdentifierUriResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var object ApplicationIdentifierUriResourceModel

	tflog.Debug(ctx, fmt.Sprintf("Starting Delete of resource: %s", ResourceName))

	resp.Diagnostics.Append(req.State.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	applicationID := object.ApplicationID.ValueString()
	identifierUri := object.IdentifierUri.ValueString()

	unlock, err := crud.AcquireKeyedLock(ctx, ResourceName, applicationID)
	if err != nil {
		resp.Diagnostics.AddError("Error waiting for application identifier URI lock", err.Error())
		return
	}
	defer unlock()

	ctx, cancel := crud.HandleTimeout(ctx, object.Timeouts.Delete, DeleteTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	tflog.Debug(ctx, fmt.Sprintf("Removing identifier URI %s from application: %s", identifierUri, applicationID))

	removeIdentifierUri := func(ctx context.Context) error {
		application, err := r.client.Applications().ByApplicationId(applicationID).Get(ctx, nil)
		if err != nil {
			return fmt.Errorf("get application %s: %w", applicationID, err)
		}

		existingUris := application.GetIdentifierUris()
		if !slices.Contains(existingUris, identifierUri) {
			return nil
		}

		requestBody, err := constructDeleteResource(ctx, identifierUri, existingUris)
		if err != nil {
			return err
		}

		if _, err := r.client.Applications().ByApplicationId(applicationID).Patch(ctx, requestBody, nil); err != nil {
			return fmt.Errorf("update identifier URIs of application %s: %w", applicationID, err)
		}
		return nil
	}

	if err := crud.WriteWithPreconditionRetry(ctx, removeIdentifierUri, identifierUriRetryOptions(constants.TfOperationDelete, applicationID)); err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationDelete, r.WritePermissions)
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Successfully removed identifier URI: %s", identifierUri))
	tflog.Debug(ctx, fmt.Sprintf("Finished Delete Method: %s", ResourceName))
}
