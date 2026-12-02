package teams_calling_policy

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/powershell"
	sharedmodels "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/shared_models/graph_beta"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Create handles the Create operation for Microsoft Teams calling policy resources.
//
// Operation: Creates a new Teams calling policy instance with the configured settings
// API Calls:
//   - `New-CsTeamsCallingPolicy -Identity <id>` (MicrosoftTeams PowerShell module, run via pwsh)
//
// Reference: https://learn.microsoft.com/en-us/powershell/module/microsoftteams/new-csteamscallingpolicy?view=teams-ps
func (r *TeamsCallingPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data TeamsCallingPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	cmd := []string{"New-CsTeamsCallingPolicy"}
	cmd = append(cmd, fmt.Sprintf("-Identity '%s'", data.ID.ValueString()))
	appendAllCallingPolicyFieldsToCmd(ctx, &data, &cmd)
	psCmd := strings.Join(cmd, " ")
	_, err := powershell.RunPowerShell(psCmd)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Teams Calling Policy", err.Error())
		return
	}
	resp.State.Set(ctx, &data)
}

// Read handles the Read operation for Microsoft Teams calling policy resources.
//
// Operation: Retrieves a Teams calling policy instance and maps it to state
// API Calls:
//   - `Get-CsTeamsCallingPolicy -Identity <id> | ConvertTo-Json` (MicrosoftTeams PowerShell module, run via pwsh)
//
// Reference: https://learn.microsoft.com/en-us/powershell/module/microsoftteams/get-csteamscallingpolicy?view=teams-ps
func (r *TeamsCallingPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data TeamsCallingPolicyResourceModel
	var identity sharedmodels.ResourceIdentity
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	identity.ID = data.ID.ValueString()

	if resp.Identity != nil {
		resp.Diagnostics.Append(resp.Identity.Set(ctx, identity)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	psCmd := fmt.Sprintf("Get-CsTeamsCallingPolicy -Identity '%s' | ConvertTo-Json", data.ID.ValueString())
	output, err := powershell.RunPowerShell(psCmd)
	if err != nil {
		resp.Diagnostics.AddError("Error reading Teams Calling Policy", err.Error())
		return
	}
	var p map[string]any
	err = json.Unmarshal([]byte(output), &p)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing Teams Calling Policy JSON", err.Error())
		return
	}
	mapAllCallingPolicyFieldsFromJson(ctx, p, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Update handles the Update operation for Microsoft Teams calling policy resources.
//
// Operation: Updates the settings of an existing Teams calling policy instance
// API Calls:
//   - `Set-CsTeamsCallingPolicy -Identity <id>` (MicrosoftTeams PowerShell module, run via pwsh)
//
// Reference: https://learn.microsoft.com/en-us/powershell/module/microsoftteams/set-csteamscallingpolicy?view=teams-ps
func (r *TeamsCallingPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data TeamsCallingPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	cmd := []string{"Set-CsTeamsCallingPolicy"}
	cmd = append(cmd, fmt.Sprintf("-Identity '%s'", data.ID.ValueString()))
	appendAllCallingPolicyFieldsToCmd(ctx, &data, &cmd)
	psCmd := strings.Join(cmd, " ")
	_, err := powershell.RunPowerShell(psCmd)
	if err != nil {
		resp.Diagnostics.AddError("Error updating Teams Calling Policy", err.Error())
		return
	}
	resp.State.Set(ctx, &data)
}

// Delete handles the Delete operation for Microsoft Teams calling policy resources.
//
// Operation: Removes a Teams calling policy instance
// API Calls:
//   - `Remove-CsTeamsCallingPolicy -Identity <id> -Confirm:$false` (MicrosoftTeams PowerShell module, run via pwsh)
//
// Reference: https://learn.microsoft.com/en-us/powershell/module/microsoftteams/remove-csteamscallingpolicy?view=teams-ps
// Note: Removing the Global instance resets it to its default values rather than deleting it.
func (r *TeamsCallingPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data TeamsCallingPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	psCmd := fmt.Sprintf("Remove-CsTeamsCallingPolicy -Identity '%s' -Confirm:$false", data.ID.ValueString())
	_, err := powershell.RunPowerShell(psCmd)
	if err != nil {
		resp.Diagnostics.AddError("Error deleting Teams Calling Policy", err.Error())
	}
}
