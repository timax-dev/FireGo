package adminin

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"hotgo/utility/simple"
)

// RegisterInp 账号注册
type RegisterInp struct {
	Username   string `json:"username" v:"required#用户名不能为空" dc:"用户名"`
	Password   string `json:"password" v:"required#密码不能为空" dc:"密码"`
	Mobile     string `json:"mobile" v:"required|phone-loose#手机号不能为空|手机号格式不正确" dc:"手机号"`
	Code       string `json:"code" v:"required#验证码不能为空"  dc:"验证码"`
	InviteCode string `json:"inviteCode" dc:"邀请码"`
}

func (in *RegisterInp) Filter(ctx context.Context) (err error) {
	// 解密密码
	password, err := simple.DecryptText(in.Password)
	if err != nil {
		return err
	}

	if err = g.Validator().Data(password).Rules("password").Messages("密码长度在6~18之间").Run(ctx); err != nil {
		return
	}

	in.Password = password
	return
}

// LoginFailCount 登录失败次数
type LoginFailCount struct {
	Tag           string `json:"tag"`
	Count         int    `json:"count"`
	LastLoginTime int64  `json:"lastLoginTime"`
}

// LoginModel 统一登录响应
//
// P2：多成员账号登录时不下发 Token，而是返回 SelectionToken + Tenants 让前端选择；
// 单成员账号保持原样（Token 直接下发，前端无需感知）。
type LoginModel struct {
	Id       int64  `json:"id"              dc:"用户ID（成员关系ID）"`
	Username string `json:"username"        dc:"用户名"`
	Token    string `json:"token"           dc:"登录token"`
	Expires  int64  `json:"expires"         dc:"登录有效期"`

	// NeedSelect 是否需要选择租户（多成员关系）
	NeedSelect bool `json:"needSelect" dc:"是否需要选择租户"`
	// SelectionToken 选择挑战令牌（未认证，仅可用于 selectTenant），不下发业务 Token
	SelectionToken string `json:"selectionToken" dc:"选择挑战令牌"`
	// Tenants 可选成员关系（只含展示字段）
	Tenants []*TenantCandidate `json:"tenants" dc:"可用成员关系"`
}

// TenantCandidate 登录可选租户（成员关系）展示字段
type TenantCandidate struct {
	MemberId   int64  `json:"memberId"   dc:"成员关系ID"`
	TenantId   int64  `json:"tenantId"   dc:"租户ID"`
	TenantName string `json:"tenantName" dc:"租户名称"`
	TenantCode string `json:"tenantCode" dc:"租户编码"`
	DeptName   string `json:"deptName"   dc:"部门名称"`
	RoleName   string `json:"roleName"   dc:"角色名称"`
	IsPlatform bool   `json:"isPlatform" dc:"是否平台成员"`
}

// SelectTenantInp 登录阶段选择租户
type SelectTenantInp struct {
	SelectionToken string `json:"selectionToken" v:"required#选择令牌不能为空" dc:"选择挑战令牌"`
	MemberId       int64  `json:"memberId"       v:"required#成员关系不能为空" dc:"目标成员关系ID"`
}

// MyTenantsInp 我的租户（当前账号可用成员关系）
type MyTenantsInp struct {
	// 无入参；从上下文账号识别
}

// SwitchTenantInp 会话内切换租户
type SwitchTenantInp struct {
	MemberId int64 `json:"memberId" v:"required#成员关系不能为空" dc:"目标成员关系ID"`
}

// SwitchTenantModel 切换结果
type SwitchTenantModel struct {
	SwitchStatus     string `json:"switchStatus"     dc:"switched|rejected|unknown"`
	OldSessionStatus string `json:"oldSessionStatus" dc:"active|revoked|unknown"`
	Token            string `json:"token"            dc:"新token（成功时）"`
	Expires          int64  `json:"expires"          dc:"新token有效期"`
}

// HandoffLoginInp 兑换平台签发的一次性租户跳转票据。
type HandoffLoginInp struct {
	Ticket string `json:"ticket" v:"required|regex:^[0-9a-f]{64}$#票据不能为空|票据格式不正确" dc:"一次性跳转票据"`
}

// HandoffLoginModel 代理登录响应，包含标准 Token 与可展示的审计身份。
type HandoffLoginModel struct {
	LoginModel
	ImpersonatedBy   int64  `json:"impersonatedBy" dc:"平台操作者成员ID"`
	ImpersonatorName string `json:"impersonatorName" dc:"平台操作者账号名"`
	ImpersonateMode  string `json:"impersonateMode" dc:"代理模式"`
	TenantName       string `json:"tenantName" dc:"目标租户名称"`
}

// AccountLoginInp 账号登录
type AccountLoginInp struct {
	Username string `json:"username" v:"required#用户名不能为空" dc:"用户名"`
	Password string `json:"password" v:"required#密码不能为空" dc:"密码"`
	Cid      string `json:"cid"  dc:"验证码ID"`
	Code     string `json:"code" dc:"验证码"`
	IsLock   bool   `json:"isLock"  dc:"是否为锁屏状态"`
}

// MobileLoginInp 手机号登录
type MobileLoginInp struct {
	Mobile string `json:"mobile" v:"required|phone-loose#手机号不能为空|手机号格式不正确" dc:"手机号"`
	Code   string `json:"code" v:"required#验证码不能为空"  dc:"验证码"`
}

// MemberLoginPermissions 登录用户角色信息
type MemberLoginPermissions []string

// MemberLoginStatInp 用户登录统计
type MemberLoginStatInp struct {
	MemberId int64
}

type MemberLoginStatModel struct {
	LoginCount  int         `json:"loginCount"  dc:"登录次数"`
	LastLoginAt *gtime.Time `json:"lastLoginAt" dc:"最后登录时间"`
	LastLoginIp string      `json:"lastLoginIp" dc:"最后登录IP"`
}
