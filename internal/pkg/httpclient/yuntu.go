package httpclient

import (
	"context"

	"git.utapp.cn/das-go/internal/pkg/httpclient/api"
)

type YuntuHttpClient interface {
	RebindAnalogsToUsf(ctx context.Context, data *api.RebindAnalogsDTO) (*api.RebindAnalogsVO, error)
	DrawLowVoltageAreas(ctx context.Context, data []*api.DrawLowVoltageAreas) ([]*api.DrawLowVoltageAreasVO, error)
	GenerateCim(ctx context.Context, reqBody *api.UsfConvertRequest) (*api.UsfConvertData, error)
	DrawBatch(ctx context.Context, args []*api.DrawBatchReq) ([]*api.DrawBatchResp, error)
	AutoDrawForActiveBalance(ctx context.Context, args *api.AutoDrawForActiveBalanceReq) (string, error)
	UsfGraphCheck(ctx context.Context, fileContent string) ([]*api.UsfGraphCheckResult, error)
}