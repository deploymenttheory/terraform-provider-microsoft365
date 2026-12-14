package client

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
)

// NewTeamsClient configures the Microsoft Teams SDK with the credential from ObtainCredential.
func NewTeamsClient(ctx context.Context, data *ProviderData, credential azcore.TokenCredential) *msteams.Client {
	if data.Cloud != "public" || (data.AuthMethod != "client_secret" && data.AuthMethod != "client_certificate") {
		return nil
	}
	var options []msteams.ClientOption
	if settings := data.ClientOptions; settings != nil {
		if settings.TimeoutSeconds > 0 {
			options = append(options, msteams.WithHTTPTimeout(time.Duration(settings.TimeoutSeconds)*time.Second))
		}
		if settings.UseProxy && settings.ProxyURL != "" {
			proxy, err := url.Parse(settings.ProxyURL)
			if err != nil {
				tflog.Warn(ctx, "Invalid Teams HTTP proxy URL")
				return nil
			}
			if settings.ProxyUsername != "" && settings.ProxyPassword != "" {
				proxy.User = url.UserPassword(settings.ProxyUsername, settings.ProxyPassword)
			}
			options = append(options, msteams.WithProxy(proxy.String()))
		}
	}
	sdk, err := newTeamsSDKClient(data.TenantID, data.EntraIDOptions.ClientID, credential, options...)
	if err != nil {
		tflog.Warn(ctx, "Unable to configure the Teams SDK", map[string]any{"error": err.Error()})
		return nil
	}
	return sdk
}

func newTeamsSDKClient(tenantID, clientID string, credential azcore.TokenCredential, options ...msteams.ClientOption) (*msteams.Client, error) {
	binding := auth.Binding{TenantID: tenantID, Cloud: "public", IdentityID: clientID, Mode: auth.Application}
	tokenProvider, err := auth.NewAzureTokenProvider(binding, credential)
	if err != nil {
		return nil, fmt.Errorf("create Teams token provider: %w", err)
	}
	sdk, err := msteams.NewClient(nil, append(options, msteams.WithTokenProvider(binding, tokenProvider))...)
	if err != nil {
		return nil, fmt.Errorf("create Teams SDK client: %w", err)
	}
	return sdk, nil
}
