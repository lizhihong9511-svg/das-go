package common_config

import "git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/trolesubregion"

type RoleSubregionDTO struct {
	RoleId           int64           `json:"roleId" form:"roleId"`
	RoleName         string          `json:"roleName" form:"roleName"`
	CreateName       string          `json:"createName" form:"createName"`
	SubregionDTOList []*SubregionDTO `json:"subregionDTOList" form:"subregionDTOList"`
}

type SubregionDTO struct {
	SubregionMrid string `json:"subregionMrid" form:"subregionMrid"`
	SubregionName string `json:"subregionName" form:"subregionName"`
	RegionMrid    string `json:"regionMrid" form:"regionMrid"`
	RegionName    string `json:"regionName" form:"regionName"`
}

type RolesDTO struct {
	Account       string  `json:"account" form:"account"`
	RoleIds       []int64 `json:"roleIds" form:"roleIds"`
	SubregionMrid string  `json:"subregionMrid" form:"subregionMrid"`
}

type RoleSubregionVO struct {
	RoleSubregionList []*trolesubregion.TRoleSubregion `json:"roleSubregionList" form:"roleSubregionList"`
	UserType          string                           `json:"userType" form:"userType"`
	Account           string                           `json:"account" form:"account"`
	UserName          string                           `json:"userName" form:"userName"`
	UserId            int64                            `json:"userId" form:"userId"`
}

type RoleMapDTO struct {
	RoleId     int64  `json:"roleId" form:"roleId"`
	RoleName   string `json:"roleName" form:"roleName"`
	Adcode     string `json:"adcode" form:"adcode"`
	Adname     string `json:"adname" form:"adname"`
	CreateUser string `json:"createUser" form:"createUser"`
}
