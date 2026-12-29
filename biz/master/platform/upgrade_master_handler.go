package platform

import (
	"context"
	"strings"

	bizupgrade "github.com/VaalaCat/frp-panel/biz/common/upgrade"
	"github.com/VaalaCat/frp-panel/defs"
	"github.com/VaalaCat/frp-panel/pb"
	"github.com/VaalaCat/frp-panel/services/app"
	"github.com/VaalaCat/frp-panel/utils/logger"
)

// UpgradeMaster 在后台下载最新版本并替换 Master 二进制，随后由升级 worker 重启服务。
func UpgradeMaster(ctx *app.Context, req *pb.CommonRequest) (*pb.CommonResponse, error) {
	version := strings.TrimSpace(req.GetData())
	if version == "" {
		version = "latest"
	}
	cfg := ctx.GetApp().GetConfig()
	githubProxy := strings.TrimSpace(cfg.App.GithubProxyUrl)
	opts := bizupgrade.Options{
		Version:        version,
		DownloadSource: bizupgrade.DownloadSourceGitHub,
		GithubProxy:    githubProxy,
		UseGithubProxy: githubProxy != "",
		HTTPProxy:      strings.TrimSpace(cfg.HTTP_PROXY),
		Backup:         true,
		ServiceName:    defs.MasterServiceName,
		ServiceArgs:    []string{"master"},
		RestartService: true,
	}

	go func() {
		bg := context.Background()
		if _, err := bizupgrade.StartWithResult(bg, opts); err != nil {
			logger.Logger(bg).WithError(err).Error("upgrade master failed")
		}
	}()

	return &pb.CommonResponse{
		Status: &pb.Status{
			Code:    pb.RespCode_RESP_CODE_SUCCESS,
			Message: "accepted",
		},
	}, nil
}
