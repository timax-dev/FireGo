// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sys

import (
	"context"
	"fmt"
	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/global"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/dict"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/library/hgorm/hook"
	"hotgo/internal/library/location"
	"hotgo/internal/library/queue"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	"hotgo/utility/excel"
	"hotgo/utility/simple"
	"hotgo/utility/validate"
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/gmode"
)

type sSysLog struct{}

func NewSysLog() *sSysLog {
	return &sSysLog{}
}

func init() {
	service.RegisterSysLog(NewSysLog())
}

// Model 请求日志Orm模型
func (s *sSysLog) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	// P0-03：平台超管需跨租户运维查看（部门/成员/日志/附件/订单等），
	// 默认声明跨租户读取；平台普通成员仍收敛到 tenant_id=0，租户身份不受影响。
	if len(option) == 0 {
		option = append(option, handler.PlatformOpsOption())
	}
	return handler.Model(dao.SysLog.Ctx(ctx), option...)
}

// Export 导出
func (s *sSysLog) Export(ctx context.Context, in *sysin.LogListInp) (err error) {
	//  导出格式
	type exportImage struct {
		Id         int64       `json:"id"           description:""`
		AppId      string      `json:"app_id"       description:"应用id"`
		Method     string      `json:"method"       description:"提交类型"`
		Module     string      `json:"module"       description:"模块"`
		Url        string      `json:"url"          description:"提交url"`
		Ip         string      `json:"ip"           description:"ip地址"`
		ErrorCode  int         `json:"error_code"   description:"报错code"`
		ErrorMsg   string      `json:"error_msg"    description:"报错信息"`
		ReqId      string      `json:"req_id"       description:"对外id"`
		TakeUpTime int64       `json:"take_up_time" description:"请求耗时"`
		CreatedAt  *gtime.Time `json:"created_at"   description:"创建时间"`
		MemberName string      `json:"memberName"`
		Region     string      `json:"region"`
	}

	var (
		titleList  = []string{"ID", "应用", "提交类型", "模块", "提交url", "ip地址", "报错code", "报错信息", "对外id", "请求耗时", "创建时间", "用户", "访问地"}
		fileName   = "访问日志导出-" + gctx.CtxId(ctx)
		sheetName  = simple.AppName(ctx)
		exportList []exportImage
		row        exportImage
	)

	list, _, err := s.List(ctx, in)
	if err != nil {
		return err
	}

	// 格式化格式
	for i := 0; i < len(list); i++ {
		row.Id = list[i].Id
		row.AppId = list[i].AppId
		row.Module = list[i].Module
		row.Method = list[i].Method
		row.Url = list[i].Url
		row.Ip = list[i].Ip
		row.ReqId = list[i].ReqId
		row.ErrorCode = list[i].ErrorCode
		row.ErrorMsg = list[i].ErrorMsg
		row.TakeUpTime = list[i].TakeUpTime
		row.CreatedAt = list[i].CreatedAt
		row.MemberName = list[i].MemberName
		row.Region = list[i].Region
		exportList = append(exportList, row)
	}

	err = excel.ExportByStructs(ctx, titleList, exportList, fileName, sheetName)
	return
}

// RealWrite 真实写入
//
// 这里刻意不走统一入口：日志归属已由 AnalysisLog 固化在实体中，
// 队列消费者落库时没有请求身份，若经写入钩子反而会把归属改写成平台。
// 读取侧（列表/详情/导出）仍统一走 s.Model，按租户隔离。
func (s *sSysLog) RealWrite(ctx context.Context, log entity.SysLog) (err error) {
	_, err = dao.SysLog.Ctx(ctx).FieldsEx(dao.SysLog.Columns().Id).Data(log).Unscoped().OmitEmptyData().Insert()
	return
}

// AutoLog 根据配置自动记录请求日志
func (s *sSysLog) AutoLog(ctx context.Context) error {
	return g.Try(ctx, func(ctx context.Context) {
		var err error
		defer func() {
			if err != nil {
				g.Log().Error(ctx, "autoLog err:%+v", err)
			}
		}()

		config, err := service.SysConfig().GetLoadLog(ctx)
		if err != nil {
			return
		}

		if config == nil || !config.Switch {
			return
		}

		data := s.AnalysisLog(ctx)
		if ok := validate.InSliceExistStr(config.Module, data.Module); !ok {
			return
		}

		if ok := validate.InSliceExistStr(config.SkipCode, gconv.String(data.ErrorCode)); ok {
			return
		}

		if config.Queue {
			err = queue.Push(consts.QueueLogTopic, data)
			return
		}

		err = s.RealWrite(ctx, data)
	})
}

var sensitiveLogHeaders = map[string]struct{}{
	"authorization":       {},
	"proxy-authorization": {},
	"cookie":              {},
	"set-cookie":          {},
	"x-token":             {},
	"x-api-key":           {},
}

func sanitizeLogHeaders(headers http.Header) *gjson.Json {
	copied := headers.Clone()
	for key := range copied {
		if _, ok := sensitiveLogHeaders[strings.ToLower(key)]; ok {
			copied[key] = []string{"******"}
		}
	}
	return gjson.New(copied)
}

var sensitiveLogFields = []string{"password", "passwd", "pass", "secret", "token", "ticket", "privatekey", "private_key"}

func sanitizeLogPostData(postData *gjson.Json) *gjson.Json {
	if postData == nil || postData.IsNil() || len(postData.Map()) == 0 {
		return gjson.New(consts.NilJsonToString)
	}
	return gjson.New(sanitizeLogValue(postData.Interface()))
}

func sanitizeLogValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		result := make(map[string]any, len(typed))
		for key, item := range typed {
			lowerKey := strings.ToLower(key)
			sensitive := false
			for _, word := range sensitiveLogFields {
				if strings.Contains(lowerKey, word) {
					sensitive = true
					break
				}
			}
			if sensitive {
				result[key] = "******"
			} else {
				result[key] = sanitizeLogValue(item)
			}
		}
		return result
	case []any:
		result := make([]any, len(typed))
		for i, item := range typed {
			result[i] = sanitizeLogValue(item)
		}
		return result
	default:
		return value
	}
}

// AnalysisLog 解析日志数据
func (s *sSysLog) AnalysisLog(ctx context.Context) entity.SysLog {
	var (
		mctx       = contexts.Get(ctx)
		response   = mctx.Response
		user       = mctx.User
		request    = ghttp.RequestFromCtx(ctx)
		module     = mctx.Module
		clientIp   = location.GetClientIp(request)
		postData   = gjson.New(consts.NilJsonToString)
		getData    = gjson.New(request.URL.Query())
		headerData = gjson.New(consts.NilJsonToString)
		errorData  = gjson.New(consts.NilJsonToString)
		data       entity.SysLog
		memberId   int64
		errorCode  int
		errorMsg   string
		traceID    string
		timestamp  int64
		appId      string
		takeUpTime int64
	)

	// 响应数据
	if response != nil {
		errorCode = response.Code
		errorMsg = response.Message
		traceID = response.TraceID
		timestamp = response.Timestamp
		if len(gconv.String(response.Error)) > 0 {
			errorData = gjson.New(response.Error)
		}
	}

	if timestamp == 0 {
		timestamp = gtime.Timestamp()
	}

	// 请求头使用无副作用副本，避免活跃令牌与 Cookie 落库。
	headerData = sanitizeLogHeaders(request.Header)

	// post参数
	if body, ok := mctx.Data["request.body"].(*gjson.Json); ok {
		postData = gjson.New(body.Interface())
	}

	// post表单
	postForm := gjson.New(gconv.String(request.PostForm)).Map()
	if len(postForm) > 0 {
		for k, v := range postForm {
			postData.MustSet(k, v)
		}
	}

	postData = sanitizeLogPostData(postData)

	// 当前登录用户
	if user != nil {
		memberId = user.Id
		appId = user.App
	}

	// 多租户 P3：归属在此处固化进日志实体，而不是依赖写入时的上下文。
	// 开启队列后日志由消费者落库，消费上下文没有请求身份，
	// 若靠写入钩子补归属会全部落成平台，导致租户查不到自己的操作日志。
	tenantId, merchantId := int64(0), int64(0)
	if user != nil {
		tenantId = user.TenantId
		if user.DeptType == consts.DeptTypeMerchant {
			merchantId = user.DeptId
		}
	}

	// G-08 跨租户审计：tenant_id 保持真实身份不变，另记代管目标。
	// 平台超管代管租户8时，操作日志若只有 tenant_id=0，就看不出动的是哪个租户的数据，
	// 跨租户操作实际不可回溯。view_tenant_id 补上这一维度：
	// 跨租户操作 = tenant_id=0 AND view_tenant_id>0。
	// 这些行 tenant_id 仍为 0，租户用户按自身租户过滤天然看不到，审计仅平台可见。
	// 判定复用 contexts.IsImpersonating（真实平台身份 + company），与 ApplyViewTenant
	// 同口径，避免身份未知或租户身份被伪造出代管字段。
	viewTenantId := int64(0)
	if contexts.IsImpersonating(ctx) {
		viewTenantId = contexts.GetViewTenantId(ctx)
	}

	ipData, err := location.GetLocation(ctx, clientIp)
	if err != nil {
		g.Log().Debugf(ctx, "location.GetLocation clientIp:%v, err:%+v", clientIp, err)
	}

	if ipData == nil {
		ipData = new(location.IpLocationData)
	}

	// 请求耗时
	if tt, ok := mctx.Data["request.takeUpTime"].(int64); ok {
		takeUpTime = tt
	}

	// 代理审计字段由服务端身份覆盖，客户端伪造的同名请求头不会进入可信审计口径。
	if user != nil && user.ImpersonatedBy > 0 {
		headerData.MustSet("X-Impersonated-By", user.ImpersonatedBy)
		headerData.MustSet("X-Impersonator-Name", user.ImpersonatorName)
		headerData.MustSet("X-Impersonate-Mode", user.ImpersonateMode)
	}

	headerData.MustAppend("Enter-Time", request.EnterTime.String())

	data = entity.SysLog{
		AppId:        appId,
		TenantId:     tenantId,
		ViewTenantId: viewTenantId,
		MerchantId:   merchantId,
		MemberId:     memberId,
		Method:       request.Method,
		Module:       module,
		Url:          request.URL.Path,
		GetData:      getData,
		PostData:     postData,
		HeaderData:   s.SimplifyHeaderParams(headerData),
		Ip:           clientIp,
		ProvinceId:   ipData.ProvinceCode,
		CityId:       ipData.CityCode,
		ErrorCode:    errorCode,
		ErrorMsg:     errorMsg,
		ErrorData:    errorData,
		ReqId:        traceID,
		Timestamp:    timestamp,
		UserAgent:    request.Header.Get("User-Agent"),
		Status:       consts.StatusEnabled,
		TakeUpTime:   takeUpTime,
		UpdatedAt:    gtime.Now(),
		CreatedAt:    request.EnterTime,
	}
	return data
}

// SimplifyHeaderParams 过滤掉请求头中的大参数
func (s *sSysLog) SimplifyHeaderParams(data *gjson.Json) *gjson.Json {
	if data == nil || data.IsNil() {
		return data
	}
	if len(data.Get("Accept").String()) > 128 {
		data.MustRemove("Accept")
	}
	data.MustRemove("Authorization")
	data.MustRemove("authorization")
	data.MustRemove("Cookie")
	data.MustRemove("cookie")
	return data
}

// View 获取指定请求日志信息
func (s *sSysLog) View(ctx context.Context, in *sysin.LogViewInp) (res *sysin.LogViewModel, err error) {
	mod := s.Model(ctx)
	// 注意：不得在此切换为裸 dao（会丢失租户过滤，导致租户凭 id 读到他租户日志）。
	// 查询范围始终保持 s.Model(ctx) 的隔离边界。

	if err = mod.Hook(hook.CityLabel).WherePri(in.Id).Scan(&res); err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return
	}

	if res == nil {
		return
	}

	routes := global.LoadHTTPRoutes(ghttp.RequestFromCtx(ctx))
	key := global.GenRouteKey(res.Method, res.Url)
	route, ok := routes[key]
	if ok {
		res.Tags = route.Tags
		res.Summary = route.Summary
		res.Description = route.Description
	}

	if simple.IsDemo(ctx) {
		res.HeaderData = gjson.New(`{
		   "none": [
		       "` + consts.DemoTips + `"
		   ]
		}`)
	}
	if contexts.GetRoleKey(ctx) != consts.SuperRoleKey && res.HeaderData != nil {
		res.HeaderData.MustRemove("Authorization")
		res.HeaderData.MustRemove("authorization")
		res.HeaderData.MustRemove("Cookie")
		res.HeaderData.MustRemove("cookie")
	}
	return
}

// Delete 删除请求日志
func (s *sSysLog) Delete(ctx context.Context, in *sysin.LogDeleteInp) (err error) {
	n, err := s.Model(ctx).WherePri(in.Id).Delete()
	if err != nil {
		return err
	}
	return hgorm.AssertAffected(n, "日志不存在或无权操作")
}

// List 请求日志列表
func (s *sSysLog) List(ctx context.Context, in *sysin.LogListInp) (list []*sysin.LogListModel, totalCount int, err error) {
	mod := s.Model(ctx).FieldsEx("get_data", "header_data", "post_data")

	// 访问路径
	if in.Url != "" {
		mod = mod.WhereLike("url", "%"+in.Url+"%")
	}

	// 模块
	if in.Module != "" {
		mod = mod.Where("module", in.Module)
	}

	// 链路ID
	if in.ReqId != "" {
		mod = mod.Where("req_id", in.ReqId)
	}

	// 请求方式
	if in.Method != "" {
		mod = mod.Where("method", in.Method)
	}

	// 用户
	if in.MemberId > 0 {
		mod = mod.Where("member_id", in.MemberId)
	}

	// G-08 跨租户审计筛选。
	// 无需额外鉴权：跨租户行的 tenant_id 恒为 0（平台），租户用户的 s.Model
	// 已按自身租户过滤，天然取不到这些行，故这两个条件对租户是空操作。
	if in.ViewTenantId > 0 {
		mod = mod.Where("view_tenant_id", in.ViewTenantId)
	}
	if in.CrossTenantOnly {
		mod = mod.Where("view_tenant_id > 0")
	}

	// 操作人筛选
	if len(in.ComplexMemberId) == 2 && len(in.ComplexMemberId[0]) > 0 {
		memberIds, err := service.AdminMember().GetComplexMemberIds(ctx, in.ComplexMemberId[0], in.ComplexMemberId[1])
		if err != nil {
			return nil, 0, err
		}
		if len(memberIds) == 0 {
			return nil, 0, nil
		}
		mod = mod.WhereIn("member_id", memberIds)
	}

	// 访问IP
	if in.Ip != "" {
		mod = mod.Where("ip", in.Ip)
	}

	// 日期范围
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween("created_at", gtime.New(in.CreatedAt[0]), gtime.New(in.CreatedAt[1]))
	}

	// 状态码
	if in.ErrorCode != "" {
		mod = mod.Where("error_code", in.ErrorCode)
	}

	// 请求耗时
	if dict.HasOptionKey(consts.HTTPHandlerTimeOptions, in.TakeUpTime) {
		mod = mod.Where(gdb.Raw(fmt.Sprintf("(`take_up_time` %v)", in.TakeUpTime)))
	}

	// 非生产环境，允许关键词查询日志
	// 生成环境使用需谨慎，日志量大易产生慢日志
	if !gmode.IsProduct() && in.Keyword != "" {
		filterColumns := map[string]string{
			"get_data":    "LIKE",
			"post_data":   "LIKE",
			"header_data": "LIKE",
			"error_data":  "LIKE",
			"error_msg":   "LIKE",
		}
		mod = hgorm.FilterKeywordsWithOr(mod, filterColumns, in.Keyword)
	}

	totalCount, err = mod.Count()
	if err != nil || totalCount == 0 {
		return
	}

	if err = mod.Page(in.Page, in.PerPage).Hook(hook.CityLabel).Order("id desc").Scan(&list); err != nil {
		return
	}

	routes := global.LoadHTTPRoutes(ghttp.RequestFromCtx(ctx))
	for _, v := range list {
		if v.AppId == consts.AppAdmin {
			// 经统一入口读取：裸 dao 会跨租户取到其他租户成员姓名
			// （平台超管跨租户看日志时尤其明显）。读不到就留空，不阻断列表。
			memberName, e := handler.Model(dao.AdminMember.Ctx(ctx)).
				Fields(dao.AdminMember.Columns().RealName).WherePri(v.MemberId).Value()
			if e != nil {
				g.Log().Debugf(ctx, "日志列表补成员姓名失败 memberId:%v err:%+v", v.MemberId, e)
			}
			v.MemberName = memberName.String()
		}

		if v.MemberName == "" {
			v.MemberName = "游客"
		}

		// 截取请求url路径
		if gstr.Contains(v.Url, "?") {
			v.Url = gstr.StrTillEx(v.Url, "?")
		}

		key := global.GenRouteKey(v.Method, v.Url)
		route, ok := routes[key]
		if ok {
			v.Tags = route.Tags
			v.Summary = route.Summary
			v.Description = route.Description
		}

		if simple.IsDemo(ctx) {
			v.HeaderData = gjson.New(`{
			   "none": [
			       "` + consts.DemoTips + `"
			   ]
			}`)
		}
	}
	return
}
