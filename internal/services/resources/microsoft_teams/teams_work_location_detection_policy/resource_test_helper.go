package teamsAdminAPIMicrosoftTeamsTeamsWorkLocationDetectionPolicy

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-testing/terraform"

	sdkclient "github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance"
)

// TeamsWorkLocationDetectionPolicyTestResource checks the live policy for acceptance assertions.
type TeamsWorkLocationDetectionPolicyTestResource struct{}

// Exists looks up the exact policy ID recorded in Terraform state.
func (r TeamsWorkLocationDetectionPolicyTestResource) Exists(ctx context.Context, _ any, state *terraform.InstanceState) (*bool, error) {
	sdk, err := acceptance.TestTeamsClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("configure the Teams client for policy verification: %w", err)
	}
	defer sdk.Close()

	_, _, err = sdk.TeamsAdminAPI.TeamsWorkLocationDetectionPolicies.GetById(ctx, state.ID)
	var apiError *sdkclient.APIError
	if err != nil && (!errors.As(err, &apiError) || apiError.StatusCode != http.StatusNotFound) {
		return nil, fmt.Errorf("verify Teams policy %q: %w", state.ID, err)
	}
	exists := err == nil
	return &exists, nil
}
