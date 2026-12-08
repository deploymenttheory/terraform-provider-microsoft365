package graphBetaConditionalAccessPolicy_test

import (
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/destroy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/testlog"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// This is a real-tenant test. The rule must reference an existing custom security
// attribute, and the test app needs attribute-definition access. Missing premium
// prerequisites are not modeled as a successful create in this test.
func TestAccResourceConditionalAccessPolicy_WorkloadFilter5066(t *testing.T) {
	if os.Getenv("TF_ACC_CA_WORKLOAD_IDENTITIES_PREMIUM") != "1" {
		t.Skip("requires TF_ACC_CA_WORKLOAD_IDENTITIES_PREMIUM=1 in a licensed tenant")
	}
	rule := os.Getenv("TF_ACC_CA_SERVICE_PRINCIPAL_FILTER_RULE")
	if rule == "" {
		t.Skip("set TF_ACC_CA_SERVICE_PRINCIPAL_FILTER_RULE to a valid rule for an existing custom security attribute")
	}
	name := "acc-test-issue5066-" + uuid.NewString()
	config := func(state string, explicitAgentLists bool) string {
		agentLists := ""
		if explicitAgentLists {
			agentLists = "include_agent_id_service_principals = []\nexclude_agent_id_service_principals = []"
		}
		return fmt.Sprintf(`
resource "microsoft365_graph_beta_identity_and_access_conditional_access_policy" "workload_filter" {
  display_name = %s
  state = %s
  conditions = {
    client_app_types = ["all"]
    service_principal_risk_levels = ["high", "medium"]
    sign_in_risk_levels = []
    users = {
      include_users = ["None"]
      exclude_users = []
      include_groups = []
      exclude_groups = []
      include_roles = []
      exclude_roles = []
    }
    applications = {
      include_applications = ["All"]
      exclude_applications = []
      include_user_actions = []
      include_authentication_context_class_references = []
    }
    client_applications = {
      include_service_principals = []
      exclude_service_principals = []
      %s
      service_principal_filter = {
        mode = "include"
        rule = %s
      }
    }
  }
  grant_controls = {
    operator = "OR"
    built_in_controls = ["block"]
    custom_authentication_factors = []
  }
}`, strconv.Quote(name), strconv.Quote(state), agentLists, strconv.Quote(rule))
	}
	address := resourceType + ".workload_filter"
	verify := func(state string) resource.TestCheckFunc {
		return resource.ComposeTestCheckFunc(
			func(_ *terraform.State) error {
				// Match the other Conditional Access acceptance tests: Graph can
				// return a transient 404 even after a successful create/read.
				testlog.WaitForConsistency("conditional access policy", 30*time.Second)
				time.Sleep(30 * time.Second)
				return nil
			},
			check.That(address).ExistsInGraph(testResource),
			check.That(address).Key("state").HasValue(state),
			check.That(address).Key("conditions.client_applications.service_principal_filter.rule").HasValue(rule),
			check.That(address).Key("conditions.client_applications.service_principal_filter.mode").HasValue("include"),
			check.That(address).Key("conditions.client_applications.include_agent_id_service_principals.#").HasValue("0"),
			check.That(address).Key("conditions.client_applications.exclude_agent_id_service_principals.#").HasValue("0"),
		)
	}
	reportOnly := config("enabledForReportingButNotEnforced", false)
	disabled := config("disabled", true)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { mocks.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             destroy.CheckDestroyedAllFunc(testResource, resourceType, 30*time.Second),
		Steps: []resource.TestStep{
			{Config: reportOnly, Check: verify("enabledForReportingButNotEnforced")},
			{Config: reportOnly, PlanOnly: true},
			{ResourceName: address, ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"timeouts"}},
			{Config: disabled, Check: verify("disabled")},
			{Config: disabled, PlanOnly: true},
		},
	})
}
