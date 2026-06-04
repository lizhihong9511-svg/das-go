package yfkclient

import (
	"bytes"
	"encoding/json"
	"net/http"

	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/api"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
)

type equipment struct {
	*baseClient
	addr string
}

func newEquipment(c *baseClient) httpclient.EquipmentService {
	return &equipment{
		baseClient: c,
		addr:       c.addr + "/config/base/equipment",
	}
}

func (c *equipment) QueryRadioAreaPTFList(ids []string) ([]*api.PowerTransformerDTO, error) {
	// 序列化为 JSON
	jsonData, err := json.Marshal(ids)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// 创建 HTTP 请求
	req, err := http.NewRequest("POST", c.addr+"/queryRadioAreaPTFList", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")

	// 发送请求并解析响应
	data, err := executeHttpRequest[[]*api.SpecificPowerTransformer](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// 转换为 PowerTransformerDTO
	var powerTransformerDTOS []*api.PowerTransformerDTO
	for _, item := range data {
		powerTransformerDTO := &api.PowerTransformerDTO{
			PowerTransformerId:   item.PowerTransformerId,
			PowerTransformerName: item.PowerTransformerName,
			RadioAreaMrid:        item.RadioAreaMrid,
		}
		powerTransformerDTOS = append(powerTransformerDTOS, powerTransformerDTO)
	}

	return powerTransformerDTOS, nil
}

func (c *equipment) ImportEquipment(data *api.ImportEquipmentDto) error {
	// 序列化为 JSON
	jsonData, err := json.Marshal(data)
	if err != nil {
		return errors.WithStack(err)
	}

	// 创建 HTTP 请求
	req, err := http.NewRequest("POST", c.addr+"/importEquipment", bytes.NewBuffer(jsonData))
	if err != nil {
		return errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")

	// 发送请求并解析响应
	ok, err := executeHttpRequest[bool](c.httpClient, req)
	if err != nil {
		return errors.WithStack(err)
	}
	if !ok {
		return errors.New("生成模型台账、点表失败")
	}
	return nil
}

func (c *equipment) ListLedgerCaseByEquipmentMrid(equipmentMrid string, psrType *string) (*api.BaseEquipmentSmalltypeDto, error) {
	// TODO: 调用 yfk-config-server 的 HTTP 接口
	// 对应 Java: EquipmentDubbo.listLedgerCaseByEquipmentMrid(equipmentMrid, psrType)
	return nil, errors.New("TODO: ListLedgerCaseByEquipmentMrid 需要实现对应的 HTTP 调用")
}

func (c *equipment) ListVo(mrid string) (*api.EquipmentPageVO, error) {
	// TODO: 调用 yfk-config-server 的 HTTP 接口
	// 对应 Java: EquipmentDubbo.listVo(mrid)
	return nil, errors.New("TODO: ListVo 需要实现对应的 HTTP 调用")
}
