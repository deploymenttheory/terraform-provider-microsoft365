resource "random_id" "suffix" { byte_length = 4 }

resource "microsoft365_graph_beta_identity_and_access_network_mcp_policy" "test" {
  name = "tf-api-probe-policy-${random_id.suffix.hex}-updated"

  default_action = "block"
}

# Graph rejects removing the last condition of an enabled or report-only rule ("An enabled or report-only rule cannot
# lose its last implemented condition"), so the conditions are cleared while the rule stays disabled.
resource "microsoft365_graph_beta_identity_and_access_network_mcp_policy_rule" "test" {
  mcp_policy_id = microsoft365_graph_beta_identity_and_access_network_mcp_policy.test.id
  name          = "tf-api-probe-rule-${random_id.suffix.hex}-updated"

  action   = "block"
  priority = 65001
  enabled  = false
}
