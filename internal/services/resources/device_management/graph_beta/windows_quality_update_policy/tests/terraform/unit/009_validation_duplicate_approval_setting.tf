resource "microsoft365_graph_beta_device_management_windows_quality_update_policy" "test_009" {
  display_name     = "unit-test-windows-quality-update-policy-009-validation"
  hotpatch_enabled = false

  approval_settings = [
    {
      windows_quality_update_cadence  = "monthly"
      windows_quality_update_category = "security"
      approval_method_type            = "automatic"
      deferred_deployment_in_day      = 1
    },
    {
      windows_quality_update_cadence  = "monthly"
      windows_quality_update_category = "security"
      approval_method_type            = "manual"
    }
  ]
}
