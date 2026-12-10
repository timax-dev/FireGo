// Package aicode
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 FireGo
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package aicode

import (
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/model/input/sysin"
)

// InspectReq 框架实时自省
type InspectReq struct {
	g.Meta `path:"/aiCode/inspect" method:"get" tags:"AI代码" summary:"AI 框架实时自省"`
}

type InspectRes struct {
	*sysin.AiCodeInspectModel
}

// DoctorReq 架构体检
type DoctorReq struct {
	g.Meta `path:"/aiCode/doctor" method:"get" tags:"AI代码" summary:"AI 架构体检"`
}

type DoctorRes struct {
	*sysin.AiCodeDoctorModel
}
