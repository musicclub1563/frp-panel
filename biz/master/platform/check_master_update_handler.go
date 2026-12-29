package platform

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/VaalaCat/frp-panel/common"
	"github.com/VaalaCat/frp-panel/conf"
	"github.com/VaalaCat/frp-panel/pb"
	"github.com/VaalaCat/frp-panel/services/app"
	"github.com/gin-gonic/gin"
	"google.golang.org/protobuf/proto"
)

const (
	githubLatestReleaseAPI = "https://api.github.com/repos/musicclub1563/frp-panel/releases/latest"
	cnbReleasesPageURL     = "https://cnb.cool/musicclub1563/frp-panel/-/releases"
	updateCheckTimeout     = 5 * time.Second
)

var cnbReleaseTagPattern = regexp.MustCompile(`"tag_ref":"refs/tags/(v[0-9]+\.[0-9]+\.[0-9]+)"`)

type masterUpdateInfo struct {
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	HasUpdate      bool   `json:"hasUpdate"`
	Source         string `json:"source"`
	ReleaseURL     string `json:"releaseUrl,omitempty"`
	PublishedAt    string `json:"publishedAt,omitempty"`
}

type githubLatestRelease struct {
	TagName     string `json:"tag_name"`
	HTMLURL     string `json:"html_url"`
	PublishedAt string `json:"published_at"`
}

// CheckMasterUpdate 检查 Master 当前版本是否低于最新 Release。
func CheckMasterUpdate(instance app.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		info, err := checkMasterUpdate()
		if err != nil {
			common.ErrResp(c, &pb.CommonResponse{
				Status: &pb.Status{Code: pb.RespCode_RESP_CODE_INVALID, Message: err.Error()},
			}, err.Error())
			return
		}
		payload, err := json.Marshal(info)
		if err != nil {
			common.ErrResp(c, &pb.CommonResponse{
				Status: &pb.Status{Code: pb.RespCode_RESP_CODE_INVALID, Message: err.Error()},
			}, err.Error())
			return
		}
		common.OKResp(c, &pb.CommonResponse{
			Status: &pb.Status{Code: pb.RespCode_RESP_CODE_SUCCESS, Message: "ok"},
			Data:   proto.String(string(payload)),
		})
	}
}

func checkMasterUpdate() (masterUpdateInfo, error) {
	current := strings.TrimSpace(conf.GetVersion().GitVersion)
	latest, source, releaseURL, publishedAt, err := fetchLatestMasterRelease()
	if err != nil {
		return masterUpdateInfo{}, err
	}
	hasUpdate := true
	if cmp, ok := compareVersions(latest, current); ok {
		hasUpdate = cmp > 0
	}
	return masterUpdateInfo{
		CurrentVersion: current,
		LatestVersion:  latest,
		HasUpdate:      hasUpdate,
		Source:         source,
		ReleaseURL:     releaseURL,
		PublishedAt:    publishedAt,
	}, nil
}

// fetchLatestMasterRelease 先查 GitHub API，失败或超时后回退 CNB Release 页面。
func fetchLatestMasterRelease() (version, source, releaseURL, publishedAt string, err error) {
	version, releaseURL, publishedAt, err = fetchLatestFromGitHub()
	if err == nil && version != "" {
		return version, "github", releaseURL, publishedAt, nil
	}
	githubErr := err
	version, err = fetchLatestFromCNB()
	if err != nil {
		if githubErr != nil {
			return "", "", "", "", fmt.Errorf("查询最新版本失败: github: %v; cnb: %v", githubErr, err)
		}
		return "", "", "", "", fmt.Errorf("查询最新版本失败: %w", err)
	}
	return version, "cnb", "https://cnb.cool/musicclub1563/frp-panel/-/releases/tag/" + version, "", nil
}

func fetchLatestFromGitHub() (version, releaseURL, publishedAt string, err error) {
	client := &http.Client{Timeout: updateCheckTimeout}
	req, err := http.NewRequest(http.MethodGet, githubLatestReleaseAPI, nil)
	if err != nil {
		return "", "", "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "frp-panel-update-check")
	resp, err := client.Do(req)
	if err != nil {
		return "", "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", "", "", err
	}
	var release githubLatestRelease
	if err := json.Unmarshal(body, &release); err != nil {
		return "", "", "", err
	}
	version = strings.TrimSpace(release.TagName)
	if version == "" {
		return "", "", "", fmt.Errorf("empty latest tag")
	}
	return version, release.HTMLURL, release.PublishedAt, nil
}

func fetchLatestFromCNB() (string, error) {
	client := &http.Client{Timeout: updateCheckTimeout}
	req, err := http.NewRequest(http.MethodGet, cnbReleasesPageURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "frp-panel-update-check")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", err
	}
	return latestVersionFromCNBPage(string(body))
}

func latestVersionFromCNBPage(body string) (string, error) {
	matches := cnbReleaseTagPattern.FindAllStringSubmatch(body, -1)
	best := ""
	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		candidate := match[1]
		if best == "" {
			best = candidate
			continue
		}
		if cmp, ok := compareVersions(candidate, best); ok && cmp > 0 {
			best = candidate
		}
	}
	if best == "" {
		return "", fmt.Errorf("未在 CNB Release 页面找到版本标签")
	}
	return best, nil
}

// compareVersions 比较两个 vX.Y.Z 版本，返回 -1/0/1；无法解析时返回 ok=false。
func compareVersions(a, b string) (int, bool) {
	av, ok := parseSemver(a)
	if !ok {
		return 0, false
	}
	bv, ok := parseSemver(b)
	if !ok {
		return 0, false
	}
	for i := 0; i < 3; i++ {
		if av[i] < bv[i] {
			return -1, true
		}
		if av[i] > bv[i] {
			return 1, true
		}
	}
	return 0, true
}

func parseSemver(version string) ([3]int, bool) {
	var result [3]int
	v := strings.TrimSpace(version)
	v = strings.TrimPrefix(v, "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return result, false
	}
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return result, false
		}
		result[i] = n
	}
	return result, true
}
