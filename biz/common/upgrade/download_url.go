package upgrade

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// 自有发布仓库：GitHub 与 CNB 同名仓库同步发布 Release。
const (
	githubReleaseRepo = "musicclub1563/frp-panel"
	cnbReleaseRepo    = "musicclub1563/frp-panel"
)

// 下载源：默认 GitHub，GitHub 慢或失败时自动切 CNB；也可以显式指定 CNB。
const (
	DownloadSourceGitHub = "github"
	DownloadSourceCNB    = "cnb"
)

func normalizeDownloadSource(source string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(source)) {
	case "", DownloadSourceGitHub:
		return DownloadSourceGitHub, nil
	case DownloadSourceCNB:
		return DownloadSourceCNB, nil
	default:
		return "", fmt.Errorf("unsupported download source: %q", source)
	}
}

func normalizeReleaseVersion(version string) string {
	version = strings.TrimSpace(version)
	if version == "" {
		return "latest"
	}
	return version
}

func githubReleaseURL(version, asset, githubProxy string, useGithubProxy bool) string {
	version = normalizeReleaseVersion(version)
	escapedAsset := url.PathEscape(asset)
	var downloadURL string
	if version == "latest" {
		downloadURL = fmt.Sprintf("https://github.com/%s/releases/latest/download/%s", githubReleaseRepo, escapedAsset)
	} else {
		downloadURL = fmt.Sprintf("https://github.com/%s/releases/download/%s/%s", githubReleaseRepo, url.PathEscape(version), escapedAsset)
	}
	if useGithubProxy && len(strings.TrimSpace(githubProxy)) > 0 {
		downloadURL = fmt.Sprintf("%s/%s", strings.TrimRight(strings.TrimSpace(githubProxy), "/"), downloadURL)
	}
	return downloadURL
}

func cnbReleaseURL(version, asset string) string {
	version = normalizeReleaseVersion(version)
	return fmt.Sprintf("https://cnb.cool/%s/-/releases/download/%s/%s", cnbReleaseRepo, url.PathEscape(version), url.PathEscape(asset))
}

// releaseDownloadURLs 返回按优先级排序的下载地址。
//   - source=cnb：只走 CNB；
//   - source=github（默认）：GitHub 在前，CNB 作为慢速/失败时的自动兜底；
//   - version 为空或 latest 时拉取最新 Release，不固定版本。
func releaseDownloadURLs(version, asset, source, githubProxy string, useGithubProxy bool) ([]string, error) {
	source, err := normalizeDownloadSource(source)
	if err != nil {
		return nil, err
	}
	version = normalizeReleaseVersion(version)
	if source == DownloadSourceCNB {
		return []string{cnbReleaseURL(version, asset)}, nil
	}
	return []string{
		githubReleaseURL(version, asset, githubProxy, useGithubProxy),
		cnbReleaseURL(version, asset),
	}, nil
}

// buildDownloadURLs 返回按优先级排序的下载地址：
// 自定义 DownloadURL 时只返回它；否则按下载源生成 GitHub / CNB 地址。
func buildDownloadURLs(opt Options) ([]string, error) {
	if u := strings.TrimSpace(opt.DownloadURL); len(u) > 0 {
		return []string{u}, nil
	}
	asset, err := detectAssetName()
	if err != nil {
		return nil, err
	}
	return releaseDownloadURLs(opt.Version, asset, opt.DownloadSource, opt.GithubProxy, opt.UseGithubProxy)
}

func buildDownloadURL(opt Options) (string, error) {
	urls, err := buildDownloadURLs(opt)
	if err != nil {
		return "", err
	}
	return urls[0], nil
}

// AssetNameForPlatform 把 Agent 上报的 GOOS/GOARCH 平台（如 linux/arm64）映射为发布资产名。
func AssetNameForPlatform(platform string) (string, error) {
	parts := strings.Split(strings.TrimSpace(platform), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", fmt.Errorf("unsupported agent platform: %q", platform)
	}
	osName, arch := strings.ToLower(parts[0]), strings.ToLower(parts[1])
	ext := ""
	switch osName {
	case "linux":
		switch arch {
		case "amd64", "arm64", "armv7l", "armv6l", "riscv64":
		case "arm":
			arch = "armv7l"
		default:
			return "", fmt.Errorf("unsupported agent platform: %q", platform)
		}
	case "darwin":
		if arch != "amd64" && arch != "arm64" {
			return "", fmt.Errorf("unsupported agent platform: %q", platform)
		}
	case "windows":
		if arch != "amd64" && arch != "arm64" {
			return "", fmt.Errorf("unsupported agent platform: %q", platform)
		}
		ext = ".exe"
	default:
		return "", fmt.Errorf("unsupported agent platform: %q", platform)
	}
	return fmt.Sprintf("frp-panel-%s-%s%s", osName, arch, ext), nil
}

// ReleaseURLForPlatform 为指定平台和下载源生成单个直接下载地址（用于不支持 download_source 的旧节点）。
func ReleaseURLForPlatform(version, platform, source, githubProxy string, useGithubProxy bool) (string, error) {
	source, err := normalizeDownloadSource(source)
	if err != nil {
		return "", err
	}
	asset, err := AssetNameForPlatform(platform)
	if err != nil {
		return "", err
	}
	version = normalizeReleaseVersion(version)
	if source == DownloadSourceCNB {
		return cnbReleaseURL(version, asset), nil
	}
	return githubReleaseURL(version, asset, githubProxy, useGithubProxy), nil
}

// agentVersionAtLeast 判断 v1.x.y 格式的 Agent 版本是否不低于指定版本。
func agentVersionAtLeast(version string, wantMinor, wantPatch int) bool {
	v := strings.TrimSpace(version)
	if !strings.HasPrefix(v, "v1.") {
		return false
	}
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(parts) < 3 {
		return false
	}
	minor, errMinor := strconv.Atoi(parts[1])
	patch, errPatch := strconv.Atoi(parts[2])
	if errMinor != nil || errPatch != nil {
		return false
	}
	if minor != 0 {
		return minor > 0
	}
	return patch >= wantPatch
}

// AgentSupportsDownloadSource 判断 Agent 是否支持 download_source 字段（v1.0.2+）。
func AgentSupportsDownloadSource(version string) bool {
	return agentVersionAtLeast(version, 0, 2)
}

// AgentSupportsDownloadFallback 判断 Agent 是否支持 GitHub 失败后自动回退 CNB（v1.0.1+）。
func AgentSupportsDownloadFallback(version string) bool {
	return agentVersionAtLeast(version, 0, 1)
}
