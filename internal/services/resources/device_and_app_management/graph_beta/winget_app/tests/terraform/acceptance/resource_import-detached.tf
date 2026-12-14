resource "random_string" "suffix" {
  length  = 8
  special = false
  upper   = false
}

removed {
  from = microsoft365_graph_beta_device_and_app_management_win_get_app.import_lifecycle

  lifecycle {
    destroy = false
  }
}
