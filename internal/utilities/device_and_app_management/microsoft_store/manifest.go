package microsoftstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

const ManifestAPI = "https://storeedgefd.dsx.mp.microsoft.com/v9.0"

var errManifestStatus = errors.New("unexpected status from the Microsoft Store package manifest API")

// GetPackageManifest decodes the Data envelope into the caller's manifest type.
func GetPackageManifest(ctx context.Context, packageID string, manifest any) error {
	endpoint := ManifestAPI + "/packageManifests/" + url.PathEscape(packageID)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("create Microsoft Store manifest request: %w", err)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("get Microsoft Store package manifest: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: %d", errManifestStatus, response.StatusCode)
	}

	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		return fmt.Errorf("decode Microsoft Store manifest response: %w", err)
	}
	if len(envelope.Data) == 0 {
		return nil
	}
	if err := json.Unmarshal(envelope.Data, manifest); err != nil {
		return fmt.Errorf("decode Microsoft Store manifest data: %w", err)
	}
	return nil
}
