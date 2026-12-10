// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 FireGo
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sys

import (
	"context"

	"hotgo/api/admin/aicode"
	"hotgo/internal/service"
)

var (
	AiCode = cAiCode{}
)

type cAiCode struct{}

// Inspect 框架实时自省
func (c *cAiCode) Inspect(ctx context.Context, req *aicode.InspectReq) (res *aicode.InspectRes, err error) {
	data, err := service.SysAiCode().Inspect(ctx)
	if err != nil {
		return
	}
	res = new(aicode.InspectRes)
	res.AiCodeInspectModel = data
	return
}

// Doctor 架构体检
func (c *cAiCode) Doctor(ctx context.Context, req *aicode.DoctorReq) (res *aicode.DoctorRes, err error) {
	data, err := service.SysAiCode().Doctor(ctx)
	if err != nil {
		return
	}
	res = new(aicode.DoctorRes)
	res.AiCodeDoctorModel = data
	return
}
