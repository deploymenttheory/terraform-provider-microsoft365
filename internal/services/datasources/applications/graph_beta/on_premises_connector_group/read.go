// Package graphBetaApplicationsOnPremisesConnectorGroup reads application proxy connector groups.
//
// SDK deviation: unknown enum value
//
// Evidence:
//   - SDK: github.com/microsoftgraph/msgraph-beta-sdk-go@v0.171.0, models.ConnectorGroupRegion.
//     ParseConnectorGroupRegion knows nam, eur, aus, asia, ind and unknownFutureValue, and
//     returns nil for anything else.
//   - Learn: https://learn.microsoft.com/en-us/graph/api/resources/connectorgroup?view=graph-rest-beta
//     does not list "japan" as a region either.
//   - Observed: 2026-07-05, GET /beta/onPremisesPublishingProfiles/applicationProxy/connectorGroups
//     returned the default connector group with "region": "japan", which the SDK model drops.
//     Requests therefore go through custom_requests in raw JSON mode, as in the
//     on_premises_connector_group resource.
//
// Removal condition: models.ConnectorGroupRegion includes every region Graph returns
// (at least japan), and models.ConnectorGroupType includes the values Learn documents.
package graphBetaApplicationsOnPremisesConnectorGroup

import (
	"context"
	stderrors "errors"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/crud"
	customrequests "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/custom_requests"
	errors "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/errors/kiota"
)

var (
	errConnectorGroupNotFound  = stderrors.New("no connector group found")
	errMultipleConnectorGroups = stderrors.New("more than one connector group found, use id to select one")
)

// Read handles the Read operation for the connector group data source.
//
// Operation: Retrieves a connector group by ID, by name, or as the tenant default
// API Calls:
//   - GET /onPremisesPublishingProfiles/applicationProxy/connectorGroups/{connectorGroupId} (id lookup)
//   - GET /onPremisesPublishingProfiles/applicationProxy/connectorGroups (name and is_default lookups)
//
// Reference: https://learn.microsoft.com/en-us/graph/api/connectorgroup-list?view=graph-rest-beta
// Note: The collection is filtered by the provider; which $filter expressions this beta endpoint accepts is not verified
func (d *OnPremisesConnectorGroupDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var object OnPremisesConnectorGroupDataSourceModel

	tflog.Debug(ctx, fmt.Sprintf("Starting Read method for datasource: %s", DataSourceName))

	resp.Diagnostics.Append(req.Config.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, object.Timeouts.Read, ReadTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	var connectorGroup *connectorGroupResponse

	if !object.ID.IsNull() {
		// Graph returns 404 for an uppercase connector group ID. A response with no body leaves connectorGroup nil.
		getConfig := customrequests.GetRequestConfig{
			APIVersion:        customrequests.GraphAPIBeta,
			Endpoint:          d.ResourcePath,
			ResourceIDPattern: customrequests.ResourceIDPatternSegment,
			ResourceID:        strings.ToLower(object.ID.ValueString()),
			RawResponse:       &connectorGroup,
		}
		if _, err := customrequests.GetRequestByResourceId(ctx, d.client.GetAdapter(), getConfig); err != nil {
			errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationRead, d.ReadPermissions)
			return
		}
		if connectorGroup == nil {
			resp.Diagnostics.AddError("Error reading connector group", fmt.Sprintf("Received nil connector group for ID: %s", object.ID.ValueString()))
			return
		}
	} else {
		var collection connectorGroupCollectionResponse
		listConfig := customrequests.GetRequestConfig{
			APIVersion:  customrequests.GraphAPIBeta,
			Endpoint:    d.ResourcePath,
			RawResponse: &collection,
		}
		if _, err := customrequests.GetRequest(ctx, d.client.GetAdapter(), listConfig, nil, nil); err != nil {
			errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationRead, d.ReadPermissions)
			return
		}

		var err error
		if connectorGroup, err = selectConnectorGroup(collection.Value, &object); err != nil {
			resp.Diagnostics.AddError("Error finding connector group", err.Error())
			return
		}
	}

	MapRemoteStateToDataSource(ctx, &object, connectorGroup)

	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished Datasource Read Method: %s", DataSourceName))
}

// selectConnectorGroup returns the only connector group matching the configured name, or the tenant default when no
// name is configured. Zero or several matches are errors, so the data source never picks a group arbitrarily.
func selectConnectorGroup(connectorGroups []connectorGroupResponse, config *OnPremisesConnectorGroupDataSourceModel) (*connectorGroupResponse, error) {
	criteria := "is_default = true"
	matches := func(group *connectorGroupResponse) bool {
		return group.IsDefault != nil && *group.IsDefault
	}
	if !config.Name.IsNull() {
		name := config.Name.ValueString()
		criteria = fmt.Sprintf("name = %q", name)
		matches = func(group *connectorGroupResponse) bool {
			return group.Name != nil && strings.EqualFold(*group.Name, name)
		}
	}

	var found []*connectorGroupResponse
	for i := range connectorGroups {
		if matches(&connectorGroups[i]) {
			found = append(found, &connectorGroups[i])
		}
	}

	switch len(found) {
	case 0:
		if config.Name.IsNull() {
			return nil, fmt.Errorf("%w with %s, check that Application Proxy is enabled for the tenant", errConnectorGroupNotFound, criteria)
		}
		return nil, fmt.Errorf("%w with %s", errConnectorGroupNotFound, criteria)
	case 1:
		return found[0], nil
	default:
		return nil, fmt.Errorf("%w: %d groups have %s", errMultipleConnectorGroups, len(found), criteria)
	}
}
