package teamsAdminAPIMicrosoftTeamsTeamsAppPermissionPolicy_test

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	sdkclient "github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccTeamsAppPermissionPolicyLifecycle(t *testing.T) {
	if os.Getenv("M365_TEAMS_APP_PERMISSION_POLICY_ACC") != "1" {
		t.Skip("Set M365_TEAMS_APP_PERMISSION_POLICY_ACC=1 in a public-cloud lab tenant where legacy app permission policies still apply.")
	}
	name := "terraform-sdk-pilot-" + uuid.NewString()
	clientData := &client.ProviderData{
		Cloud:      os.Getenv("M365_CLOUD"),
		TenantID:   os.Getenv("M365_TENANT_ID"),
		AuthMethod: os.Getenv("M365_AUTH_METHOD"),
		EntraIDOptions: &client.EntraIDOptions{
			ClientID:                  os.Getenv("M365_CLIENT_ID"),
			ClientSecret:              os.Getenv("M365_CLIENT_SECRET"),
			ClientCertificate:         os.Getenv("M365_CLIENT_CERTIFICATE_FILE_PATH"),
			ClientCertificateBase64:   os.Getenv("M365_CLIENT_CERTIFICATE"),
			ClientCertificatePassword: os.Getenv("M365_CLIENT_CERTIFICATE_PASSWORD"),
			SendCertificateChain:      os.Getenv("M365_SEND_CERTIFICATE_CHAIN") == "true",
		},
		ClientOptions: &client.ClientOptions{TimeoutSeconds: 30},
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			if clientData.Cloud != "public" || clientData.TenantID == "" || clientData.EntraIDOptions.ClientID == "" {
				t.Fatal("Set M365_CLOUD=public, M365_TENANT_ID, and M365_CLIENT_ID for the Teams lab tenant.")
			}
			switch clientData.AuthMethod {
			case "client_secret":
				if clientData.EntraIDOptions.ClientSecret == "" {
					t.Fatal("Set M365_CLIENT_SECRET for client_secret authentication.")
				}
			case "client_certificate":
				if clientData.EntraIDOptions.ClientCertificate == "" && clientData.EntraIDOptions.ClientCertificateBase64 == "" {
					t.Fatal("Set M365_CLIENT_CERTIFICATE_FILE_PATH or M365_CLIENT_CERTIFICATE for client_certificate authentication.")
				}
			default:
				t.Fatal("Set M365_AUTH_METHOD to client_secret or client_certificate.")
			}
		},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: func(_ *terraform.State) error {
			ctx := t.Context()
			var diagnostics diag.Diagnostics
			clients := client.NewGraphClients(ctx, clientData, &diagnostics)
			if diagnostics.HasError() {
				return fmt.Errorf("configure client for Teams destroy check: %s", diagnostics.Errors()[0].Summary())
			}
			teamsClient := clients.GetTeamsClient()
			if teamsClient == nil {
				return errors.New("Teams client unavailable for destroy check")
			}
			defer teamsClient.Close()
			return resource.RetryContext(ctx, time.Minute, func() *resource.RetryError {
				_, _, err := teamsClient.TeamsAdminAPI.TeamsAppPermissionPolicies.GetById(ctx, "Tag:"+name)
				var apiError *sdkclient.APIError
				switch {
				case errors.As(err, &apiError) && apiError.StatusCode == http.StatusNotFound:
					return nil
				case err != nil:
					return resource.NonRetryableError(err)
				default:
					return resource.RetryableError(errors.New("custom Teams policy is still present after destroy"))
				}
			})
		},
		Steps: []resource.TestStep{
			{
				Config: policyConfig(name, "Initial Terraform SDK pilot", "null"),
				Check:  resource.TestCheckResourceAttr(resourceAddress, "id", "Tag:"+name),
			},
			{
				Config: policyConfig(name, "Updated Terraform SDK pilot", "null"),
				Check:  resource.TestCheckResourceAttr(resourceAddress, "description", "Updated Terraform SDK pilot"),
			},
			{ResourceName: resourceAddress, ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"timeouts"}},
		},
	})
}
