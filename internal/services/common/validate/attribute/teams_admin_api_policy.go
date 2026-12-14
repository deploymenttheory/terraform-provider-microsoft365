package attribute

import (
	"regexp"
	"strings"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
)

var teamsAdminApiPolicyNameRegex = regexp.MustCompile(constants.TeamsAdminApiPolicyNameRegex)

// TeamsAdminApiPolicyNameFromIdentity returns the name of a Teams Admin policy that Terraform can import.
func TeamsAdminApiPolicyNameFromIdentity(identity string) (string, bool) {
	name, tagged := strings.CutPrefix(identity, "Tag:")
	return name, tagged && IsTeamsAdminApiPolicyName(name)
}

// IsTeamsAdminApiPolicyName reports whether name can identify a named tenant policy.
func IsTeamsAdminApiPolicyName(name string) bool {
	return teamsAdminApiPolicyNameRegex.MatchString(name) &&
		!strings.EqualFold(name, "Global") && name != "." && name != ".."
}
