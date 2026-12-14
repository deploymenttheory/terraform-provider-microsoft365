package resource

import (
	"context"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/validate/attribute"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type teamsAdminApiPolicyNameValidator struct{}

// TeamsAdminApiPolicyName validates the name of a Teams Admin policy.
func TeamsAdminApiPolicyName() resource.ConfigValidator {
	return teamsAdminApiPolicyNameValidator{}
}

func (v teamsAdminApiPolicyNameValidator) Description(_ context.Context) string {
	return "Use an unscoped Teams policy name without surrounding whitespace or URL delimiters. Global, . and .. are reserved."
}

func (v teamsAdminApiPolicyNameValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v teamsAdminApiPolicyNameValidator) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	if req.Config.Raw.IsNull() {
		return
	}

	namePath := path.Root("name")
	var name types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, namePath, &name)...)
	if resp.Diagnostics.HasError() || name.IsNull() || name.IsUnknown() {
		return
	}

	if !attribute.IsTeamsAdminApiPolicyName(name.ValueString()) {
		resp.Diagnostics.AddAttributeError(namePath, "Invalid Teams policy name", v.Description(ctx))
	}
}
