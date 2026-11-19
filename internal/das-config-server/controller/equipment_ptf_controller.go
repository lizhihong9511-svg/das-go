package controller

import (
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

// QueryRadioAreaPTFList godoc
// @Summary      获取已关联台区的变压器列表
// @Description  获取已关联台区的变压器列表
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param        feederMridList body []string true "馈线Mrid列表"
// @Success      200 {object} core.Response{data=[]equipment.SpecificPowerTransformer} "查询成功"
// @Router       /config/base/equipment/queryRadioAreaPTFList [post]
func (ctrl *EquipmentController) QueryRadioAreaPTFList(context *gin.Context) {
	var feederMridList []string
	if err := context.ShouldBindBodyWithJSON(&feederMridList); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	list, err := ctrl.equipmentService.QueryRadioAreaPTFList(context, feederMridList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, list)
}

// QuerySpecificPTFList godoc
// @Summary      根据馈线获取具备上级单元设备的专变，以及专变下面的台区信息
// @Description  根据馈线获取具备上级单元设备的专变，以及专变下面的台区信息
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param        feederMrid query string false "馈线Mrid"
// @Success      200 {object} core.Response{data=[]equipment.SpecificPTFInfo} "查询成功"
// @Router       /config/base/equipment/querySpecificPTFList [get]
func (ctrl *EquipmentController) QuerySpecificPTFList(context *gin.Context) {
	feederMrid := context.Query("feederMrid")
	list, err := ctrl.equipmentService.QuerySpecificPTFList(context, feederMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, list)
}
