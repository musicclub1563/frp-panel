package upgrade

import (
	"fmt"
	"net/url"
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
