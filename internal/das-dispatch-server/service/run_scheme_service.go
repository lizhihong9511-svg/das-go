package service

import (
	"context"
	dasclient "git.utapp.cn/das-go/internal/pkg/httpclient/dasclient"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
)

// RunSchemeService 线路运行方案服务接口
type RunSchemeService interface {
	// GetRunScheme 获取线路运行方案
	// 通过调用外部接口获取方案信息
	GetRunScheme(ctx context.Context, token string, graphId string) (*api.RunSchemeDto, error)
}

// runSchemeService 实现类
type runSchemeService struct {
	// 这里可以注入外部服务客户端
	// yfkAdapter *adapter.YfkAdapter
}

// newRunSchemeService 创建线路运行方案服务
func newRunSchemeService() RunSchemeService {
	return &runSchemeService{}
}

// GetRunScheme 获取线路运行方案
func (s *runSchemeService) GetRunScheme(ctx context.Context, token string, graphId string) (*api.RunSchemeDto, error) {
	mode, err := dasclient.NewDasGraphHttpClient().TopoAnalysisService().GetRunMode(ctx, graphId)
	if err != nil {
		return nil, err
	}

	var topoDevices = make([]*api.RunSchemeDevice, 0)
	for _, device := range mode.Kgs {
		topoDevices = append(topoDevices, &api.RunSchemeDevice{
			DevID:   device.ID,
			DevName: device.Name,
			Status:  device.Status,
		})
	}
	var topoLines = make([]*api.RunSchemeLine, 0)
	for _, linePowerSupply := range mode.Xlgd {
		line := &api.RunSchemeLine{
			LineName:            linePowerSupply.Line,
			MainPowerSupplyName: linePowerSupply.Line,
			RunMode:             "AC_NETWORK",
			Invest:              "QUIT",
		}
		var tmpDevices []*api.RunSchemeDevice
		for idx, devsDTO := range mode.Kgs {
			tmpDev := &api.RunSchemeDevice{
				DevID:   devsDTO.ID,
				DevName: devsDTO.Name,
			}
			if idx < len(linePowerSupply.Status) {
				tmpDev.Status = linePowerSupply.Status[idx]
			} else {
				tmpDev.Status = 0 // 默认状态
			}
			tmpDevices = append(tmpDevices, tmpDev)
		}
		line.Devices = tmpDevices
		topoLines = append(topoLines, line)
	}
	// 处理独立运行线路
	dlyx := &api.RunSchemeLine{
		Invest:              "QUIT",
		RunMode:             "INDEPENDENT", // 假设这是枚举值对应的字符串
		LineName:            "独立运行",
		MainPowerSupplyName: "独立运行",
	}

	var dlyxDevices []*api.RunSchemeDevice
	for idx, devsDTO := range mode.Kgs {
		dlyxDev := &api.RunSchemeDevice{
			DevID:   devsDTO.ID,
			DevName: devsDTO.Name,
		}
		if idx < len(mode.Dlyx) {
			dlyxDev.Status = mode.Dlyx[idx]
		} else {
			dlyxDev.Status = 0 // 默认状态
		}
		dlyxDevices = append(dlyxDevices, dlyxDev)
	}
	dlyx.Devices = dlyxDevices
	topoLines = append(topoLines, dlyx)

	// 设置第一条线路为投入状态
	if len(topoLines) > 0 {
		topoLines[0].Invest = "INPUT"
	}
	// 模拟返回数据
	dto := &api.RunSchemeDto{
		TopoDevices: topoDevices,
		Lines:       topoLines,
	}

	return dto, nil
}
