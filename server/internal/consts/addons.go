// Package consts
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package consts

import (
	"hotgo/internal/library/dict"
	"hotgo/internal/model"
)

func init() {
	dict.RegisterEnums("addonsGroupOptions", "模块分组", AddonsGroupOptions)
	dict.RegisterEnums("moduleScopeOptions", "模块归属域", ModuleScopeOptions)
	dict.RegisterEnums("addonsInstallStatus", "插件安装状态", AddonsInstallStatusOptions)
	dict.RegisterEnums("addonsRuntimeStatus", "模块运行状态", AddonsRuntimeStatusOptions)
	dict.RegisterEnums("addonsExtend", "插件扩展", AddonsExtendOptions)
}

const (
	AddonsTag = "addons_" // 插件标签前缀
	AddonsDir = "addons"  // 插件路径
)

const (
	ModuleScopePlatform = "platform"
	ModuleScopeTenant   = "tenant"
	ModuleScopeAccount  = "account"
)

var ModuleScopeOptions = []*model.Option{
	dict.GenPrimaryOption(ModuleScopePlatform, "平台"),
	dict.GenSuccessOption(ModuleScopeTenant, "租户"),
	dict.GenInfoOption(ModuleScopeAccount, "全局账号"),
}

const (
	AddonsGroupPlug       = 1 // 业务模块
	AddonsGroupBusiness   = 2 // 外部集成
	AddonsGroupThirdParty = 3 // 平台扩展
	AddonsGroupMiniApp    = 4 // 开发示例
	AddonsGroupCustomer   = 5 // 历史兼容：客户关系
	AddonsGroupActivity   = 6 // 历史兼容：营销及活动
	AddonsGroupServices   = 7 // 历史兼容：常用服务及工具
	AddonsGroupBiz        = 8 // 历史兼容：行业解决方案
)

// AddonsGroupOptions 模块分组选项
var AddonsGroupOptions = []*model.Option{
	dict.GenInfoOption(AddonsGroupPlug, "业务模块"),
	dict.GenInfoOption(AddonsGroupBusiness, "外部集成"),
	dict.GenInfoOption(AddonsGroupThirdParty, "平台扩展"),
	dict.GenInfoOption(AddonsGroupMiniApp, "开发示例"),
}

var AddonsGroupIconMap = map[int]string{
	AddonsGroupPlug:       "AppstoreAddOutlined",
	AddonsGroupBusiness:   "FireOutlined",
	AddonsGroupThirdParty: "ApiOutlined",
	AddonsGroupMiniApp:    "RocketOutlined",
	AddonsGroupCustomer:   "UserSwitchOutlined",
	AddonsGroupActivity:   "TagOutlined",
	AddonsGroupServices:   "ToolOutlined",
	AddonsGroupBiz:        "CheckCircleOutlined",
}

const (
	AddonsInstallStatusOk = 1 // 已安装
	AddonsInstallStatusNo = 2 // 未安装
	AddonsInstallStatusUn = 3 // 已卸载
)

// AddonsInstallStatusOptions 插件安装状态
var AddonsInstallStatusOptions = []*model.Option{
	dict.GenInfoOption(AddonsInstallStatusOk, "已安装"),
	dict.GenInfoOption(AddonsInstallStatusNo, "未安装"),
	dict.GenInfoOption(AddonsInstallStatusUn, "已卸载"),
}

// AddonsRuntimeStatusOptions 模块运行状态选项
var AddonsRuntimeStatusOptions = []*model.Option{
	dict.GenSuccessOption(AddonsInstallStatusOk, "启用"),
	dict.GenWarningOption(AddonsInstallStatusUn, "停用"),
}

const CacheModuleRuntimeEnabledPrefix = "module:runtime:enabled:"

const (
	AddonsExtendResourcePublic   = "resourcePublic"
	AddonsExtendResourceTemplate = "resourceTemplate"
)

// AddonsExtendOptions 插件扩展选项
var AddonsExtendOptions = []*model.Option{
	dict.GenInfoOption(AddonsExtendResourcePublic, "创建静态目录"),
	dict.GenInfoOption(AddonsExtendResourceTemplate, "创建模板目录"),
}
