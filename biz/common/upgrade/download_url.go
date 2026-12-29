package upgrade

import (
	"fmt"
	"strings"
)

// 自有发布仓库：GitHub 为主，CNB 为国内兜底（GitHub 下载太慢时自动切换）。
const (
	githubReleaseRepo = "musicclub1563/frp-panel"
	cnbReleaseRepo    = "musicclub1563/frp-panel"
)

// buildDownloadURLs 返回按优先级排序的下载地址：
// 自定义 DownloadURL 时只返回它；否则 GitHub（可走代理）在前，CNB 在后。
// version 为空或 latest 时默认拉最新 Release，不固定版本。
func buildDownloadURLs(opt Options) ([]string, error) {
	if u := strings.TrimSpace(opt.DownloadURL); len(u) > 0 {
		return []string{u}, nil
	}
	version := strings.TrimSpace(opt.Version)
	if len(version) == 0 {
		version = "latest"
	}

	asset, err := detectAssetName()
	if err != nil {
		return nil, err
	}

	githubPath := fmt.Sprintf("releases/download/%s/%s", version, asset)
	if version == "latest" {
		githubPath = fmt.Sprintf("releases/latest/download/%s", asset)
	}
	githubURL := fmt.Sprintf("https://github.com/%s/%s", githubReleaseRepo, githubPath)
	if opt.UseGithubProxy && len(strings.TrimSpace(opt.GithubProxy)) > 0 {
		githubURL = fmt.Sprintf("%s/%s", strings.TrimRight(strings.TrimSpace(opt.GithubProxy), "/"), githubURL)
	}

	// CNB 无 latest/download 形式，约定每次发版同步维护 latest 标签的 Release。
	cnbURL := fmt.Sprintf("https://cnb.cool/%s/-/releases/download/%s/%s", cnbReleaseRepo, version, asset)

	return []string{githubURL, cnbURL}, nil
}

func buildDownloadURL(opt Options) (string, error) {
	urls, err := buildDownloadURLs(opt)
	if err != nil {
		return "", err
	}
	return urls[0], nil
}
