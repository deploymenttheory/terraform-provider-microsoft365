package graphBetaWinGetApp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func withStoreManifestServer(t *testing.T, status int, body string) *string {
	t.Helper()
	var requestedPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedPath = r.URL.Path
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	original := storeManifestBaseURL
	storeManifestBaseURL = server.URL + "/packageManifests"
	t.Cleanup(func() { storeManifestBaseURL = original })
	return &requestedPath
}

func TestUnitWinGetAppFetchStorePublisherReadsManifest(t *testing.T) {
	path := withStoreManifestServer(t, http.StatusOK,
		`{"Data":{"PackageIdentifier":"9NZVDKPMR9RD","Versions":[{"DefaultLocale":{"PackageName":"Mozilla Firefox","Publisher":"Mozilla"}}]}}`)

	publisher, err := fetchStorePublisher(context.Background(), "9nzvdkpmr9rd")
	require.NoError(t, err)
	require.Equal(t, "Mozilla", publisher)
	require.Equal(t, "/packageManifests/9NZVDKPMR9RD", *path)
}

func TestUnitWinGetAppFetchStorePublisherErrors(t *testing.T) {
	tests := map[string]struct {
		status int
		body   string
	}{
		"not found":       {http.StatusNotFound, `{}`},
		"empty publisher": {http.StatusOK, `{"Data":{"Versions":[{"DefaultLocale":{"Publisher":" "}}]}}`},
		"no versions":     {http.StatusOK, `{"Data":{"Versions":[]}}`},
		"invalid json":    {http.StatusOK, `not json`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			withStoreManifestServer(t, tc.status, tc.body)
			_, err := fetchStorePublisher(context.Background(), "9NZVDKPMR9RD")
			require.Error(t, err)
		})
	}
}

func TestUnitWinGetAppFetchStorePublisherUnreachable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	server.Close()

	original := storeManifestBaseURL
	storeManifestBaseURL = server.URL + "/packageManifests"
	t.Cleanup(func() { storeManifestBaseURL = original })

	_, err := fetchStorePublisher(context.Background(), "9NZVDKPMR9RD")
	require.ErrorIs(t, err, errStoreManifestRequest)
}
