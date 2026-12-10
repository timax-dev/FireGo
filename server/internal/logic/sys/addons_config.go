// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sys

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/global"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	"hotgo/utility/simple"
)

var AddonsMaskDemoField []string

type sSysAddonsConfig struct{}

func NewSysAddonsConfig() *sSysAddonsConfig {
	return &sSysAddonsConfig{}
}

func init() {
	service.RegisterSysAddonsConfig(NewSysAddonsConfig())
}

func (s *sSysAddonsConfig) validateGroup(addonName, group string) error {
	if addonName == "" {
		return gerror.New("模块名称不能为空")
	}
	if group == "" {
		return gerror.New("分组不能为空")
	}
	return nil
}

// requireModuleConfigScope 未注册与平台域模块均按平台专属配置处理，默认拒绝租户访问。
func (s *sSysAddonsConfig) requireModuleConfigScope(ctx context.Context, addonName string) (string, error) {
	module, ok := addons.TryGetModule(addonName)
	if !ok || module.GetSkeleton().Scope == consts.ModuleScopePlatform {
		if err := hgorm.RequirePlatformIdentity(ctx, "模块配置"); err != nil {
			return "", err
		}
		return consts.ModuleScopePlatform, nil
	}
	return module.GetSkeleton().Scope, nil
}

func (s *sSysAddonsConfig) effectiveTenantId(ctx context.Context) (int64, error) {
	if contexts.GetUser(ctx) == nil {
		return 0, gerror.New("当前身份缺少租户信息，无法访问模块配置")
	}
	if contexts.IsCompanyDept(ctx) {
		return contexts.GetViewTenantId(ctx), nil
	}
	tenantId := contexts.GetTenantId(ctx)
	if tenantId <= 0 {
		return 0, gerror.New("当前身份缺少租户信息，无法访问模块配置")
	}
	return tenantId, nil
}

func (s *sSysAddonsConfig) configModel(ctx context.Context) *gdb.Model {
	return handler.Model(dao.SysAddonsConfig.Ctx(ctx), &handler.Option{FilterAuth: false, SkipFilterTenant: true})
}

// GetConfigByGroup 返回平台默认与当前有效租户覆盖合并后的配置。
func (s *sSysAddonsConfig) GetConfigByGroup(ctx context.Context, in *sysin.GetAddonsConfigInp) (res *sysin.GetAddonsConfigModel, err error) {
	if err = s.validateGroup(in.AddonName, in.Group); err != nil {
		return nil, err
	}
	if _, err = s.requireModuleConfigScope(ctx, in.AddonName); err != nil {
		return nil, err
	}
	tenantId, err := s.effectiveTenantId(ctx)
	if err != nil {
		return nil, err
	}

	cols := dao.SysAddonsConfig.Columns()
	query := s.configModel(ctx).Where(cols.AddonName, in.AddonName).Where(cols.Group, in.Group)
	if tenantId == 0 {
		query = query.Where(cols.TenantId, 0)
	} else {
		query = query.WhereIn(cols.TenantId, []int64{0, tenantId}).OrderAsc(cols.TenantId)
	}
	var models []*entity.SysAddonsConfig
	if err = query.Scan(&models); err != nil {
		return nil, gerror.Wrap(err, "读取模块配置失败")
	}

	merged := make(map[string]*entity.SysAddonsConfig, len(models))
	for _, row := range models {
		if previous, ok := merged[row.Key]; !ok || previous.TenantId == 0 {
			merged[row.Key] = row
		}
	}
	res = new(sysin.GetAddonsConfigModel)
	res.List = make(g.Map, len(merged))
	for key, row := range merged {
		value, conversionErr := s.ConversionType(ctx, row)
		if conversionErr != nil {
			return nil, conversionErr
		}
		res.List[key] = value
		if simple.IsDemo(ctx) && gstr.InArray(AddonsMaskDemoField, key) {
			res.List[key] = consts.DemoTips
		}
	}
	return res, nil
}

// ConversionType 转换类型
func (s *sSysAddonsConfig) ConversionType(ctx context.Context, models *entity.SysAddonsConfig) (value interface{}, err error) {
	if models == nil {
		err = gerror.New("数据不存在")
		return
	}
	return consts.ConvType(models.Value, models.Type), nil
}

// UpdateConfigByGroup 平台写默认行；租户仅从默认模板克隆并更新自己的覆盖行。
func (s *sSysAddonsConfig) UpdateConfigByGroup(ctx context.Context, in *sysin.UpdateAddonsConfigInp) (err error) {
	if err = s.validateGroup(in.AddonName, in.Group); err != nil {
		return err
	}
	if contexts.IsImpersonating(ctx) || contexts.GetViewTenantId(ctx) > 0 {
		return gerror.New("只读代管状态下不能修改模块配置")
	}
	if _, err = s.requireModuleConfigScope(ctx, in.AddonName); err != nil {
		return err
	}
	targetTenantId, err := s.effectiveTenantId(ctx)
	if err != nil {
		return err
	}
	// 平台非代管写操作永远落 tenant_id=0；effectiveTenantId 在非平台缺失时已 fail-closed。
	if contexts.IsCompanyDept(ctx) {
		targetTenantId = 0
	}

	cols := dao.SysAddonsConfig.Columns()
	var defaultRows []*entity.SysAddonsConfig
	if err = s.configModel(ctx).
		Where(cols.AddonName, in.AddonName).Where(cols.Group, in.Group).Where(cols.TenantId, 0).
		Scan(&defaultRows); err != nil {
		return gerror.Wrap(err, "读取平台默认模块配置失败")
	}
	defaults := make(map[string]*entity.SysAddonsConfig, len(defaultRows))
	for _, row := range defaultRows {
		defaults[row.Key] = row
	}
	for key := range in.List {
		if defaults[key] == nil {
			return gerror.Newf("配置项[%s]在平台默认配置中不存在，无法写入", key)
		}
	}

	err = dao.SysAddonsConfig.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		owned := make(map[string]*entity.SysAddonsConfig)
		if targetTenantId > 0 {
			var ownedRows []*entity.SysAddonsConfig
			if queryErr := s.configModel(ctx).
				Where(cols.AddonName, in.AddonName).Where(cols.Group, in.Group).Where(cols.TenantId, targetTenantId).
				Scan(&ownedRows); queryErr != nil {
				return gerror.Wrap(queryErr, "读取租户模块配置覆盖失败")
			}
			for _, row := range ownedRows {
				owned[row.Key] = row
			}
		}

		for key, value := range in.List {
			template := defaults[key]
			row := template
			if targetTenantId > 0 && owned[key] != nil {
				row = owned[key]
			}
			if targetTenantId == 0 || owned[key] != nil {
				result, updateErr := s.configModel(ctx).Where(cols.Id, row.Id).Where(cols.TenantId, targetTenantId).
					Data(g.Map{cols.Value: value, cols.UpdatedAt: gtime.Now()}).Update()
				if updateErr != nil {
					return gerror.Wrap(updateErr, consts.ErrorORM)
				}
				if affectedErr := hgorm.AssertAffected(result, "模块配置不存在或已被删除"); affectedErr != nil {
					return affectedErr
				}
				continue
			}

			if _, insertErr := s.configModel(ctx).Data(g.Map{
				cols.TenantId:     targetTenantId,
				cols.AddonName:    template.AddonName,
				cols.Group:        template.Group,
				cols.Name:         template.Name,
				cols.Type:         template.Type,
				cols.Key:          template.Key,
				cols.Value:        value,
				cols.DefaultValue: template.DefaultValue,
				cols.Sort:         template.Sort,
				cols.Tip:          template.Tip,
				cols.IsDefault:    template.IsDefault,
				cols.Status:       template.Status,
			}).Insert(); insertErr != nil {
				return gerror.Wrap(insertErr, "创建租户模块配置覆盖失败")
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	global.PublishClusterSync(ctx, consts.ClusterSyncSysconfig, nil)
	return nil
}
