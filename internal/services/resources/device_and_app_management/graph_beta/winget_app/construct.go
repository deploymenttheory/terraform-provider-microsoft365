package graphBetaWinGetApp

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	graphmodels "github.com/microsoftgraph/msgraph-beta-sdk-go/models"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/constructors"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
	utils "github.com/deploymenttheory/terraform-provider-microsoft365/internal/utilities/common"
)

var (
	errInvalidInstallAccount   = errors.New("invalid WinGet run_as_account")
	errIncompleteStoreMetadata = errors.New("incomplete Microsoft Store app metadata")
)

// constructResource uses a nil prior state to build a create request.
func constructResource(ctx context.Context, data, prior *WinGetAppResourceModel) (graphmodels.WinGetAppable, error) {
	creating := prior == nil
	requestBody := graphmodels.NewWinGetApp()
	if creating {
		prior = &WinGetAppResourceModel{}
		packageID := strings.ToUpper(data.PackageIdentifier.ValueString())
		requestBody.SetPackageIdentifier(&packageID)
		requestBody.SetAdditionalData(map[string]any{"repositoryType": "microsoftStore"})

		if data.AutomaticallyGenerateMetadata.ValueBool() {
			if err := applyStoreMetadata(ctx, data, requestBody); err != nil {
				return nil, err
			}
		}

		if data.InstallExperience != nil && !data.InstallExperience.RunAsAccount.IsNull() {
			var account graphmodels.RunAsAccountType
			switch data.InstallExperience.RunAsAccount.ValueString() {
			case "system":
				account = graphmodels.SYSTEM_RUNASACCOUNTTYPE
			case "user":
				account = graphmodels.USER_RUNASACCOUNTTYPE
			default:
				return nil, fmt.Errorf("%w: %q", errInvalidInstallAccount, data.InstallExperience.RunAsAccount.ValueString())
			}
			installExperience := graphmodels.NewWinGetAppInstallExperience()
			installExperience.SetRunAsAccount(&account)
			requestBody.SetInstallExperience(installExperience)
		}
	}

	for _, field := range []struct {
		planned   types.String
		previous  types.String
		set       func(*string)
		clearable bool
	}{
		{data.Description, prior.Description, requestBody.SetDescription, false},
		{data.Publisher, prior.Publisher, requestBody.SetPublisher, false},
		{data.DisplayName, prior.DisplayName, requestBody.SetDisplayName, false},
		{data.PrivacyInformationUrl, prior.PrivacyInformationUrl, requestBody.SetPrivacyInformationUrl, true},
		{data.InformationUrl, prior.InformationUrl, requestBody.SetInformationUrl, true},
		{data.Owner, prior.Owner, requestBody.SetOwner, true},
		{data.Developer, prior.Developer, requestBody.SetDeveloper, true},
		{data.Notes, prior.Notes, requestBody.SetNotes, true},
	} {
		if !creating && field.planned.Equal(field.previous) {
			continue
		}
		if !creating && field.clearable && field.planned.IsNull() {
			field.set(nil)
			continue
		}
		convert.FrameworkToGraphString(field.planned, field.set)
	}
	if creating || !data.LargeIcon.Equal(prior.LargeIcon) {
		if err := applyConfiguredIcon(data.LargeIcon, requestBody); err != nil {
			return nil, err
		}
	}

	convert.FrameworkToGraphBool(data.IsFeatured, requestBody.SetIsFeatured)
	convert.FrameworkToGraphString(data.ManifestHash, requestBody.SetManifestHash)
	if err := convert.FrameworkToGraphStringSet(ctx, data.RoleScopeTagIds, requestBody.SetRoleScopeTagIds); err != nil {
		return nil, fmt.Errorf("set WinGet app role scope tags: %w", err)
	}

	if err := constructors.DebugLogGraphObject(ctx, fmt.Sprintf("Final JSON to be sent to Graph API for resource %s", ResourceName), requestBody); err != nil {
		tflog.Error(ctx, "Failed to debug log object", map[string]any{"error": err.Error()})
	}
	return requestBody, nil
}

func applyStoreMetadata(ctx context.Context, data *WinGetAppResourceModel, app graphmodels.WinGetAppable) error {
	needsTitle := data.DisplayName.IsNull() || data.DisplayName.IsUnknown()
	needsDescription := data.Description.IsNull() || data.Description.IsUnknown()
	iconValue, _ := data.LargeIcon.Attributes()["value"].(types.String)
	needsIcon := iconValue.IsNull() || iconValue.IsUnknown()
	packageID := data.PackageIdentifier.ValueString()

	if needsTitle || needsDescription || needsIcon {
		details, err := fetchStoreAppDetails(ctx, packageID)
		if err != nil {
			if needsTitle || needsDescription {
				return fmt.Errorf("fetch Microsoft Store details for %q: %w", packageID, err)
			}
			tflog.Warn(ctx, "Could not look up the Microsoft Store app icon", map[string]any{"error": err.Error()})
		}
		if needsTitle {
			if details.title == "" {
				return fmt.Errorf("%w for %q: display_name", errIncompleteStoreMetadata, packageID)
			}
			app.SetDisplayName(&details.title)
		}
		if needsDescription {
			if details.description == "" {
				return fmt.Errorf("%w for %q: description", errIncompleteStoreMetadata, packageID)
			}
			app.SetDescription(&details.description)
		}
		if needsIcon && details.imageURL != "" {
			contents, err := utils.DownloadImage(details.imageURL)
			if err != nil {
				tflog.Warn(ctx, "Could not download the Microsoft Store app icon", map[string]any{"error": err.Error()})
			} else {
				setWinGetIcon(app, "image/png", contents)
			}
		}
	}

	if data.Publisher.IsNull() || data.Publisher.IsUnknown() {
		publisher, err := fetchStorePublisher(ctx, packageID)
		if err != nil {
			return err
		}
		app.SetPublisher(&publisher)
	}
	return nil
}

func applyConfiguredIcon(icon types.Object, app graphmodels.WinGetAppable) error {
	attributes := icon.Attributes()
	value, _ := attributes["value"].(types.String)
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	contents, err := base64.StdEncoding.DecodeString(value.ValueString())
	if err != nil {
		return fmt.Errorf("decode WinGet large_icon.value: %w", err)
	}
	mimeType, _ := attributes["type"].(types.String)
	kind := mimeType.ValueString()
	if kind == "" {
		kind = "image/png"
	}
	setWinGetIcon(app, kind, contents)
	return nil
}

func setWinGetIcon(app graphmodels.WinGetAppable, kind string, contents []byte) {
	icon := graphmodels.NewMimeContent()
	icon.SetTypeEscaped(&kind)
	icon.SetValue(contents)
	app.SetLargeIcon(icon)
}
