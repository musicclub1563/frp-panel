package agent

import (
	"context"
	"fmt"
	"strings"
	"time"

	bizupgrade "github.com/VaalaCat/frp-panel/biz/common/upgrade"
	"github.com/VaalaCat/frp-panel/common"
	"github.com/VaalaCat/frp-panel/defs"
	"github.com/VaalaCat/frp-panel/pb"
	"github.com/VaalaCat/frp-panel/services/app"
	"github.com/VaalaCat/frp-panel/services/dao"
	"github.com/VaalaCat/frp-panel/services/rpc"
	"google.golang.org/protobuf/proto"
)

type agentUpgradeTarget struct {
	connector *defs.Connector
	remoteIP  string
}

// UpgradeAgent 先验证整批归属和在线连接，再向捕获的会话下发一次性升级命令。
func UpgradeAgent(ctx *app.Context, req *pb.UpgradeAgentRequest) (*pb.CommonResponse, error) {
	if len(req.GetAgentIds()) == 0 || len(req.GetAgentIds()) > 100 {
		return nil, fmt.Errorf("1 to 100 agent_ids required")
	}
	callCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	targets := make([]agentUpgradeTarget, 0, len(req.GetAgentIds()))
	seen := map[string]bool{}
	for _, id := range req.GetAgentIds() {
		if seen[id] {
			continue
		}
		seen[id] = true
		agentRecord, err := dao.NewQuery(ctx).GetAgent(common.GetUserInfo(ctx), id)
		if err != nil {
			return nil, err
		}
		connector, err := rpc.GetAgentConnector(ctx.GetApp(), id)
		if err != nil {
			return nil, err
		}
		targets = append(targets, agentUpgradeTarget{connector: connector, remoteIP: agentRecord.LastRemoteIP})
	}
	for _, target := range targets {
		command, err := buildAgentUpgradeCommand(callCtx, ctx, target, req)
		if err != nil {
			return nil, err
		}
		reply, err := rpc.CallAgentConnector(app.NewContext(callCtx, ctx.GetApp()), target.connector, pb.Event_EVENT_UPGRADE_FRPP, command)
		if err != nil {
			return nil, fmt.Errorf("upgrade agent %s: %w", target.connector.AgentID, err)
		}
		response := &pb.CommonResponse{}
		if err := proto.Unmarshal(reply.GetData(), response); err != nil {
			return nil, err
		}
		if response.GetStatus() == nil || response.GetStatus().GetCode() != pb.RespCode_RESP_CODE_SUCCESS {
			return nil, fmt.Errorf("agent %s rejected upgrade: %s", target.connector.AgentID, response.GetStatus().GetMessage())
		}
	}
	return &pb.CommonResponse{Status: &pb.Status{Code: pb.RespCode_RESP_CODE_SUCCESS, Message: "accepted"}}, nil
}

// buildAgentUpgradeCommand 为不同版本的 Agent 生成兼容的升级指令。
// 旧版 Agent 不识别 download_source，甚至仍硬编码上游仓库地址，因此主控需要为其解析出直接下载地址。
func buildAgentUpgradeCommand(
	callCtx context.Context,
	ctx *app.Context,
	target agentUpgradeTarget,
	req *pb.UpgradeAgentRequest,
) (*pb.UpgradeAgentRequest, error) {
	command := proto.Clone(req).(*pb.UpgradeAgentRequest)
	command.AgentIds = []string{target.connector.AgentID}
	if strings.TrimSpace(command.GetDownloadUrl()) != "" {
		return command, nil
	}
	if bizupgrade.AgentSupportsDownloadSource(target.connector.ProgramVersion) {
		return command, nil
	}

	source := strings.ToLower(strings.TrimSpace(command.GetDownloadSource()))
	if source == "" {
		source = bizupgrade.DownloadSourceGitHub
	}
	if bizupgrade.AgentSupportsDownloadFallback(target.connector.ProgramVersion) && source != bizupgrade.DownloadSourceCNB {
		return command, nil
	}

	gitVersion, platform, err := pingAgentVersion(callCtx, ctx, target.connector)
	if err != nil {
		return nil, fmt.Errorf("query agent %s version: %w", target.connector.AgentID, err)
	}
	if gitVersion == "" {
		gitVersion = target.connector.ProgramVersion
	}
	if bizupgrade.AgentSupportsDownloadSource(gitVersion) {
		return command, nil
	}

	if bizupgrade.AgentSupportsDownloadFallback(gitVersion) {
		// v1.0.1 支持 GitHub 失败后回退 CNB，但还不识别 download_source；选择 CNB 时直接给 CNB 地址。
		if source == bizupgrade.DownloadSourceCNB {
			downloadURL, err := bizupgrade.ReleaseURLForPlatform(command.GetVersion(), platform, bizupgrade.DownloadSourceCNB, command.GetGithubProxy(), command.GetUseGithubProxy())
			if err != nil {
				return nil, fmt.Errorf("agent %s: %w", target.connector.AgentID, err)
			}
			command.DownloadUrl = proto.String(downloadURL)
		}
		return command, nil
	}

	// v1.0.0 及更早/上游版本不识别 download_source，也没有 CNB 兜底；由主控直接给出对应平台的下载地址。
	if strings.TrimSpace(platform) == "" {
		return nil, fmt.Errorf("agent %s does not report platform", target.connector.AgentID)
	}
	if source == bizupgrade.DownloadSourceGitHub && isChinaAgent(ctx, target.remoteIP) {
		source = bizupgrade.DownloadSourceCNB
	}
	downloadURL, err := bizupgrade.ReleaseURLForPlatform(command.GetVersion(), platform, source, command.GetGithubProxy(), command.GetUseGithubProxy())
	if err != nil {
		return nil, fmt.Errorf("agent %s: %w", target.connector.AgentID, err)
	}
	command.DownloadUrl = proto.String(downloadURL)
	return command, nil
}

func pingAgentVersion(callCtx context.Context, ctx *app.Context, connector *defs.Connector) (string, string, error) {
	pingCtx, cancel := context.WithTimeout(callCtx, 5*time.Second)
	defer cancel()
	reply, err := rpc.CallAgentConnector(app.NewContext(pingCtx, ctx.GetApp()), connector, pb.Event_EVENT_PING, &pb.CommonRequest{})
	if err != nil {
		return "", "", err
	}
	version := &pb.AgentVersion{}
	if err := proto.Unmarshal(reply.GetData(), version); err != nil {
		return "", "", err
	}
	return version.GetGitVersion(), version.GetPlatform(), nil
}

func isChinaAgent(ctx *app.Context, remoteIP string) bool {
	resolver := ctx.GetApp().GetGeoIPResolver()
	if resolver == nil || strings.TrimSpace(remoteIP) == "" {
		return false
	}
	location := resolver.Lookup(remoteIP)
	return strings.EqualFold(location.GetCountry(), "CN")
}
