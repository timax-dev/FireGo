// Package sysin
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sysin

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/text/gregex"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/model/input/form"
)

// AddonsListInp 获取列表
type AddonsListInp struct {
	form.PageReq
	Name    string `json:"name"           dc:"模块名称或编码"`
	Group   int    `json:"group"          dc:"分组"`
	Status  int    `json:"status"         dc:"安装状态"`
	Scope   string `json:"scope"          dc:"归属域"`
	Enabled int    `json:"enabled"        dc:"运行状态：0全部 1启用 2停用"`
}

// ModulePackageRef 模块关联套餐摘要
type ModulePackageRef struct {
	Id   int64  `json:"id"   dc:"套餐ID"`
	Name string `json:"name" dc:"套餐名称"`
	Code string `json:"code" dc:"套餐编码"`
}

type AddonsListModel struct {
	addons.Skeleton
	GroupName      string              `json:"groupName"        dc:"分组名称"`
	ScopeName      string              `json:"scopeName"        dc:"归属域名称"`
	RoutePrefix    string              `json:"routePrefix"      dc:"后台路由前缀"`
	Enabled        bool                `json:"enabled"          dc:"运行期是否启用"`
	MenuId         int64               `json:"menuId"           dc:"菜单根节点ID"`
	MenuCount      int                 `json:"menuCount"        dc:"菜单子树节点数"`
	Packages       []*ModulePackageRef `json:"packages"         dc:"关联套餐"`
	TenantCount    int64               `json:"tenantCount"      dc:"活跃租户数"`
	InstallVersion string              `json:"installVersion"   dc:"安装版本"`
	InstallStatus  int                 `json:"installStatus"    dc:"安装状态"`
	CanSave        bool                `json:"canSave"          dc:"是否可以更新"`
}

// AddonsStatusInp 更新模块运行状态
type AddonsStatusInp struct {
	Name   string `json:"name"   v:"required#模块编码不能为空" dc:"模块编码"`
	Status int    `json:"status" v:"required#运行状态不能为空" dc:"运行状态：1启用 3停用"`
}

func (in *AddonsStatusInp) Filter(ctx context.Context) (err error) {
	if _, ok := addons.TryGetModule(in.Name); !ok {
		return gerror.Newf("模块「%s」未注册", in.Name)
	}
	if in.Status != consts.AddonsInstallStatusOk && in.Status != consts.AddonsInstallStatusUn {
		return gerror.New("模块运行状态仅允许启用或停用")
	}
	return nil
}

// AddonsBuildInp 提交生成
type AddonsBuildInp struct {
	addons.Skeleton
	Extend []string `json:"extend" dc:"扩展功能"`
}

func (in *AddonsBuildInp) Filter(ctx context.Context) (err error) {
	if in.Name == "" {
		err = gerror.New("插件名称不能为空")
		return
	}

	if !gregex.IsMatchString(`^[a-zA-Z]{1}\w{1,23}$`, in.Name) {
		err = gerror.New("插件名称格式不正确，字母开头，只能包含字母、数字和下划线，长度在2~24之间")
		return
	}
	return
}

// AddonsInstallInp 安装模块
type AddonsInstallInp struct {
	addons.Skeleton
}

// AddonsUpgradeInp 更新模块
type AddonsUpgradeInp struct {
	addons.Skeleton
}

// AddonsUnInstallInp 卸载模块
type AddonsUnInstallInp struct {
	addons.Skeleton
}
