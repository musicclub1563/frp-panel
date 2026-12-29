package upgrade

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReleaseDownloadURLs(t *testing.T) {
	asset := "frp-panel-linux-amd64"

	t.Run("default github latest with cnb fallback", func(t *testing.T) {
		urls, err := releaseDownloadURLs("", asset, "", "", false)
		require.NoError(t, err)
		require.Equal(t, []string{
			"https://github.com/musicclub1563/frp-panel/releases/latest/download/" + asset,
			"https://cnb.cool/musicclub1563/frp-panel/-/releases/download/latest/" + asset,
		}, urls)
	})

	t.Run("explicit cnb only", func(t *testing.T) {
		urls, err := releaseDownloadURLs("v1.0.2", asset, DownloadSourceCNB, "", false)
		require.NoError(t, err)
		require.Equal(t, []string{
			"https://cnb.cool/musicclub1563/frp-panel/-/releases/download/v1.0.2/" + asset,
		}, urls)
	})

	t.Run("github proxy only affects github url", func(t *testing.T) {
		urls, err := releaseDownloadURLs("v1.0.2", asset, DownloadSourceGitHub, "https://mirror.example.com/", true)
		require.NoError(t, err)
		require.Equal(t, []string{
			"https://mirror.example.com/https://github.com/musicclub1563/frp-panel/releases/download/v1.0.2/" + asset,
			"https://cnb.cool/musicclub1563/frp-panel/-/releases/download/v1.0.2/" + asset,
		}, urls)
	})

	t.Run("invalid source rejected", func(t *testing.T) {
		_, err := releaseDownloadURLs("latest", asset, "mirror", "", false)
		require.Error(t, err)
	})
}

func TestBuildDownloadURLsCustomURLWins(t *testing.T) {
	urls, err := buildDownloadURLs(Options{
		Version:        "latest",
		DownloadSource: DownloadSourceCNB,
		DownloadURL:    "https://example.com/custom",
	})
	require.NoError(t, err)
	require.Equal(t, []string{"https://example.com/custom"}, urls)
}
