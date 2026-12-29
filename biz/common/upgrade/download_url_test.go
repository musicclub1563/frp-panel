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

func TestAssetNameForPlatform(t *testing.T) {
	cases := map[string]string{
		"linux/amd64":   "frp-panel-linux-amd64",
		"linux/arm64":   "frp-panel-linux-arm64",
		"linux/arm":     "frp-panel-linux-armv7l",
		"darwin/arm64":  "frp-panel-darwin-arm64",
		"windows/amd64": "frp-panel-windows-amd64.exe",
	}
	for platform, want := range cases {
		got, err := AssetNameForPlatform(platform)
		require.NoError(t, err, platform)
		require.Equal(t, want, got, platform)
	}
	for _, invalid := range []string{"", "linux", "linux/386", "freebsd/amd64"} {
		_, err := AssetNameForPlatform(invalid)
		require.Error(t, err, invalid)
	}
}

func TestAgentVersionCapabilities(t *testing.T) {
	require.False(t, AgentSupportsDownloadSource(""))
	require.False(t, AgentSupportsDownloadSource("dev-build"))
	require.False(t, AgentSupportsDownloadSource("v1.0.0"))
	require.False(t, AgentSupportsDownloadSource("v1.0.1"))
	require.True(t, AgentSupportsDownloadSource("v1.0.2"))
	require.True(t, AgentSupportsDownloadSource("v1.1.0"))

	require.False(t, AgentSupportsDownloadFallback("v1.0.0"))
	require.True(t, AgentSupportsDownloadFallback("v1.0.1"))
	require.True(t, AgentSupportsDownloadFallback("v1.0.2"))
}

func TestReleaseURLForPlatform(t *testing.T) {
	got, err := ReleaseURLForPlatform("latest", "linux/arm64", DownloadSourceCNB, "", false)
	require.NoError(t, err)
	require.Equal(t, "https://cnb.cool/musicclub1563/frp-panel/-/releases/download/latest/frp-panel-linux-arm64", got)

	got, err = ReleaseURLForPlatform("v1.0.2", "windows/amd64", DownloadSourceGitHub, "", false)
	require.NoError(t, err)
	require.Equal(t, "https://github.com/musicclub1563/frp-panel/releases/download/v1.0.2/frp-panel-windows-amd64.exe", got)
}
