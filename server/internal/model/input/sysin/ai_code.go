// Package sysin
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 FireGo
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sysin

import (
	"hotgo/utility/aikit"
)

// AiCodeInspectModel AI 代码工作台框架自省数据。
//
// 直接嵌入 aikit.InspectReport，与 CLI `inspect --json` 完全同源；
// Tables 为当前默认库表名清单，供前端 CLI 命令构建器下拉选择。
type AiCodeInspectModel struct {
	*aikit.InspectReport
	Tables []string `json:"tables" dc:"当前默认库表名清单"`
}

// AiCodeDoctorModel AI 代码工作台架构体检数据。
type AiCodeDoctorModel struct {
	*aikit.DoctorReport
}
