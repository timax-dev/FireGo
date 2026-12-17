// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
	"hotgo/utility/tree"
	"sort"
	"strings"
	"sync"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

type (
	ISysAiCode interface {
		// Inspect 框架实时自省（纯只读，平台专属）
		Inspect(ctx context.Context) (res *sysin.AiCodeInspectModel, err error)
		// Doctor 架构体检（纯只读，平台专属）
		Doctor(ctx context.Context) (res *sysin.AiCodeDoctorModel, err error)
	}
	ISysAddons interface {
		// List 获取列表
		List(ctx context.Context, in *sysin.AddonsListInp) (list []*sysin.AddonsListModel, totalCount int, err error)
		// Build 提交生成
		Build(ctx context.Context, in *sysin.AddonsBuildInp) (err error)
		// Status 更新模块运行状态
		Status(ctx context.Context, in *sysin.AddonsStatusInp) (err error)
		// Install 安装模块
		Install(ctx context.Context, in *sysin.AddonsInstallInp) (err error)
		// Upgrade 更新模块
		Upgrade(ctx context.Context, in *sysin.AddonsUpgradeInp) (err error)
		// UnInstall 卸载模块
		UnInstall(ctx context.Context, in *sysin.AddonsUnInstallInp) (err error)
	}
	ISysAddonsConfig interface {
		// GetConfigByGroup 获取指定分组的配置
		GetConfigByGroup(ctx context.Context, in *sysin.GetAddonsConfigInp) (res *sysin.GetAddonsConfigModel, err error)
		// ConversionType 转换类型
		ConversionType(ctx context.Context, models *entity.SysAddonsConfig) (value interface{}, err error)
		// UpdateConfigByGroup 更新指定分组的配置
		UpdateConfigByGroup(ctx context.Context, in *sysin.UpdateAddonsConfigInp) (err error)
	}
	ISysAttachment interface {
		// Model ORM模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// Delete 删除附件
		Delete(ctx context.Context, in *sysin.AttachmentDeleteInp) (err error)
		// View 获取附件信息
		View(ctx context.Context, in *sysin.AttachmentViewInp) (res *sysin.AttachmentViewModel, err error)
		// List 获取附件列表
		List(ctx context.Context, in *sysin.AttachmentListInp) (list []*sysin.AttachmentListModel, totalCount int, err error)
		// ClearKind 清空上传类型
		ClearKind(ctx context.Context, in *sysin.AttachmentClearKindInp) (err error)
		// AttachmentKindOption 上传类型选项
		AttachmentKindOption(ctx context.Context) (opts []*model.Option, err error)
	}
	ISysBlacklist interface {
		// Delete 删除
		Delete(ctx context.Context, in *sysin.BlacklistDeleteInp) (err error)
		// Edit 修改/新增
		Edit(ctx context.Context, in *sysin.BlacklistEditInp) (err error)
		// Status 更新状态
		Status(ctx context.Context, in *sysin.BlacklistStatusInp) (err error)
		// View 获取指定信息
		View(ctx context.Context, in *sysin.BlacklistViewInp) (res *sysin.BlacklistViewModel, err error)
		// List 获取列表
		List(ctx context.Context, in *sysin.BlacklistListInp) (list []*sysin.BlacklistListModel, totalCount int, err error)
		// VariableLoad 变化加载
		VariableLoad(ctx context.Context, err error)
		// Load 加载黑名单
		Load(ctx context.Context)
		// VerifyRequest 验证请求的访问IP是否在黑名单，如果存在则返回错误
		VerifyRequest(r *ghttp.Request) (err error)
		// ClusterSync 集群同步
		ClusterSync(ctx context.Context, message *gredis.Message)
	}
	ISysConfig interface {
		// Model 统一入口，自动带上租户过滤与写入归属维护。
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// InitConfig 初始化系统配置
		InitConfig(ctx context.Context)
		// LoadConfig 加载系统配置
		LoadConfig(ctx context.Context) (err error)
		// GetLogin 获取登录配置
		GetLogin(ctx context.Context) (conf *model.LoginConfig, err error)
		// GetWechat 获取微信配置
		// 微信配置会灌入进程级全局单例，必须只读平台值，避免租户请求污染其他租户。
		GetWechat(ctx context.Context) (conf *model.WechatConfig, err error)
		// GetPay 获取支付配置
		// 同 GetWechat：进程级全局单例，只读平台值。
		GetPay(ctx context.Context) (conf *model.PayConfig, err error)
		// GetSms 获取短信配置
		// 同 GetWechat：进程级全局单例，只读平台值。
		GetSms(ctx context.Context) (conf *model.SmsConfig, err error)
		// GetGeo 获取地理配置
		GetGeo(ctx context.Context) (conf *model.GeoConfig, err error)
		// GetUpload 获取上传配置
		// 同 GetWechat：进程级全局单例，只读平台值。
		GetUpload(ctx context.Context) (conf *model.UploadConfig, err error)
		// GetSmtp 获取邮件配置
		GetSmtp(ctx context.Context) (conf *model.EmailConfig, err error)
		// GetBasic 获取基础配置
		GetBasic(ctx context.Context) (conf *model.BasicConfig, err error)
		// GetLoadTCP 获取本地tcp配置
		GetLoadTCP(ctx context.Context) (conf *model.TCPConfig, err error)
		// GetLoadGenerate 获取本地生成配置
		GetLoadGenerate(ctx context.Context) (conf *model.GenerateConfig, err error)
		// GetLoadToken 获取本地token配置
		GetLoadToken(ctx context.Context) (conf *model.TokenConfig, err error)
		// GetLoadLog 获取本地日志配置
		GetLoadLog(ctx context.Context) (conf *model.LogConfig, err error)
		// GetLoadServeLog 获取本地服务日志配置
		GetLoadServeLog(ctx context.Context) (conf *model.ServeLogConfig, err error)
		// GetConfigByGroup 获取指定分组的配置
		// 返回当前身份的生效配置：平台默认 + 本租户覆盖（仅白名单内的展示类键可被覆盖）。
		GetConfigByGroup(ctx context.Context, in *sysin.GetConfigInp) (res *sysin.GetConfigModel, err error)
		// GetConfigForBackstage 后台配置页读取入口（DP3-01）：租户仅可读含可覆盖键的分组且只返回白名单键，
		// 平台密钥分组直接拒绝；内部 GetSmtp/GetLogin/GetBasic 等系统运行时能力不经此入口。
		GetConfigForBackstage(ctx context.Context, in *sysin.GetConfigInp) (res *sysin.GetConfigModel, err error)
		// ConversionType 转换类型
		ConversionType(ctx context.Context, models *entity.SysConfig) (value interface{}, err error)
		// UpdateConfigByGroup 更新指定分组的配置
		//
		// 平台身份修改平台默认行（tenant_id=0）；租户身份只允许修改白名单内的展示类键，
		// 首次修改时从平台默认复制出本租户的覆盖行，不触碰平台默认值。
		UpdateConfigByGroup(ctx context.Context, in *sysin.UpdateConfigInp) (err error)
		// GetThemeDefault 读取当前身份生效的全局默认菜单与外观配置（group=theme）
		GetThemeDefault(ctx context.Context) (conf *model.ThemeConfig, err error)
		// ClusterSync 集群同步
		ClusterSync(ctx context.Context, message *gredis.Message)
	}
	ISysCron interface {
		StartCron(ctx context.Context)
		// Delete 删除
		Delete(ctx context.Context, in *sysin.CronDeleteInp) (err error)
		// Edit 修改/新增
		Edit(ctx context.Context, in *sysin.CronEditInp) (err error)
		// Status 更新状态
		Status(ctx context.Context, in *sysin.CronStatusInp) (err error)
		// MaxSort 最大排序
		MaxSort(ctx context.Context, in *sysin.CronMaxSortInp) (res *sysin.CronMaxSortModel, err error)
		// View 获取指定信息
		View(ctx context.Context, in *sysin.CronViewInp) (res *sysin.CronViewModel, err error)
		// List 获取列表
		List(ctx context.Context, in *sysin.CronListInp) (list []*sysin.CronListModel, totalCount int, err error)
		// GetName 获取分组名称
		GetName(ctx context.Context, id int64) (name string, err error)
		// OnlineExec 在线执行
		OnlineExec(ctx context.Context, in *sysin.OnlineExecInp) (err error)
		// DispatchLog 查看指定任务的调度日志
		DispatchLog(ctx context.Context, in *sysin.DispatchLogInp) (res *sysin.DispatchLogModel, err error)
	}
	ISysCronGroup interface {
		// Delete 删除
		Delete(ctx context.Context, in *sysin.CronGroupDeleteInp) (err error)
		// Edit 修改/新增
		Edit(ctx context.Context, in *sysin.CronGroupEditInp) (err error)
		// Status 更新状态
		Status(ctx context.Context, in *sysin.CronGroupStatusInp) (err error)
		// MaxSort 最大排序
		MaxSort(ctx context.Context, in *sysin.CronGroupMaxSortInp) (res *sysin.CronGroupMaxSortModel, err error)
		// View 获取指定信息
		View(ctx context.Context, in *sysin.CronGroupViewInp) (res *sysin.CronGroupViewModel, err error)
		// List 获取列表
		List(ctx context.Context, in *sysin.CronGroupListInp) (list []*sysin.CronGroupListModel, totalCount int, err error)
		// Select 选项
		Select(ctx context.Context, in *sysin.CronGroupSelectInp) (res *sysin.CronGroupSelectModel, err error)
	}
	ISysCurdDemo interface {
		// Model CURD列表ORM模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// List 获取CURD列表列表
		List(ctx context.Context, in *sysin.CurdDemoListInp) (list []*sysin.CurdDemoListModel, totalCount int, err error)
		// Export 导出CURD列表
		Export(ctx context.Context, in *sysin.CurdDemoListInp) (err error)
		// Edit 修改/新增CURD列表
		Edit(ctx context.Context, in *sysin.CurdDemoEditInp) (err error)
		// Delete 删除CURD列表
		Delete(ctx context.Context, in *sysin.CurdDemoDeleteInp) (err error)
		// MaxSort 获取CURD列表最大排序
		MaxSort(ctx context.Context, in *sysin.CurdDemoMaxSortInp) (res *sysin.CurdDemoMaxSortModel, err error)
		// View 获取CURD列表指定信息
		View(ctx context.Context, in *sysin.CurdDemoViewInp) (res *sysin.CurdDemoViewModel, err error)
		// Status 更新CURD列表状态
		Status(ctx context.Context, in *sysin.CurdDemoStatusInp) (err error)
		// Switch 更新CURD列表开关
		Switch(ctx context.Context, in *sysin.CurdDemoSwitchInp) (err error)
	}
	ISysDictData interface {
		// Model 统一入口，写入自动维护租户归属，读取自动限定本租户。
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// Delete 删除
		Delete(ctx context.Context, in *sysin.DictDataDeleteInp) error
		// Edit 修改/新增
		Edit(ctx context.Context, in *sysin.DictDataEditInp) (err error)
		// List 获取列表
		//
		// 安全：必须经 tenantconf.DictDataModel 取得「平台默认(tenant_id=0) + 本租户整类覆盖」的
		// 可见范围，禁止裸 dao 查询——否则传入某 type 时会把其他租户的同名类型数据一并读出（跨租户泄漏）。
		List(ctx context.Context, in *sysin.DictDataListInp) (list []*sysin.DictDataListModel, totalCount int, err error)
		// GetId 获取指定类型的ID
		// 同类型存在平台默认与租户覆盖时，优先取租户行。
		GetId(ctx context.Context, t string) (id int64, err error)
		// GetType 获取指定ID的类型标识
		GetType(ctx context.Context, id int64) (types string, err error)
		// GetTypes 获取指定ID的所有类型标识，包含下级
		GetTypes(ctx context.Context, id int64) (types []string, err error)
		// Select 获取列表
		Select(ctx context.Context, in *sysin.DataSelectInp) (list sysin.DataSelectModel, err error)
	}
	ISysDictType interface {
		// Model 统一入口，写入自动维护租户归属，读取自动限定本租户。
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// Tree 树
		Tree(ctx context.Context) (list []*sysin.DictTypeTree, err error)
		// Delete 删除
		Delete(ctx context.Context, in *sysin.DictTypeDeleteInp) (err error)
		// Edit 修改/新增
		Edit(ctx context.Context, in *sysin.DictTypeEditInp) (err error)
		// TreeSelect 获取类型关系树选项
		TreeSelect(ctx context.Context, in *sysin.DictTreeSelectInp) (list []*sysin.DictTypeTree, err error)
		// BuiltinSelect 内置字典选项
		BuiltinSelect() (list []*sysin.DictTypeTree)
	}
	ISysEmsLog interface {
		// Model 统一入口，读取按租户隔离、写入自动维护归属。
		//
		// 与访问日志/服务日志同口径（P0-03）：平台超管需跨租户运维排查邮件发送异常，
		// 故默认声明跨租户读取；平台普通成员仍收敛到 tenant_id=0，租户身份不受影响。
		// 无身份调用（登录前发送/校验验证码）走 SystemScope 分支，不受该选项影响。
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// Delete 删除
		Delete(ctx context.Context, in *sysin.EmsLogDeleteInp) (err error)
		// Edit 修改/新增
		Edit(ctx context.Context, in *sysin.EmsLogEditInp) (err error)
		// Status 更新部门状态
		Status(ctx context.Context, in *sysin.EmsLogStatusInp) (err error)
		// View 获取指定字典类型信息
		View(ctx context.Context, in *sysin.EmsLogViewInp) (res *sysin.EmsLogViewModel, err error)
		// List 获取列表
		List(ctx context.Context, in *sysin.EmsLogListInp) (list []*sysin.EmsLogListModel, totalCount int, err error)
		// Send 发送邮件
		Send(ctx context.Context, in *sysin.SendEmsInp) (err error)
		// GetTemplate 获取指定邮件模板
		GetTemplate(ctx context.Context, template string, config *model.EmailConfig) (val string, err error)
		// AllowSend 是否允许发送
		AllowSend(ctx context.Context, models *entity.SysEmsLog, config *model.EmailConfig) (err error)
		// NowDayIpSendCount 当天IP累计发送次数
		NowDayIpSendCount(ctx context.Context, event string) (count int, err error)
		// VerifyCode 效验验证码
		VerifyCode(ctx context.Context, in *sysin.VerifyEmsCodeInp) (err error)
	}
	ISysGenCodes interface {
		// Delete 删除
		Delete(ctx context.Context, in *sysin.GenCodesDeleteInp) (err error)
		// Edit 修改/新增
		Edit(ctx context.Context, in *sysin.GenCodesEditInp) (res *sysin.GenCodesEditModel, err error)
		// Status 更新部门状态
		Status(ctx context.Context, in *sysin.GenCodesStatusInp) (err error)
		// MaxSort 最大排序
		MaxSort(ctx context.Context, in *sysin.GenCodesMaxSortInp) (res *sysin.GenCodesMaxSortModel, err error)
		// View 获取指定字典类型信息
		View(ctx context.Context, in *sysin.GenCodesViewInp) (res *sysin.GenCodesViewModel, err error)
		// List 获取列表
		List(ctx context.Context, in *sysin.GenCodesListInp) (list []*sysin.GenCodesListModel, totalCount int, err error)
		// Selects 选项
		Selects(ctx context.Context, in *sysin.GenCodesSelectsInp) (res *sysin.GenCodesSelectsModel, err error)
		// TableSelect 表选项
		TableSelect(ctx context.Context, in *sysin.GenCodesTableSelectInp) (res []*sysin.GenCodesTableSelectModel, err error)
		// ColumnSelect 表字段选项
		ColumnSelect(ctx context.Context, in *sysin.GenCodesColumnSelectInp) (res []*sysin.GenCodesColumnSelectModel, err error)
		// ColumnList 表字段列表
		ColumnList(ctx context.Context, in *sysin.GenCodesColumnListInp) (res []*sysin.GenCodesColumnListModel, err error)
		// Preview 生成预览
		Preview(ctx context.Context, in *sysin.GenCodesPreviewInp) (res *sysin.GenCodesPreviewModel, err error)
		// Build 提交生成
		Build(ctx context.Context, in *sysin.GenCodesBuildInp) (err error)
	}
	ISysLog interface {
		// Model 请求日志Orm模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// Export 导出
		Export(ctx context.Context, in *sysin.LogListInp) (err error)
		// RealWrite 真实写入
		//
		// 这里刻意不走统一入口：日志归属已由 AnalysisLog 固化在实体中，
		// 队列消费者落库时没有请求身份，若经写入钩子反而会把归属改写成平台。
		// 读取侧（列表/详情/导出）仍统一走 s.Model，按租户隔离。
		RealWrite(ctx context.Context, log entity.SysLog) (err error)
		// AutoLog 根据配置自动记录请求日志
		AutoLog(ctx context.Context) error
		// AnalysisLog 解析日志数据
		AnalysisLog(ctx context.Context) entity.SysLog
		// SimplifyHeaderParams 过滤掉请求头中的大参数
		SimplifyHeaderParams(data *gjson.Json) *gjson.Json
		// View 获取指定请求日志信息
		View(ctx context.Context, in *sysin.LogViewInp) (res *sysin.LogViewModel, err error)
		// Delete 删除请求日志
		Delete(ctx context.Context, in *sysin.LogDeleteInp) (err error)
		// List 请求日志列表
		List(ctx context.Context, in *sysin.LogListInp) (list []*sysin.LogListModel, totalCount int, err error)
	}
	ISysLoginLog interface {
		// Model 登录日志Orm模型
		//
		// 与访问日志/服务日志同口径（P0-03）：平台超管需跨租户运维排查登录异常，
		// 故默认声明跨租户读取；平台普通成员仍收敛到 tenant_id=0，租户身份不受影响。
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// List 获取登录日志列表
		List(ctx context.Context, in *sysin.LoginLogListInp) (list []*sysin.LoginLogListModel, totalCount int, err error)
		// Export 导出登录日志
		Export(ctx context.Context, in *sysin.LoginLogListInp) (err error)
		// Delete 删除登录日志
		Delete(ctx context.Context, in *sysin.LoginLogDeleteInp) (err error)
		// Push 推送登录日志
		Push(ctx context.Context, in *sysin.LoginLogPushInp)
		// RealWrite 真实写入
		RealWrite(ctx context.Context, models entity.SysLoginLog) (err error)
	}
	ISysNormalTreeDemo interface {
		// Model 普通树表ORM模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// List 获取普通树表列表
		List(ctx context.Context, in *sysin.NormalTreeDemoListInp) (list []*sysin.NormalTreeDemoListModel, totalCount int, err error)
		// Edit 修改/新增普通树表
		Edit(ctx context.Context, in *sysin.NormalTreeDemoEditInp) (err error)
		// Delete 删除普通树表
		Delete(ctx context.Context, in *sysin.NormalTreeDemoDeleteInp) (err error)
		// MaxSort 获取普通树表最大排序
		MaxSort(ctx context.Context, in *sysin.NormalTreeDemoMaxSortInp) (res *sysin.NormalTreeDemoMaxSortModel, err error)
		// View 获取普通树表指定信息
		View(ctx context.Context, in *sysin.NormalTreeDemoViewInp) (res *sysin.NormalTreeDemoViewModel, err error)
		// TreeOption 获取普通树表关系树选项
		TreeOption(ctx context.Context) (nodes []tree.Node, err error)
	}
	ISysOptionTreeDemo interface {
		// Model 选项树表ORM模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// List 获取选项树表列表
		List(ctx context.Context, in *sysin.OptionTreeDemoListInp) (list []*sysin.OptionTreeDemoListModel, totalCount int, err error)
		// Edit 修改/新增选项树表
		Edit(ctx context.Context, in *sysin.OptionTreeDemoEditInp) (err error)
		// Delete 删除选项树表
		Delete(ctx context.Context, in *sysin.OptionTreeDemoDeleteInp) (err error)
		// MaxSort 获取选项树表最大排序
		MaxSort(ctx context.Context, in *sysin.OptionTreeDemoMaxSortInp) (res *sysin.OptionTreeDemoMaxSortModel, err error)
		// View 获取选项树表指定信息
		View(ctx context.Context, in *sysin.OptionTreeDemoViewInp) (res *sysin.OptionTreeDemoViewModel, err error)
		// TreeOption 获取选项树表关系树选项
		TreeOption(ctx context.Context) (nodes []tree.Node, err error)
	}
	ISysPackage interface {
		// Model 套餐ORM模型（平台级主数据，跳过租户过滤）
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// List 获取套餐列表
		List(ctx context.Context, in *sysin.PackageListInp) (list []*sysin.PackageListModel, totalCount int, err error)
		// Export 导出套餐
		Export(ctx context.Context, in *sysin.PackageListInp) (err error)
		// Edit 修改/新增套餐
		Edit(ctx context.Context, in *sysin.PackageEditInp) (err error)
		// Delete 删除套餐（软删；被租户引用时拒绝）
		Delete(ctx context.Context, in *sysin.PackageDeleteInp) (err error)
		// Status 更新套餐状态
		Status(ctx context.Context, in *sysin.PackageStatusInp) (err error)
		// MaxSort 获取最大排序
		MaxSort(ctx context.Context, in *sysin.PackageMaxSortInp) (res *sysin.PackageMaxSortModel, err error)
		// View 获取指定套餐信息
		View(ctx context.Context, in *sysin.PackageViewInp) (res *sysin.PackageViewModel, err error)
		// Option 套餐下拉选项（仅启用套餐；供租户开通/编辑）
		Option(ctx context.Context, in *sysin.PackageOptionInp) (res *sysin.PackageOptionModel, err error)
		// GetMenuIds 读取套餐已授权的菜单集合（开通租户时套用）。
		//
		// 平台守卫：套餐为平台级主数据，租户身份不得读取其配置细节。
		GetMenuIds(ctx context.Context, in *sysin.PackageMenuGetInp) (res *sysin.PackageMenuGetModel, err error)
		// UpdateMenuIds 保存套餐功能授权（全量覆盖，同事务替换）。
		//
		// 设计约束：
		//   - 只允许平台身份操作（套餐是平台级主数据）；
		//   - 平台专属菜单不得写入套餐：租户开通时会把这些菜单从授权里剔除，
		//     若允许存进套餐，会让管理员误以为已授权（实际被静默过滤）。这里直接拒绝并指名。
		//   - 全量覆盖语义：先删后插，避免「取消勾选」不生效。
		UpdateMenuIds(ctx context.Context, in *sysin.PackageMenuUpdateInp) (err error)
		// ModuleGroups 获取非平台域模块菜单分组
		ModuleGroups(ctx context.Context) (list []*sysin.PackageModuleGroup, err error)
		// SyncToTenants 安全增量同步套餐菜单至存量租户根角色
		SyncToTenants(ctx context.Context, in *sysin.PackageSyncTenantsInp) (res *sysin.PackageSyncTenantsModel, err error)
	}
	ISysProvinces interface {
		// Tree 关系树选项列表
		Tree(ctx context.Context) (list []*sysin.ProvincesTree, err error)
		// Delete 删除省市区数据
		Delete(ctx context.Context, in *sysin.ProvincesDeleteInp) (err error)
		// Edit 修改/新增省市区数据
		Edit(ctx context.Context, in *sysin.ProvincesEditInp) (err error)
		// Status 更新省市区状态
		Status(ctx context.Context, in *sysin.ProvincesStatusInp) (err error)
		// MaxSort 最大排序
		MaxSort(ctx context.Context, in *sysin.ProvincesMaxSortInp) (res *sysin.ProvincesMaxSortModel, err error)
		// View 获取省市区信息
		View(ctx context.Context, in *sysin.ProvincesViewInp) (res *sysin.ProvincesViewModel, err error)
		// List 获取列表
		List(ctx context.Context, in *sysin.ProvincesListInp) (list []*sysin.ProvincesListModel, totalCount int, err error)
		// ChildrenList 获取省市区下级列表
		ChildrenList(ctx context.Context, in *sysin.ProvincesChildrenListInp) (list []*sysin.ProvincesChildrenListModel, totalCount int, err error)
		// UniqueId 获取省市区下级列表
		UniqueId(ctx context.Context, in *sysin.ProvincesUniqueIdInp) (res *sysin.ProvincesUniqueIdModel, err error)
		// Select 省市区选项
		Select(ctx context.Context, in *sysin.ProvincesSelectInp) (res *sysin.ProvincesSelectModel, err error)
	}
	ISysServeLicense interface {
		// Model 服务许可证ORM模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// List 获取服务许可证列表
		List(ctx context.Context, in *sysin.ServeLicenseListInp) (list []*sysin.ServeLicenseListModel, totalCount int, err error)
		// Export 导出服务许可证
		Export(ctx context.Context, in *sysin.ServeLicenseListInp) (err error)
		// Edit 修改/新增服务许可证
		Edit(ctx context.Context, in *sysin.ServeLicenseEditInp) (err error)
		// Delete 删除服务许可证
		Delete(ctx context.Context, in *sysin.ServeLicenseDeleteInp) (err error)
		// View 获取服务许可证指定信息
		View(ctx context.Context, in *sysin.ServeLicenseViewInp) (res *sysin.ServeLicenseViewModel, err error)
		// Status 更新服务许可证状态
		Status(ctx context.Context, in *sysin.ServeLicenseStatusInp) (err error)
		// AssignRouter 分配服务许可证路由
		AssignRouter(ctx context.Context, in *sysin.ServeLicenseAssignRouterInp) (err error)
		// GetByAppId 按应用ID与分组获取服务许可证（供监控等内部模块复用）
		GetByAppId(ctx context.Context, appId, group string) (res *entity.SysServeLicense, err error)
	}
	ISysServeLog interface {
		// Model 服务日志Orm模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// List 获取服务日志列表
		List(ctx context.Context, in *sysin.ServeLogListInp) (list []*sysin.ServeLogListModel, totalCount int, err error)
		// Export 导出服务日志
		Export(ctx context.Context, in *sysin.ServeLogListInp) (err error)
		// Delete 删除服务日志
		Delete(ctx context.Context, in *sysin.ServeLogDeleteInp) (err error)
		// View 获取服务日志指定信息
		View(ctx context.Context, in *sysin.ServeLogViewInp) (res *sysin.ServeLogViewModel, err error)
		// RealWrite 真实写入
		// 与访问/登录日志一致（P3-6）：归属由 LoggingServeLogHandler 在入队/写库前固化进载荷，
		// 此处保持裸直连、不经写入钩子——队列消费者落库时无请求身份，避免归属被介入改写。
		// 读取侧（列表/详情/删除）仍统一走 s.Model，按租户隔离。
		RealWrite(ctx context.Context, models entity.SysServeLog) (err error)
	}
	ISysSmsLog interface {
		// Model 统一入口，读取按租户隔离、写入自动维护归属。
		//
		// 与访问日志/服务日志同口径（P0-03）：平台超管需跨租户运维排查短信用量与异常，
		// 故默认声明跨租户读取；平台普通成员仍收敛到 tenant_id=0，租户身份不受影响。
		// 无身份调用（登录前发送/校验验证码）走 SystemScope 分支，不受该选项影响。
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// Delete 删除
		Delete(ctx context.Context, in *sysin.SmsLogDeleteInp) (err error)
		// View 获取指定字典类型信息
		View(ctx context.Context, in *sysin.SmsLogViewInp) (res *sysin.SmsLogViewModel, err error)
		// List 获取列表
		List(ctx context.Context, in *sysin.SmsLogListInp) (list []*sysin.SmsLogListModel, totalCount int, err error)
		// SendCode 发送验证码
		SendCode(ctx context.Context, in *sysin.SendCodeInp) (err error)
		// GetTemplate 获取指定短信模板
		GetTemplate(ctx context.Context, template string, config *model.SmsConfig) (val string, err error)
		// AllowSend 是否允许发送
		AllowSend(ctx context.Context, models *entity.SysSmsLog, config *model.SmsConfig) (err error)
		// NowDayIpSendCount 当天IP累计发送次数
		NowDayIpSendCount(ctx context.Context, event string) (count int, err error)
		// VerifyCode 效验验证码
		VerifyCode(ctx context.Context, in *sysin.VerifyCodeInp) (err error)
	}
	ISysTenant interface {
		// Model 租户主数据ORM模型。
		// 租户主数据为平台级数据，本身不含 tenant_id，仅平台角色可访问（由路由 + casbin 菜单权限控制），
		// 因此显式跳过多租户过滤与数据权限过滤；统一经 handler.Model 入口。
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// List 获取租户列表
		List(ctx context.Context, in *sysin.TenantListInp) (list []*sysin.TenantListModel, totalCount int, err error)
		// View 获取指定租户信息
		View(ctx context.Context, in *sysin.TenantViewInp) (res *sysin.TenantViewModel, err error)
		// Info 获取本租户信息（租户端只读）。
		// 租户ID 一律以 contexts.GetTenantId(ctx) 为准，忽略任何客户端传入，杜绝越权读取他租户。
		// hg_sys_tenant 为平台主数据（无 tenant_id 列），复用 SkipFilterTenant 的 Model 并显式 WherePri(本租户)；
		// 该表不含 tenant_id，兜底审计不会命中，阻断态下亦可正常读取。
		// 平台身份（tenant_id<=0）无所属租户，返回 IsPlatform=true。
		Info(ctx context.Context) (res *sysin.TenantInfoModel, err error)
		// Handoff 平台超管签发 30 秒一次性租户跳转票据。
		Handoff(ctx context.Context, in *sysin.TenantHandoffInp) (res *sysin.TenantHandoffModel, err error)
		// Edit 修改/新增租户
		Edit(ctx context.Context, in *sysin.TenantEditInp) (err error)
		// Delete 删除租户（G-12，决策 D3：软删除 + 停用）
		//
		// 语义：只做软删除，数据全部保留、可恢复，不物理删除任何行，因此不会产生孤儿数据。
		// 同事务把 status 置为停用，作为双保险：即便某处漏了软删过滤，
		// checkTenantUsable 仍会因停用而拒绝登录与代管。
		//
		// 与旧实现的差别：旧版是硬删除且「租户下有成员即拒删」。改为软删除后该前置限制取消——
		// 成员数据原样保留，其登录会被 checkTenantUsable 拒绝（租户已停用且已软删），
		// 不存在孤儿数据；若将来需要恢复租户，成员关系仍完整可用。
		Delete(ctx context.Context, in *sysin.TenantDeleteInp) (err error)
		// Status 更新租户状态
		Status(ctx context.Context, in *sysin.TenantStatusInp) (err error)
		// Export 导出租户
		Export(ctx context.Context, in *sysin.TenantListInp) (err error)
		// Open 开通租户：单事务编排「租户主数据 + 根部门 + 管理员角色 + 菜单授权 + 负责人账号」。
		//
		// 与 Edit 的分工：Edit 只维护租户主数据行（历史回填/改资料），Open 交付一个可登录的租户。
		// 仅平台超管可执行，原因有二：
		//  1. 开通必然跨租户写入（新 tenant_id 下的部门/角色/成员），平台身份下 SaveTenant 不重写归属，
		//     必须显式赋值，属平台代租户写入；
		//  2. 负责人账号复用 AdminMember().Edit()，其 VerifyRoleId 对非超管会按租户过滤裁剪角色，
		//     看不到刚建的新租户角色。
		//
		// 任一步失败整体回滚（gf 嵌套事务走保存点，内层 Edit 的事务不会独立提交）。
		Open(ctx context.Context, in *sysin.TenantOpenInp) (res *sysin.TenantOpenModel, err error)
		// Renew 租户续期。到期拒绝登录/请求已由 resolveTenant 落地，这里提供运维续期入口。
		// expireAt 留空表示改为不限期（写 NULL）。
		Renew(ctx context.Context, in *sysin.TenantRenewInp) (res *sysin.TenantRenewModel, err error)
		// Stats 租户维度基础统计（G-09：成员数/订单数/附件存储）。
		//
		// 口径：
		//   - 平台运营数据，assertPlatform 守卫（与 List 同级）；代管态下与 /tenant/list 一致仍看全量。
		//   - 成员数为现存成员行（hg_admin_member 无软删列，删除即物理删除）；租户列表排除软删（G-12）；
		//     订单为 hg_admin_order 充值订单；存储为 hg_sys_attachment.size 字节合计。
		//   - 汇总（summary）仅统计租户行（tenantId>0），平台自身行单列供参照。
		//   - 三条 GROUP BY 聚合一次取回，避免逐租户 N+1 查询。
		//
		// 跨租户聚合必须显式 SkipFilterTenant（同时关闭 FilterAuth 数据权限裁剪），
		// 与租户主数据 Model 同口径；assertPlatform 已保证平台身份，审计钩子对平台永不触发，
		// 不存在隔离绕过（G-04/G-05 口径）。
		Stats(ctx context.Context, in *sysin.TenantStatsInp) (list []*sysin.TenantStatsModel, summary *sysin.TenantStatsSummary, err error)
		// ===== UPG-UX1：平台运营租户用户/角色运维（仅平台身份，跨租户目标租户作用域） =====
		TenantRoleList(ctx context.Context, in *sysin.TenantRoleListInp) (res *sysin.TenantRoleListModel, err error)
		TenantRoleEdit(ctx context.Context, in *sysin.TenantRoleEditInp) (err error)
		TenantRoleDelete(ctx context.Context, in *sysin.TenantRoleDeleteInp) (err error)
		TenantRolePermissions(ctx context.Context, in *sysin.TenantRolePermissionsInp) (res *sysin.TenantRolePermissionsModel, err error)
		TenantRoleUpdatePermissions(ctx context.Context, in *sysin.TenantRoleUpdatePermissionsInp) (err error)
		TenantRoleDataScopeEdit(ctx context.Context, in *sysin.TenantRoleDataScopeEditInp) (err error)
		TenantMemberList(ctx context.Context, in *sysin.TenantMemberListInp) (list []*sysin.TenantMemberListModel, totalCount int, err error)
		TenantMemberOptions(ctx context.Context, in *sysin.TenantMemberOptionsInp) (res *sysin.TenantMemberOptionsModel, err error)
		TenantMemberEdit(ctx context.Context, in *sysin.TenantMemberEditInp) (err error)
		TenantMemberStatus(ctx context.Context, in *sysin.TenantMemberStatusInp) (err error)
		TenantMemberResetPwd(ctx context.Context, in *sysin.TenantMemberResetPwdInp) (err error)
		TenantMemberDelete(ctx context.Context, in *sysin.TenantMemberDeleteInp) (err error)
		// ===== UPG-AUTH1：租户功能授权天花板（平台专属） =====
		// TenantAuthModuleGroups 返回所有非平台域可授权业务模块分组与基础系统能力菜单。
		TenantAuthModuleGroups(ctx context.Context) (res *sysin.TenantAuthModuleGroupsModel, err error)
		// TenantAuthGet 返回目标租户当前已授权的菜单、成员上限与命中模块。
		TenantAuthGet(ctx context.Context, in *sysin.TenantAuthGetInp) (res *sysin.TenantAuthGetModel, err error)
		// TenantAuthUpdate 保存目标租户功能授权（全量覆盖 + 事务内级联裁剪角色权限 + 刷新 Casbin）。
		TenantAuthUpdate(ctx context.Context, in *sysin.TenantAuthUpdateInp) (res *sysin.TenantAuthUpdateModel, err error)
		// GetTenantAllowedMenuIds 读取租户功能授权天花板（兼容 auth_initialized=0 的历史夹具租户）。
		GetTenantAllowedMenuIds(ctx context.Context, tenantId int64) (allowed map[int64]struct{}, enforced bool, err error)
		// AssertTenantMemberLimit 成员数上限硬校验（仅新增成员时调用）。
		AssertTenantMemberLimit(ctx context.Context, tenantId int64) error
		// ExpireInvite 过期邀请（由定时任务调用，见 internal/crons/tenant_invite.go）：
		// pending 且已过期 → expired，同时租户 pending → expired 并停用。
		ExpireInvite(ctx context.Context, inviteId int64, tenantId int64) error
		// AcceptInvitation 接受开通/加入邀请（P4-02）：激活预建成员与账号，并接受邀请（租户转 active）。
		//
		// 已有账号路径不重置密码（Password 留空沿用原账号凭据）；新账号路径使用 Password。
		// 全程单事务 + 邀请状态机（pending→accepted），状态条件更新防交错。
		AcceptInvitation(ctx context.Context, in *sysin.AcceptInvitationInp) (res *sysin.AcceptInvitationModel, err error)
	}
	ISysTestCategory interface {
		// Model 测试分类ORM模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// List 获取测试分类列表
		List(ctx context.Context, in *sysin.TestCategoryListInp) (list []*sysin.TestCategoryListModel, totalCount int, err error)
		// Edit 修改/新增测试分类
		Edit(ctx context.Context, in *sysin.TestCategoryEditInp) (err error)
		// Delete 删除测试分类
		Delete(ctx context.Context, in *sysin.TestCategoryDeleteInp) (err error)
		// MaxSort 获取测试分类最大排序
		MaxSort(ctx context.Context, in *sysin.TestCategoryMaxSortInp) (res *sysin.TestCategoryMaxSortModel, err error)
		// View 获取测试分类指定信息
		View(ctx context.Context, in *sysin.TestCategoryViewInp) (res *sysin.TestCategoryViewModel, err error)
		// Status 更新测试分类状态
		Status(ctx context.Context, in *sysin.TestCategoryStatusInp) (err error)
		// Option 获取测试分类选项
		Option(ctx context.Context) (opts []*model.Option, err error)
	}
	// IBizApproval 跨模块审批协同契约：由审批中心插件实现并注册到主模块，
	// 任意业务插件（如 CMS）只经本接口发起/撤回/查询审批，禁止跨插件 import。
	IBizApproval interface {
		// IsAvailable 判断审批模块是否已注册且运行期启用
		IsAvailable(ctx context.Context) bool
		// ListEnabledFlows 查询当前租户启用的审批流列表
		ListEnabledFlows(ctx context.Context, category string) ([]*sysin.BizApprovalFlowOption, error)
		// SubmitApproval 发起审批实例
		SubmitApproval(ctx context.Context, in *sysin.BizApprovalSubmitInp) (*sysin.BizApprovalSubmitModel, error)
		// CancelApproval 发起人或同租户管理员撤回审批实例
		CancelApproval(ctx context.Context, in *sysin.BizApprovalCancelInp) error
		// GetBizApprovalStatus 按 BizType+BizId 或 InstanceId 查询审批状态与历史
		GetBizApprovalStatus(ctx context.Context, in *sysin.BizApprovalStatusInp) (*sysin.BizApprovalStatusModel, error)
		// ListTodoTasks 查询当前用户的审批待办（供统一审批面板与跨模块测试复用）
		ListTodoTasks(ctx context.Context, in *sysin.BizApprovalTaskQuery) ([]*sysin.BizApprovalTaskItem, int, error)
		// ApproveTask 同意审批任务
		ApproveTask(ctx context.Context, in *sysin.BizApprovalTaskActionInp) error
		// RejectTask 驳回审批任务
		RejectTask(ctx context.Context, in *sysin.BizApprovalTaskActionInp) error
		// TransferTask 转办审批任务
		TransferTask(ctx context.Context, in *sysin.BizApprovalTransferInp) error
	}
	// IBizApprovalCallback 业务模块审批事件回调契约（按 bizType 注册）。
	IBizApprovalCallback interface {
		OnApprovalEvent(ctx context.Context, evt *sysin.BizApprovalEvent) error
	}
)

var (
	localSysAiCode         ISysAiCode
	localSysAddons         ISysAddons
	localSysAddonsConfig   ISysAddonsConfig
	localSysAttachment     ISysAttachment
	localSysBlacklist      ISysBlacklist
	localSysConfig         ISysConfig
	localSysCron           ISysCron
	localSysCronGroup      ISysCronGroup
	localSysCurdDemo       ISysCurdDemo
	localSysDictData       ISysDictData
	localSysDictType       ISysDictType
	localSysEmsLog         ISysEmsLog
	localSysGenCodes       ISysGenCodes
	localSysLog            ISysLog
	localSysLoginLog       ISysLoginLog
	localSysNormalTreeDemo ISysNormalTreeDemo
	localSysOptionTreeDemo ISysOptionTreeDemo
	localSysPackage        ISysPackage
	localSysProvinces      ISysProvinces
	localSysServeLicense   ISysServeLicense
	localSysServeLog       ISysServeLog
	localSysSmsLog         ISysSmsLog
	localSysTenant         ISysTenant
	localSysTestCategory   ISysTestCategory
)

func SysAiCode() ISysAiCode {
	if localSysAiCode == nil {
		panic("implement not found for interface ISysAiCode, forgot register?")
	}
	return localSysAiCode
}

func RegisterSysAiCode(i ISysAiCode) {
	localSysAiCode = i
}

func SysAddons() ISysAddons {
	if localSysAddons == nil {
		panic("implement not found for interface ISysAddons, forgot register?")
	}
	return localSysAddons
}

func RegisterSysAddons(i ISysAddons) {
	localSysAddons = i
}

func SysAddonsConfig() ISysAddonsConfig {
	if localSysAddonsConfig == nil {
		panic("implement not found for interface ISysAddonsConfig, forgot register?")
	}
	return localSysAddonsConfig
}

func RegisterSysAddonsConfig(i ISysAddonsConfig) {
	localSysAddonsConfig = i
}

func SysAttachment() ISysAttachment {
	if localSysAttachment == nil {
		panic("implement not found for interface ISysAttachment, forgot register?")
	}
	return localSysAttachment
}

func RegisterSysAttachment(i ISysAttachment) {
	localSysAttachment = i
}

func SysBlacklist() ISysBlacklist {
	if localSysBlacklist == nil {
		panic("implement not found for interface ISysBlacklist, forgot register?")
	}
	return localSysBlacklist
}

func RegisterSysBlacklist(i ISysBlacklist) {
	localSysBlacklist = i
}

func SysConfig() ISysConfig {
	if localSysConfig == nil {
		panic("implement not found for interface ISysConfig, forgot register?")
	}
	return localSysConfig
}

func RegisterSysConfig(i ISysConfig) {
	localSysConfig = i
}

func SysCron() ISysCron {
	if localSysCron == nil {
		panic("implement not found for interface ISysCron, forgot register?")
	}
	return localSysCron
}

func RegisterSysCron(i ISysCron) {
	localSysCron = i
}

func SysCronGroup() ISysCronGroup {
	if localSysCronGroup == nil {
		panic("implement not found for interface ISysCronGroup, forgot register?")
	}
	return localSysCronGroup
}

func RegisterSysCronGroup(i ISysCronGroup) {
	localSysCronGroup = i
}

func SysCurdDemo() ISysCurdDemo {
	if localSysCurdDemo == nil {
		panic("implement not found for interface ISysCurdDemo, forgot register?")
	}
	return localSysCurdDemo
}

func RegisterSysCurdDemo(i ISysCurdDemo) {
	localSysCurdDemo = i
}

func SysDictData() ISysDictData {
	if localSysDictData == nil {
		panic("implement not found for interface ISysDictData, forgot register?")
	}
	return localSysDictData
}

func RegisterSysDictData(i ISysDictData) {
	localSysDictData = i
}

func SysDictType() ISysDictType {
	if localSysDictType == nil {
		panic("implement not found for interface ISysDictType, forgot register?")
	}
	return localSysDictType
}

func RegisterSysDictType(i ISysDictType) {
	localSysDictType = i
}

func SysEmsLog() ISysEmsLog {
	if localSysEmsLog == nil {
		panic("implement not found for interface ISysEmsLog, forgot register?")
	}
	return localSysEmsLog
}

func RegisterSysEmsLog(i ISysEmsLog) {
	localSysEmsLog = i
}

func SysGenCodes() ISysGenCodes {
	if localSysGenCodes == nil {
		panic("implement not found for interface ISysGenCodes, forgot register?")
	}
	return localSysGenCodes
}

func RegisterSysGenCodes(i ISysGenCodes) {
	localSysGenCodes = i
}

func SysLog() ISysLog {
	if localSysLog == nil {
		panic("implement not found for interface ISysLog, forgot register?")
	}
	return localSysLog
}

func RegisterSysLog(i ISysLog) {
	localSysLog = i
}

func SysLoginLog() ISysLoginLog {
	if localSysLoginLog == nil {
		panic("implement not found for interface ISysLoginLog, forgot register?")
	}
	return localSysLoginLog
}

func RegisterSysLoginLog(i ISysLoginLog) {
	localSysLoginLog = i
}

func SysNormalTreeDemo() ISysNormalTreeDemo {
	if localSysNormalTreeDemo == nil {
		panic("implement not found for interface ISysNormalTreeDemo, forgot register?")
	}
	return localSysNormalTreeDemo
}

func RegisterSysNormalTreeDemo(i ISysNormalTreeDemo) {
	localSysNormalTreeDemo = i
}

func SysOptionTreeDemo() ISysOptionTreeDemo {
	if localSysOptionTreeDemo == nil {
		panic("implement not found for interface ISysOptionTreeDemo, forgot register?")
	}
	return localSysOptionTreeDemo
}

func RegisterSysOptionTreeDemo(i ISysOptionTreeDemo) {
	localSysOptionTreeDemo = i
}

func SysPackage() ISysPackage {
	if localSysPackage == nil {
		panic("implement not found for interface ISysPackage, forgot register?")
	}
	return localSysPackage
}

func RegisterSysPackage(i ISysPackage) {
	localSysPackage = i
}

func SysProvinces() ISysProvinces {
	if localSysProvinces == nil {
		panic("implement not found for interface ISysProvinces, forgot register?")
	}
	return localSysProvinces
}

func RegisterSysProvinces(i ISysProvinces) {
	localSysProvinces = i
}

func SysServeLicense() ISysServeLicense {
	if localSysServeLicense == nil {
		panic("implement not found for interface ISysServeLicense, forgot register?")
	}
	return localSysServeLicense
}

func RegisterSysServeLicense(i ISysServeLicense) {
	localSysServeLicense = i
}

func SysServeLog() ISysServeLog {
	if localSysServeLog == nil {
		panic("implement not found for interface ISysServeLog, forgot register?")
	}
	return localSysServeLog
}

func RegisterSysServeLog(i ISysServeLog) {
	localSysServeLog = i
}

func SysSmsLog() ISysSmsLog {
	if localSysSmsLog == nil {
		panic("implement not found for interface ISysSmsLog, forgot register?")
	}
	return localSysSmsLog
}

func RegisterSysSmsLog(i ISysSmsLog) {
	localSysSmsLog = i
}

func SysTenant() ISysTenant {
	if localSysTenant == nil {
		panic("implement not found for interface ISysTenant, forgot register?")
	}
	return localSysTenant
}

func RegisterSysTenant(i ISysTenant) {
	localSysTenant = i
}

func SysTestCategory() ISysTestCategory {
	if localSysTestCategory == nil {
		panic("implement not found for interface ISysTestCategory, forgot register?")
	}
	return localSysTestCategory
}

func RegisterSysTestCategory(i ISysTestCategory) {
	localSysTestCategory = i
}

// ================================================================================
// 跨模块审批协同注册中心（并发安全）
// ================================================================================

var (
	bizApprovalMu        sync.RWMutex
	localBizApproval     IBizApproval
	bizApprovalCallbacks = map[string]IBizApprovalCallback{}
	bizApprovalModules   = map[string]*sysin.BizApprovalModuleMeta{}
)

// RegisterBizApproval 注册审批协同实现（由审批中心插件在 init/Start 时调用）。
func RegisterBizApproval(i IBizApproval) {
	bizApprovalMu.Lock()
	defer bizApprovalMu.Unlock()
	localBizApproval = i
}

// BizApproval 返回已注册的审批协同实现；未注册时返回 nil（不 panic）。
func BizApproval() IBizApproval {
	bizApprovalMu.RLock()
	defer bizApprovalMu.RUnlock()
	return localBizApproval
}

// HasBizApproval 判断审批协同实现是否已注册。
func HasBizApproval() bool {
	bizApprovalMu.RLock()
	defer bizApprovalMu.RUnlock()
	return localBizApproval != nil
}

// RegisterBizApprovalCallback 按业务类型注册审批事件回调（向后兼容旧注册入口）。
func RegisterBizApprovalCallback(bizType string, cb IBizApprovalCallback) {
	bizType = strings.TrimSpace(bizType)
	if bizType == "" {
		return
	}
	bizApprovalMu.Lock()
	defer bizApprovalMu.Unlock()
	bizApprovalCallbacks[bizType] = cb
}

// RegisterBizApprovalModule 注册外部业务模块的标准审批接入描述与事件回调出口。
// 审批中心设计器、条件分支构造器与详情页将自动发现该模块，实现零硬编码扩展。
func RegisterBizApprovalModule(meta *sysin.BizApprovalModuleMeta, cb IBizApprovalCallback) {
	if meta == nil {
		return
	}
	bizType := strings.TrimSpace(meta.BizType)
	if bizType == "" {
		return
	}
	cloned := cloneBizApprovalModuleMeta(meta)
	cloned.BizType = bizType
	if strings.TrimSpace(cloned.ModuleLabel) == "" {
		cloned.ModuleLabel = bizType
	}
	bizApprovalMu.Lock()
	defer bizApprovalMu.Unlock()
	if cb != nil {
		bizApprovalCallbacks[bizType] = cb
	}
	cloned.HasCallback = bizApprovalCallbacks[bizType] != nil
	bizApprovalModules[bizType] = cloned
}

// GetBizApprovalModule 按 bizType 获取已注册的业务模块元数据（返回只读副本）。
func GetBizApprovalModule(bizType string) *sysin.BizApprovalModuleMeta {
	bizType = strings.TrimSpace(bizType)
	if bizType == "" {
		return nil
	}
	bizApprovalMu.RLock()
	defer bizApprovalMu.RUnlock()
	if meta, ok := bizApprovalModules[bizType]; ok && meta != nil {
		cp := cloneBizApprovalModuleMeta(meta)
		cp.HasCallback = bizApprovalCallbacks[bizType] != nil
		return cp
	}
	if _, ok := bizApprovalCallbacks[bizType]; ok {
		return &sysin.BizApprovalModuleMeta{
			BizType:     bizType,
			ModuleLabel: bizType,
			HasCallback: true,
		}
	}
	return nil
}

// ListBizApprovalModules 返回所有已注册外部业务模块的标准接入元数据（按 bizType 排序）。
func ListBizApprovalModules() []*sysin.BizApprovalModuleMeta {
	bizApprovalMu.RLock()
	defer bizApprovalMu.RUnlock()
	seen := map[string]bool{}
	out := make([]*sysin.BizApprovalModuleMeta, 0, len(bizApprovalModules)+len(bizApprovalCallbacks))
	for bizType, meta := range bizApprovalModules {
		if meta == nil {
			continue
		}
		cp := cloneBizApprovalModuleMeta(meta)
		cp.HasCallback = bizApprovalCallbacks[bizType] != nil
		out = append(out, cp)
		seen[bizType] = true
	}
	for bizType, cb := range bizApprovalCallbacks {
		if seen[bizType] {
			continue
		}
		out = append(out, &sysin.BizApprovalModuleMeta{
			BizType:     bizType,
			ModuleLabel: bizType,
			HasCallback: cb != nil,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].BizType < out[j].BizType })
	return out
}

func cloneBizApprovalModuleMeta(src *sysin.BizApprovalModuleMeta) *sysin.BizApprovalModuleMeta {
	if src == nil {
		return nil
	}
	cp := *src
	if len(src.Fields) > 0 {
		cp.Fields = make([]*sysin.BizApprovalField, 0, len(src.Fields))
		for _, f := range src.Fields {
			if f == nil {
				continue
			}
			fcp := *f
			cp.Fields = append(cp.Fields, &fcp)
		}
	}
	if len(src.Events) > 0 {
		cp.Events = append([]string(nil), src.Events...)
	}
	return &cp
}

// GetBizApprovalCallback 按业务类型获取审批事件回调；未注册返回 nil。
func GetBizApprovalCallback(bizType string) IBizApprovalCallback {
	bizApprovalMu.RLock()
	defer bizApprovalMu.RUnlock()
	return bizApprovalCallbacks[bizType]
}

// ListBizApprovalCallbackTypes 返回已注册的业务回调类型列表。
func ListBizApprovalCallbackTypes() []string {
	bizApprovalMu.RLock()
	defer bizApprovalMu.RUnlock()
	types := make([]string, 0, len(bizApprovalCallbacks))
	for t := range bizApprovalCallbacks {
		types = append(types, t)
	}
	return types
}

// ==================== 受控表单数据源注册中心 ====================

type formDataSourceEntry struct {
	meta     *sysin.FormDataSourceMeta
	resolver sysin.FormDataSourceResolver
}

var (
	formDataSourceMu sync.RWMutex
	formDataSources  = map[string]*formDataSourceEntry{}
)

// RegisterFormDataSource 注册受控表单数据源。任意业务插件可在 init() 调用；
// resolver 强制接收服务端上下文提取的 tenantId，禁止客户端伪造。
func RegisterFormDataSource(meta *sysin.FormDataSourceMeta, resolver sysin.FormDataSourceResolver) {
	if meta == nil || strings.TrimSpace(meta.Key) == "" {
		return
	}
	cp := *meta
	cp.Key = strings.TrimSpace(cp.Key)
	cp.Label = strings.TrimSpace(cp.Label)
	cp.Description = strings.TrimSpace(cp.Description)
	if cp.Label == "" {
		cp.Label = cp.Key
	}
	formDataSourceMu.Lock()
	defer formDataSourceMu.Unlock()
	formDataSources[cp.Key] = &formDataSourceEntry{meta: &cp, resolver: resolver}
}

// UnregisterFormDataSource 注销受控表单数据源（测试清理/插件卸载用）。
func UnregisterFormDataSource(key string) {
	key = strings.TrimSpace(key)
	if key == "" {
		return
	}
	formDataSourceMu.Lock()
	defer formDataSourceMu.Unlock()
	delete(formDataSources, key)
}

// ListFormDataSources 返回所有已注册的受控表单数据源元数据（按 key 排序）。
func ListFormDataSources() []*sysin.FormDataSourceMeta {
	formDataSourceMu.RLock()
	defer formDataSourceMu.RUnlock()
	keys := make([]string, 0, len(formDataSources))
	for k := range formDataSources {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]*sysin.FormDataSourceMeta, 0, len(keys))
	for _, k := range keys {
		entry := formDataSources[k]
		if entry == nil || entry.meta == nil {
			continue
		}
		cp := *entry.meta
		out = append(out, &cp)
	}
	return out
}

// QueryFormDataSource 查询受控表单数据源；tenantId 一律从服务端上下文提取，忽略客户端参数。
func QueryFormDataSource(ctx context.Context, in *sysin.FormDataSourceQueryInp) ([]*sysin.FormDataSourceOption, error) {
	if in == nil || strings.TrimSpace(in.Key) == "" {
		return nil, gerror.New("数据源标识不能为空")
	}
	key := strings.TrimSpace(in.Key)
	formDataSourceMu.RLock()
	entry := formDataSources[key]
	formDataSourceMu.RUnlock()
	if entry == nil {
		return nil, gerror.Newf("表单数据源「%s」未注册", key)
	}
	if entry.resolver == nil {
		return nil, gerror.Newf("表单数据源「%s」未配置解析器", key)
	}
	tenantId := contexts.GetTenantId(ctx)
	if tenantId <= 0 {
		return nil, gerror.New("当前身份缺少租户信息，无法查询表单数据源")
	}
	opts, err := entry.resolver(ctx, tenantId, strings.TrimSpace(in.Keyword), in.Params)
	if err != nil {
		return nil, gerror.Wrap(err, "查询表单数据源失败")
	}
	if opts == nil {
		opts = []*sysin.FormDataSourceOption{}
	}
	return opts, nil
}
