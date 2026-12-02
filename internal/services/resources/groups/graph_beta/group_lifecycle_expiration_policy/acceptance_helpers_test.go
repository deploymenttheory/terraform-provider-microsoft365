package graphBetaGroupLifecycleExpirationPolicy_test

import (
	"context"
	"testing"
	"time"

	msgraphbetasdk "github.com/microsoftgraph/msgraph-beta-sdk-go"
	graphmodels "github.com/microsoftgraph/msgraph-beta-sdk-go/models"
	"github.com/stretchr/testify/require"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/crud"
)

// lifecyclePolicyPreCheck makes the tenant-wide lifecycle policy slot available to an acceptance test.
//
// A tenant can hold only one group lifecycle policy, and a second POST fails with MaxExpirationPoliciesCountReached.
// Any existing policy is recorded and deleted before the test, and after the test any policy left behind is deleted and
// the recorded one is re-created. A policy with managedGroupTypes Selected is never touched, because deleting it would
// drop its per-group assignments, which the snapshot cannot restore.
func lifecyclePolicyPreCheck(t *testing.T) {
	t.Helper()
	mocks.TestAccPreCheck(t)
	client, err := acceptance.TestGraphClient()
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	existing := listLifecyclePolicies(ctx, t, client)
	for _, policy := range existing {
		if policy.GetManagedGroupTypes() != nil && *policy.GetManagedGroupTypes() == "Selected" {
			t.Skip("Skipping: the tenant's group lifecycle policy applies to selected groups, and deleting it for this test would lose those group assignments")
		}
	}

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cleanupCancel()
		deleteLifecyclePolicies(cleanupCtx, t, client)
		for _, policy := range existing {
			restore := graphmodels.NewGroupLifecyclePolicy()
			restore.SetGroupLifetimeInDays(policy.GetGroupLifetimeInDays())
			restore.SetManagedGroupTypes(policy.GetManagedGroupTypes())
			restore.SetAlternateNotificationEmails(policy.GetAlternateNotificationEmails())
			if _, err := client.GroupLifecyclePolicies().Post(cleanupCtx, restore, nil); err != nil {
				t.Errorf("restore original group lifecycle policy: %v", err)
				return
			}
		}
		err := crud.PollUntil(cleanupCtx, 5*time.Second, func(ctx context.Context) (bool, error) {
			response, err := client.GroupLifecyclePolicies().Get(ctx, nil)
			return err == nil && len(response.GetValue()) == len(existing), err
		})
		if err != nil {
			t.Errorf("wait for the original group lifecycle policy to be restored: %v", err)
		}
	})

	deleteLifecyclePolicies(ctx, t, client)
}

// listLifecyclePolicies returns the tenant's group lifecycle policies.
func listLifecyclePolicies(ctx context.Context, t *testing.T, client *msgraphbetasdk.GraphServiceClient) []graphmodels.GroupLifecyclePolicyable {
	t.Helper()
	response, err := client.GroupLifecyclePolicies().Get(ctx, nil)
	require.NoError(t, err)
	return response.GetValue()
}

// deleteLifecyclePolicies deletes every group lifecycle policy and waits until Graph lists none.
func deleteLifecyclePolicies(ctx context.Context, t *testing.T, client *msgraphbetasdk.GraphServiceClient) {
	t.Helper()
	for _, policy := range listLifecyclePolicies(ctx, t, client) {
		require.NoError(t, client.GroupLifecyclePolicies().ByGroupLifecyclePolicyId(*policy.GetId()).Delete(ctx, nil))
	}
	err := crud.PollUntil(ctx, 5*time.Second, func(ctx context.Context) (bool, error) {
		response, err := client.GroupLifecyclePolicies().Get(ctx, nil)
		return err == nil && len(response.GetValue()) == 0, err
	})
	require.NoError(t, err, "wait for group lifecycle policies to be deleted")
}
