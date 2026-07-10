package httpclient

import "git.utapp.cn/das-go/internal/pkg/httpclient/api"

type YuntuHttpClient interface {
	RebindAnalogsToUsf(data *api.RebindAnalogsDTO) (*api.RebindAnalogsVO, error)
	DrawLowVoltageAreas(data []*api.DrawLowVoltageAreas) ([]*api.DrawLowVoltageAreasVO, error)
	GenerateCim(reqBody *api.UsfConvertRequest) (*api.UsfConvertData, error)
	DrawBatch(args []*api.DrawBatchReq) ([]*api.DrawBatchResp, error)
	AutoDrawForActiveBalance(args *api.AutoDrawForActiveBalanceReq) (string, error)
	UsfGraphCheck(fileContent string) ([]*api.UsfGraphCheckResult, error)
}
