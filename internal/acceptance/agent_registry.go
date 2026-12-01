package acceptance

import (
	"context"
	"testing"
	"time"

	errors "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/errors/kiota"
)

// SkipIfAgentRegistryUnavailable skips an acceptance test when the deprecated Microsoft Graph beta /agentRegistry
// APIs cannot serve requests in the test tenant.
//
// Microsoft deprecated the Agent Registry APIs in April 2026 in favour of Agent 365. The acceptance tenant returned 404
// for agent instance creation from October 2026 and 502 UnknownError for every /agentRegistry route from November 2026,
// including a plain list, while the app held every AgentInstance, AgentCardManifest and AgentCollection permission.
// Those statuses mean the service is unavailable, not that the provider is wrong, so the test is skipped rather than
// failed. Any other error is left for the test itself to report.
func SkipIfAgentRegistryUnavailable(t *testing.T) {
	t.Helper()
	client, err := TestGraphClient()
	if err != nil {
		t.Fatalf("create Graph client: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	_, err = client.AgentRegistry().AgentInstances().Get(ctx, nil)
	if err == nil {
		return
	}
	switch status := errors.GraphError(ctx, err).StatusCode; status {
	case 404, 502, 503:
		t.Skipf("Skipping: the deprecated Microsoft Graph /agentRegistry API returned HTTP %d in this tenant; see %s", status, agentRegistryConvergenceURL)
	}
}

// agentRegistryConvergenceURL is Microsoft's page on moving the Agent Registry to Agent 365.
const agentRegistryConvergenceURL = "https://learn.microsoft.com/en-us/entra/agent-id/agent-registry-convergence"
