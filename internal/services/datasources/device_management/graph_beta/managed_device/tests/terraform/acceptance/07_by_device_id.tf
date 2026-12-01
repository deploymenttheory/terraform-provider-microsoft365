# The device ID is resolved by the test from the tenant's managed devices at run time.
variable "device_id" {
  type = string
}

data "microsoft365_graph_beta_device_management_managed_device" "test" {
  device_id = var.device_id
}
