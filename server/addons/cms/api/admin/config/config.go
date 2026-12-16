package config

import (
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/addons/cms/model/input/sysin"
)

type GetReq struct {
	g.Meta `path:"/config/get" method:"get" tags:"CMS配置" summary:"获取CMS配置"`
	sysin.ConfigGetInp
}

type GetRes struct {
	*sysin.ConfigGetModel
}

type UpdateReq struct {
	g.Meta `path:"/config/update" method:"post" tags:"CMS配置" summary:"更新CMS配置"`
	sysin.ConfigUpdateInp
}

type UpdateRes struct{}

type MetaReq struct {
	g.Meta `path:"/config/meta" method:"get" tags:"CMS配置" summary:"获取发布审批配置元信息"`
}

type MetaRes struct {
	*sysin.ConfigMetaModel
}
