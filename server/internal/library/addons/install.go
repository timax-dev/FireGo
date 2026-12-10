// Package addons
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package addons

import (
	"context"
	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/hgorm/handler"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// InstallRecord 安装记录
type InstallRecord struct {
	Id        int64       `json:"id"        description:"安装ID"`
	Version   string      `json:"version"   description:"安装版本"`
	Status    int         `json:"status"    description:"安装状态"`
	CreatedAt *gtime.Time `json:"createdAt" description:"创建时间"`
	UpdatedAt *gtime.Time `json:"updatedAt" description:"更新时间"`
}

func GetModel(ctx context.Context) *gdb.Model {
	return handler.Model(dao.SysAddonsInstall.Ctx(ctx), &handler.Option{FilterAuth: false, SkipFilterTenant: true})
}

func ScanInstall(m Module) (record *InstallRecord, err error) {
	err = GetModel(m.Ctx()).Where(dao.SysAddonsInstall.Columns().Name, m.GetSkeleton().Name).Scan(&record)
	return
}

// SetRuntimeStatus 持久化模块运行状态，模块编译注册后即可使用，不要求历史安装记录。
func SetRuntimeStatus(ctx context.Context, m Module, status int) error {
	if m == nil {
		return gerror.New("模块未注册")
	}
	if status != consts.AddonsInstallStatusOk && status != consts.AddonsInstallStatusUn {
		return gerror.New("模块运行状态仅允许启用或停用")
	}
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		cols := dao.SysAddonsInstall.Columns()
		sk := m.GetSkeleton()
		record, err := GetModel(ctx).Where(cols.Name, sk.Name).One()
		if err != nil {
			return gerror.Wrap(err, "读取模块运行状态失败")
		}
		data := g.Map{cols.Version: sk.Version, cols.Status: status}
		if !record.IsEmpty() {
			if _, err = GetModel(ctx).Where(cols.Name, sk.Name).Data(data).Update(); err != nil {
				return gerror.Wrap(err, "更新模块运行状态失败")
			}
			return nil
		}
		data[cols.Name] = sk.Name
		if _, err = GetModel(ctx).Data(data).Insert(); err != nil {
			return gerror.Wrap(err, "创建模块运行状态失败")
		}
		return nil
	})
}

// IsInstall 模块是否已安装
func IsInstall(m Module) bool {
	record, err := ScanInstall(m)
	if err != nil {
		g.Log().Debugf(m.Ctx(), "addons.IsInstall err:%+v", err)
		return false
	}
	if record == nil {
		return false
	}
	return record.Status == consts.AddonsInstallStatusOk
}

// Install 安装模块
func Install(m Module) (err error) {
	record, err := ScanInstall(m)
	if err != nil {
		return
	}
	if record != nil && record.Status == consts.AddonsInstallStatusOk {
		return gerror.New("插件已安装，无需重复操作！")
	}

	data := g.Map{
		dao.SysAddonsInstall.Columns().Name:    m.GetSkeleton().Name,
		dao.SysAddonsInstall.Columns().Version: m.GetSkeleton().Version,
		dao.SysAddonsInstall.Columns().Status:  consts.AddonsInstallStatusOk,
	}
	return g.DB().Transaction(m.Ctx(), func(ctx context.Context, tx gdb.TX) error {
		if record != nil {
			// record 是刚查到的旧安装记录，这里按 ID 清理后重新写入。
			// 并发重装时可能已被别的实例删掉，0 行属正常，故只记录错误不中断。
			if _, e := GetModel(ctx).Where(dao.SysAddonsInstall.Columns().Id, record.Id).Delete(); e != nil {
				return e
			}
		}

		if _, err = GetModel(ctx).Data(data).OmitEmptyData().Insert(); err != nil {
			return err
		}
		return m.Install(ctx)
	})
}

// Upgrade 更新模块
func Upgrade(m Module) (err error) {
	record, err := ScanInstall(m)
	if err != nil {
		return
	}

	if record == nil || record.Status != consts.AddonsInstallStatusOk {
		return gerror.New("插件未安装，请安装后操作！")
	}

	data := g.Map{
		dao.SysAddonsInstall.Columns().Version: m.GetSkeleton().Version,
	}
	return g.DB().Transaction(m.Ctx(), func(ctx context.Context, tx gdb.TX) error {
		// record 来自刚查到的安装记录；0 行说明被并发卸载，交给 m.Upgrade 自行判定。
		if _, err = GetModel(ctx).Where(dao.SysAddonsInstall.Columns().Id, record.Id).Data(data).Update(); err != nil {
			return err
		}
		return m.Upgrade(ctx)
	})
}

// UnInstall 卸载模块
func UnInstall(m Module) (err error) {
	record, err := ScanInstall(m)
	if err != nil {
		return
	}

	if record == nil || record.Status != consts.AddonsInstallStatusOk {
		return gerror.New("插件未安装，请安装后操作！")
	}

	data := g.Map{
		dao.SysAddonsInstall.Columns().Version: m.GetSkeleton().Version,
		dao.SysAddonsInstall.Columns().Status:  consts.AddonsInstallStatusUn,
	}
	return g.DB().Transaction(m.Ctx(), func(ctx context.Context, tx gdb.TX) error {
		// record 来自刚查到的安装记录；0 行说明被并发卸载，交给 m.UnInstall 自行判定。
		if _, err = GetModel(ctx).Where(dao.SysAddonsInstall.Columns().Id, record.Id).Data(data).Update(); err != nil {
			return err
		}
		return m.UnInstall(ctx)
	})
}
