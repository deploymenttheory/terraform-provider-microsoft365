package teamsMeetingPolicy

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/powershell"
	sharedmodels "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/shared_models/graph_beta"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Create handles the Create operation for Microsoft Teams meeting policy resources.
//
// Operation: Applies the configured settings to a Teams meeting policy instance
// API Calls:
//   - `Set-CsTeamsMeetingPolicy -Identity <id>` (MicrosoftTeams PowerShell module, run via pwsh)
//
// Reference: https://learn.microsoft.com/en-us/powershell/module/microsoftteams/set-csteamsmeetingpolicy?view=teams-ps
// Note: Create runs Set-CsTeamsMeetingPolicy, not New-CsTeamsMeetingPolicy, so the policy instance must already exist (for example Global).
func (r *TeamsMeetingPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data TeamsMeetingPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	cmd := []string{"Set-CsTeamsMeetingPolicy"}
	cmd = append(cmd, fmt.Sprintf("-Identity '%s'", data.XdsIdentity.ValueString()))
	appendAllPolicyFieldsToCmd(ctx, &data, &cmd)
	psCmd := strings.Join(cmd, " ")
	_, err := powershell.RunPowerShell(psCmd)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Teams Meeting Policy", err.Error())
		return
	}
	resp.State.Set(ctx, &data)
}

// Read handles the Read operation for Microsoft Teams meeting policy resources.
//
// Operation: Retrieves a Teams meeting policy instance and maps it to state
// API Calls:
//   - `Get-CsTeamsMeetingPolicy -Identity <id> | ConvertTo-Json` (MicrosoftTeams PowerShell module, run via pwsh)
//
// Reference: https://learn.microsoft.com/en-us/powershell/module/microsoftteams/get-csteamsmeetingpolicy?view=teams-ps
func (r *TeamsMeetingPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data TeamsMeetingPolicyResourceModel
	var identity sharedmodels.ResourceIdentity
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	identity.ID = data.XdsIdentity.ValueString()

	if resp.Identity != nil {
		resp.Diagnostics.Append(resp.Identity.Set(ctx, identity)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	psCmd := fmt.Sprintf("Get-CsTeamsMeetingPolicy -Identity '%s' | ConvertTo-Json", data.XdsIdentity.ValueString())
	output, err := powershell.RunPowerShell(psCmd)
	if err != nil {
		resp.Diagnostics.AddError("Error reading Teams Meeting Policy", err.Error())
		return
	}
	var p map[string]any
	err = json.Unmarshal([]byte(output), &p)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing Teams Meeting Policy JSON", err.Error())
		return
	}
	mapAllPolicyFieldsFromJson(ctx, p, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Update handles the Update operation for Microsoft Teams meeting policy resources.
//
// Operation: Updates the settings of an existing Teams meeting policy instance
// API Calls:
//   - `Set-CsTeamsMeetingPolicy -Identity <id>` (MicrosoftTeams PowerShell module, run via pwsh)
//
// Reference: https://learn.microsoft.com/en-us/powershell/module/microsoftteams/set-csteamsmeetingpolicy?view=teams-ps
func (r *TeamsMeetingPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data TeamsMeetingPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	cmd := []string{"Set-CsTeamsMeetingPolicy"}
	cmd = append(cmd, fmt.Sprintf("-Identity '%s'", data.XdsIdentity.ValueString()))
	appendAllPolicyFieldsToCmd(ctx, &data, &cmd)
	psCmd := strings.Join(cmd, " ")
	_, err := powershell.RunPowerShell(psCmd)
	if err != nil {
		resp.Diagnostics.AddError("Error updating Teams Meeting Policy", err.Error())
		return
	}
	resp.State.Set(ctx, &data)
}

// Delete handles the Delete operation for Microsoft Teams meeting policy resources.
//
// Operation: Removes a Teams meeting policy instance
// API Calls:
//   - `Remove-CsTeamsMeetingPolicy -Identity <id> -Confirm:$false` (MicrosoftTeams PowerShell module, run via pwsh)
//
// Reference: https://learn.microsoft.com/en-us/powershell/module/microsoftteams/remove-csteamsmeetingpolicy?view=teams-ps
// Note: The Global policy cannot be removed; removing it resets its properties to their default values.
func (r *TeamsMeetingPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data TeamsMeetingPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	psCmd := fmt.Sprintf("Remove-CsTeamsMeetingPolicy -Identity '%s' -Confirm:$false", data.XdsIdentity.ValueString())
	_, err := powershell.RunPowerShell(psCmd)
	if err != nil {
		resp.Diagnostics.AddError("Error deleting Teams Meeting Policy", err.Error())
	}
}
