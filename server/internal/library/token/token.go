// Package token
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package token

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/golang-jwt/jwt/v5"
	"hotgo/internal/consts"
	"hotgo/internal/library/cache"
	"hotgo/internal/library/hgrds/lock"
	"hotgo/internal/model"
	"hotgo/utility/simple"
	"time"
)

type Claims struct {
	*model.Identity
	jwt.RegisteredClaims
}

// 会话状态（P2）：新 Token 先写 pending（不可认证），撤销旧 Token 后再激活为 active。
const (
	SessionPending = "pending" // 已写入但不可通过认证
	SessionActive  = "active"  // 可通过认证
	SessionRevoked = "revoked" // 已撤销
)

type Token struct {
	ExpireAt     int64  `json:"exp"` // token过期时间
	RefreshAt    int64  `json:"ra"`  // 刷新时间
	RefreshCount int64  `json:"rc"`  // 刷新次数
	Status       string `json:"st"`  // 会话状态：pending/active/revoked
	AccountId    int64  `json:"aid"` // 账号ID（单端绑定维度）
	MemberId     int64  `json:"mid"` // 成员关系ID
	AuthVersion  int64  `json:"av"`  // 签发时的账号认证版本
	MemberVer    int64  `json:"mv"`  // 签发时的成员会话版本
}

var (
	config          *model.TokenConfig
	errorLogin      = gerror.New("登录身份已失效，请重新登录！")
	errorMultiLogin = gerror.New("账号已在其他地方登录，如非本人操作请及时修改登录密码！")
)

func SetConfig(c *model.TokenConfig) {
	config = c
}

func GetConfig() *model.TokenConfig {
	return config
}

// Login 登录：签发正式 Token（直接 active）。
//
// P2：单端绑定键按 AccountId（账号维度），多端模式不读写绑定键。
// 版本字段写入缓存与 Claims，供每请求校验。
func Login(ctx context.Context, user *model.Identity) (string, int64, error) {
	return issue(ctx, user, SessionActive, true)
}

// LoginHandoff 签发平台管理员进入租户的独立会话，不占用客户单端登录绑定。
func LoginHandoff(ctx context.Context, user *model.Identity) (string, int64, error) {
	if user == nil || user.ImpersonatedBy <= 0 {
		return "", 0, gerror.New("代理登录必须指定平台操作者")
	}
	return issue(ctx, user, SessionActive, false)
}

// loginPending 在账号级锁内签发 pending Token，供切换/选择时先写不可用状态再激活。
func loginPendingLocked(ctx context.Context, user *model.Identity) (header string, tokenKey string, err error) {
	var expires int64
	header, expires, err = issue(ctx, user, SessionPending, false)
	_ = expires
	if err != nil {
		return "", "", err
	}
	return header, GetTokenKey(user.App, GetAuthKey(header)), nil
}

// issue 内部签发实现。bind=true 时写单端绑定键（MultiLogin=false 才生效）。
func issue(ctx context.Context, user *model.Identity, status string, bind bool) (string, int64, error) {
	claims := Claims{user, jwt.RegisteredClaims{}}

	header, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(config.SecretKey))
	if err != nil {
		return "", 0, err
	}

	var (
		now = gtime.Now()
		// 认证key
		authKey = GetAuthKey(header)
		// 登录token
		tokenKey = GetTokenKey(user.App, authKey)
		// 有效时长
		duration = time.Second * gconv.Duration(config.Expires)
	)

	tk := &Token{
		ExpireAt:     now.Unix() + config.Expires,
		RefreshAt:    now.Unix(),
		RefreshCount: 0,
		Status:       status,
		AccountId:    bindSubject(user),
		MemberId:     user.Id,
		AuthVersion:  user.AuthVersion,
		MemberVer:    user.MemberVersion,
	}

	if err = cache.Instance().Set(ctx, tokenKey, tk, duration); err != nil {
		return "", 0, err
	}

	// 单端登录才写绑定键
	if bind && !config.MultiLogin {
		bindKey := GetBindKey(user.App, bindSubject(user))
		if err = cache.Instance().Set(ctx, bindKey, tokenKey, duration); err != nil {
			// 清理已写入的 token，避免形成半可用会话
			_, _ = cache.Instance().Remove(ctx, tokenKey)
			return "", 0, err
		}
	}
	return header, config.Expires, nil
}

// Activate 将 pending Token 激活为 active（P2 切换/选择提交点后调用）。
func Activate(ctx context.Context, tokenKey string) error {
	val, err := cache.Instance().Get(ctx, tokenKey)
	if err != nil {
		return err
	}
	if val.IsEmpty() {
		return errorLogin
	}
	var tk *Token
	if err = val.Scan(&tk); err != nil || tk == nil {
		return errorLogin
	}
	tk.Status = SessionActive
	return cache.Instance().Set(ctx, tokenKey, tk, time.Second*gconv.Duration(config.Expires))
}

// Logout 注销登录
func Logout(r *ghttp.Request) (err error) {
	var (
		ctx    = r.Context()
		header = GetAuthorization(r)
	)

	if header == "" {
		err = errorLogin
		return
	}

	claims, err := parseToken(ctx, header)
	if err != nil {
		g.Log().Debugf(ctx, "logout parseToken err:%+v", err)
		err = errorLogin
		return
	}

	var (
		// 认证key。登录时按用户 App 写入，登出必须用同一标识
		authKey  = GetAuthKey(header)
		tokenKey = GetTokenKey(claims.App, authKey)
		bindKey  = GetBindKey(claims.App, bindSubject(claims.Identity))
	)

	// 删除token
	if _, err = cache.Instance().Remove(ctx, tokenKey); err != nil {
		return
	}

	// 单端模式：仅当绑定键仍指向本次 tokenKey 时才删除，避免旧会话删掉新会话绑定
	if !config.MultiLogin {
		v, gerr := cache.Instance().Get(ctx, bindKey)
		if gerr == nil && !v.IsEmpty() && v.String() == tokenKey {
			if _, err = cache.Instance().Remove(ctx, bindKey); err != nil {
				return
			}
		}
	}
	return
}

// ParseLoginUser 解析登录用户信息
func ParseLoginUser(r *ghttp.Request) (user *model.Identity, err error) {
	claims, tk, tokenKey, err := parseLoginUser(r)
	if err != nil {
		return nil, err
	}

	var (
		ctx     = r.Context()
		now     = gtime.Now()
		bindKey = GetBindKey(claims.App, bindSubject(claims.Identity))
	)

	// 自动刷新token有效期
	refreshToken := func() {
		// 未开启自动刷新
		if !config.AutoRefresh {
			return
		}

		// 刷新次数已达上限
		if config.MaxRefreshTimes != -1 && tk.RefreshCount >= config.MaxRefreshTimes {
			return
		}

		// 未达到刷新间隔
		if gtime.New(tk.RefreshAt).Unix()+config.RefreshInterval > now.Unix() {
			return
		}

		// P2：仅在账号级锁内确认 Token 仍为 active、版本未变后续期，避免把已撤销/已替换 Token 写活。
		// 使用 lock.Try（按方言选锁），拿不到锁则本轮不续期，下次请求再试。
		acct := bindSubject(claims.Identity)
		release, ok := lock.Try(ctx, fmt.Sprintf("hotgo:token:%v:%v", claims.App, acct))
		if !ok {
			g.Log().Debugf(ctx, "token 续期未取得锁，跳过本轮")
			return
		}
		defer release()

		cur, gerr := cache.Instance().Get(ctx, tokenKey)
		if gerr != nil || cur.IsEmpty() {
			return
		}
		var latest *Token
		if serr := cur.Scan(&latest); serr != nil || latest == nil {
			return
		}
		if latest.Status != SessionActive {
			return
		}
		if latest.AuthVersion != tk.AuthVersion || latest.MemberVer != tk.MemberVer {
			return
		}
		latest.ExpireAt = now.Unix() + config.Expires
		latest.RefreshAt = now.Unix()
		latest.RefreshCount += 1
		duration := time.Second * gconv.Duration(config.Expires)
		if setErr := cache.Instance().Set(ctx, tokenKey, latest, duration); setErr != nil {
			g.Log().Warningf(ctx, "token 续期失败 err:%+v", setErr)
			return
		}
		if !config.MultiLogin && claims.Identity.ImpersonatedBy <= 0 {
			if setErr := cache.Instance().Set(ctx, bindKey, tokenKey, duration); setErr != nil {
				g.Log().Warningf(ctx, "token 续期失败 err:%+v", setErr)
			}
		}
	}

	simple.SafeGoDetached(ctx, func(ctx context.Context) {
		refreshToken()
	})

	user = claims.Identity
	return
}

// PeekLoginUser 解析登录用户信息但不续期；解锁校验不能顺带续期，单端登录下会与新签的 token 竞争
func PeekLoginUser(r *ghttp.Request) (*model.Identity, error) {
	claims, _, _, err := parseLoginUser(r)
	if err != nil {
		return nil, err
	}
	return claims.Identity, nil
}

// GetSessionToken 读取当前请求 Token 的会话状态（供 WebSocket 逐消息校验，P2-05）。
// 返回 (状态, 是否有效)。无效/不存在返回 (revoked, false) 或 (unknown, false)。
func GetSessionToken(ctx context.Context, app string, identity *model.Identity, header string) (status string, ok bool) {
	if header == "" {
		return "unknown", false
	}
	claims, err := parseToken(ctx, header)
	if err != nil {
		return "unknown", false
	}
	tokenKey := GetTokenKey(claims.App, GetAuthKey(header))
	val, err := cache.Instance().Get(ctx, tokenKey)
	if err != nil || val.IsEmpty() {
		return SessionRevoked, false
	}
	var tk *Token
	if err = val.Scan(&tk); err != nil || tk == nil {
		return "unknown", false
	}
	if tk.Status != SessionActive || tk.ExpireAt < gtime.Now().Unix() {
		return SessionRevoked, false
	}
	return SessionActive, true
}

func parseLoginUser(r *ghttp.Request) (claims *Claims, tk *Token, tokenKey string, err error) {
	var (
		ctx    = r.Context()
		header = GetAuthorization(r)
	)

	if header == "" {
		err = errorLogin
		return
	}

	claims, err = parseToken(ctx, header)
	if err != nil {
		g.Log().Debugf(ctx, "parseToken err:%+v", err)
		err = errorLogin
		return
	}

	var (
		// 认证key
		authKey = GetAuthKey(header)
		// 身份绑定（P2 起按账号维度）
		bindKey = GetBindKey(claims.App, bindSubject(claims.Identity))
	)
	tokenKey = GetTokenKey(claims.App, authKey)

	// 检查token是否存在
	tkVal, err := cache.Instance().Get(ctx, tokenKey)
	if err != nil {
		g.Log().Debugf(ctx, "get tokenKey err:%+v", err)
		err = errorLogin
		return
	}

	if tkVal.IsEmpty() {
		g.Log().Debug(ctx, "token isEmpty")
		err = errorLogin
		return
	}

	if err = tkVal.Scan(&tk); err != nil {
		g.Log().Debugf(ctx, "token scan err:%+v", err)
		err = errorLogin
		return
	}

	if tk == nil {
		g.Log().Debugf(ctx, "token = nil")
		err = errorLogin
		return
	}

	if tk.ExpireAt < gtime.Now().Unix() {
		g.Log().Debugf(ctx, "token expired.")
		err = errorLogin
		return
	}

	// P2：pending Token 不可通过认证（切换/选择的中间态）
	if tk.Status != "" && tk.Status != SessionActive {
		g.Log().Debugf(ctx, "token not active, status:%v", tk.Status)
		err = errorLogin
		return
	}

	// 版本一致性：Token 记录的版本必须与 Claims（登录时快照）一致。
	// 数据库当前版本由 BindUserContext 每请求比对，二者共同保证版本变更后旧会话失效。
	if tk.AuthVersion != claims.AuthVersion || tk.MemberVer != claims.MemberVersion {
		g.Log().Debugf(ctx, "token version mismatch")
		err = errorLogin
		return
	}

	// 代理会话不复用客户绑定键，其余会话仍保持单端互踢语义。
	if !config.MultiLogin && claims.Identity.ImpersonatedBy <= 0 {
		origin, err := cache.Instance().Get(ctx, bindKey)
		if err != nil {
			g.Log().Debugf(ctx, "bindKey get err:%+v", err)
			return nil, nil, "", errorLogin
		}

		if origin == nil || origin.IsEmpty() {
			g.Log().Debug(ctx, "bindKey isEmpty")
			return nil, nil, "", errorLogin
		}

		if tokenKey != origin.String() {
			g.Log().Debugf(ctx, "bindKey offsite login tokenKey:%v, origin:%v", tokenKey, origin.String())
			return nil, nil, "", errorMultiLogin
		}
	}
	return
}

// bindSubject 单端绑定维度：优先账号ID，回退成员ID（member 模式兼容）。
func bindSubject(user *model.Identity) int64 {
	if user == nil {
		return 0
	}
	if user.AccountId > 0 {
		return user.AccountId
	}
	return user.Id
}

// parseToken 解析jwt令牌
func parseToken(ctx context.Context, header string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(header, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.SecretKey), nil
	})

	if err != nil {
		g.Log().Debugf(ctx, "parseToken err:%+v", err)
		return nil, err
	}

	if !token.Valid {
		return nil, errorLogin
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, errorLogin
	}
	return claims, nil
}

// GetAuthorization 获取authorization
func GetAuthorization(r *ghttp.Request) string {
	// 默认从请求头获取
	var authorization = r.Header.Get("Authorization")

	// 如果请求头不存在则从get参数获取
	if authorization == "" {
		return r.Get("authorization").String()
	}
	return gstr.Replace(authorization, "Bearer ", "")
}

// GetAuthKey 认证key
func GetAuthKey(token string) string {
	return gmd5.MustEncryptString("hotgo" + token)
}

// GetTokenKey 令牌缓存key
func GetTokenKey(appName, authKey string) string {
	return fmt.Sprintf("%v:%v:%v", consts.CacheToken, appName, authKey)
}

// GetBindKey 令牌身份绑定key（P2 起按 AccountId 维度）
func GetBindKey(appName string, subject int64) string {
	return fmt.Sprintf("%v:%v:%v", consts.CacheTokenBind, appName, subject)
}

// IssuePending 在账号级锁外签发 pending Token（内部用），返回 header 与 tokenKey。
func IssuePending(ctx context.Context, user *model.Identity) (header string, tokenKey string, err error) {
	return loginPendingLocked(ctx, user)
}

// AccountLock 获取账号级分布式锁（P2：所有 Token 状态写路径按 AccountId 串行化）。
func AccountLock(app string, accountId int64) *lock.Lock {
	return lock.Mutex(fmt.Sprintf("hotgo:token:%v:%v", app, accountId))
}
