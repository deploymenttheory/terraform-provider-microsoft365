# Acceptance Test 01: Look up device enrollment by Entra device ID
# This test registers a device and then looks it up by its Entra device ID

# ==============================================================================
# Random Suffix for Unique Resource Names
# ==============================================================================

resource "random_string" "test" {
  length  = 8
  special = false
  upper   = false
}

# ==============================================================================
# Get Test Devices
# ==============================================================================

# Windows Updates enrollment uses Entra deviceId values and does not require Intune enrollment.
data "microsoft365_graph_beta_identity_and_access_device" "test_devices" {
  odata_query = "operatingSystem eq 'Windows' and accountEnabled eq true"
}

# ==============================================================================
# Register Device for Windows Updates
# ==============================================================================

resource "microsoft365_graph_beta_windows_updates_autopatch_device_registration" "test" {
  update_category = "quality"
  entra_device_object_ids = [
    data.microsoft365_graph_beta_identity_and_access_device.test_devices.items[0].device_id
  ]

  lifecycle {
    precondition {
      condition     = length(data.microsoft365_graph_beta_identity_and_access_device.test_devices.items) > 0
      error_message = "This acceptance test requires at least one enabled Windows Entra device. Intune enrollment is not required."
    }
  }
}

# ==============================================================================
# Wait for Device Registration
# ==============================================================================

resource "time_sleep" "wait_for_registration" {
  depends_on      = [microsoft365_graph_beta_windows_updates_autopatch_device_registration.test]
  create_duration = "10s"
}

# ==============================================================================
# Data Source - Lookup by Entra Device ID
# ==============================================================================

data "microsoft365_graph_beta_windows_updates_device_enrollment" "test" {
  entra_device_id = data.microsoft365_graph_beta_identity_and_access_device.test_devices.items[0].device_id

  depends_on = [time_sleep.wait_for_registration]
}

# ==============================================================================
# Outputs
# ==============================================================================

output "device_id" {
  value = data.microsoft365_graph_beta_windows_updates_device_enrollment.test.devices[0].id
}

output "enrollments" {
  value = data.microsoft365_graph_beta_windows_updates_device_enrollment.test.devices[0].enrollments
}
