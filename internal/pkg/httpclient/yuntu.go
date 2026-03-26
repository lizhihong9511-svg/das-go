package httpclient

import "git.utapp.cn/das-go/internal/pkg/httpclient/api"

type YuntuHttpClient interface {
	RebindAnalogsToUsf(data *api.RebindAnalogsDTO) (*api.RebindAnalogsVO, error)
	DrawLowVoltageAreas(data []*api.DrawLowVoltageAreas) ([]*api.DrawLowVoltageAreasVO, error)
}
