package graphBetaWinGetApp_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/destroy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/exists"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	msgraphbetasdk "github.com/microsoftgraph/msgraph-beta-sdk-go"
)

type winGetAppTestResource struct{}

func (winGetAppTestResource) Exists(ctx context.Context, _ any, state *terraform.InstanceState) (*bool, error) {
	//nolint:wrapcheck // The shared helper supplies contextual errors.
	return exists.CheckResourceExists(ctx, state, func(client *msgraphbetasdk.GraphServiceClient, ctx context.Context, state *terraform.InstanceState) error {
		_, err := client.DeviceAppManagement().MobileApps().ByMobileAppId(state.ID).Get(ctx, nil)
		return err
	})
}

func runWinGetAppAcceptance(t *testing.T, steps []resource.TestStep) {
	t.Helper()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { mocks.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             destroy.CheckDestroyedAllFunc(winGetAppTestResource{}, resourceType, 30*time.Second),
		ExternalProviders: map[string]resource.ExternalProvider{
			"random": {Source: "hashicorp/random", VersionConstraint: constants.ExternalProviderRandomVersion},
		},
		Steps: steps,
	})
}

func TestAccResourceWinGetApp_01_ManualLifecycle(t *testing.T) {
	runWinGetAppAcceptance(t, manualLifecycleSteps(t, "acceptance"))
}

func TestAccResourceWinGetApp_02_ExplicitIcon(t *testing.T) {
	runWinGetAppAcceptance(t, iconSteps(t, "acceptance"))
}

func TestAccResourceWinGetApp_03_Import(t *testing.T) {
	runWinGetAppAcceptance(t, importSteps(t, "acceptance", func(id string) {
		t.Cleanup(func() {
			// A failure while the app is detached can leave it outside Terraform state.
			client, err := acceptance.TestGraphClient()
			if err != nil {
				t.Errorf("get Graph client for WinGet fixture cleanup: %v", err)
				return
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			err = client.DeviceAppManagement().MobileApps().ByMobileAppId(id).Delete(ctx, nil)
			var responseError interface{ GetStatusCode() int }
			if err != nil && !(errors.As(err, &responseError) && responseError.GetStatusCode() == http.StatusNotFound) {
				t.Errorf("clean up WinGet fixture %s: %v", id, err)
			}
		})
	}))
}

func TestAccResourceWinGetApp_04_StoreMetadata(t *testing.T) {
	runWinGetAppAcceptance(t, storeMetadataSteps(t, "acceptance"))
}

func TestAccResourceWinGetApp_05_StoreMetadataWithDisplayName(t *testing.T) {
	runWinGetAppAcceptance(t, storeMetadataOverrideSteps(t, "acceptance"))
}
