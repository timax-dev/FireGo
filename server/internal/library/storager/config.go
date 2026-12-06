// Package storager
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package storager

import (
	"context"

	"hotgo/internal/dao"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model"

	"github.com/gogf/gf/v2/database/gdb"
)

var config *model.UploadConfig

func SetConfig(c *model.UploadConfig) {
	config = c
}

func GetConfig() *model.UploadConfig {
	return config
}

// GetModel 附件表统一入口。
//
// 多租户 P3：此前直接返回 dao.SysAttachment.Ctx(ctx)，绕过了租户过滤与写入归属维护，
// 导致 md5 秒传命中其他租户的附件记录（跨租户附件下载），且上传记录不带租户归属。
// 改走 handler.Model 后：读取按租户隔离、写入自动维护归属、缺失条件由兜底审计告警。
func GetModel(ctx context.Context) *gdb.Model {
	return handler.Model(dao.SysAttachment.Ctx(ctx))
}
