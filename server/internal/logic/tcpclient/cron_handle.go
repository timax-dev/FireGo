// Package tcpclient
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package tcpclient

import (
	"context"

	"hotgo/api/servmsg"
	"hotgo/internal/library/contexts"
	"hotgo/internal/service"
)

// cronCtx 为经 TCP 转发的定时任务操作补齐系统作用域。
//
// 背景：这部分接口在 HTTP 入口（controller/admin/sys/cron.go）已完成平台身份校验，
// 随后经 TCP RPC 转发到定时任务客户端执行。客户端上下文由 gctx.New() 创建，
// 登录身份无法跨进程传递，因此 logic 层的 hgorm.RequirePlatformIdentity
// 会因 contexts.GetUser 返回 nil 而 fail-closed，导致编辑/删除/状态/执行/调度日志全部失败
// （列表/详情/最大排序是直连调用，不受影响）。
//
// 修复方式：在客户端侧显式声明系统作用域，表明「这是已经过入口鉴权的内部调用」。
// 定时任务表是平台级共享表（无 tenant_id），故用 platform 作用域（仅平台数据），
// 不用 all（全租户）——后者会触发跨租户审计且语义过宽。
// SystemScope 只能由服务端代码创建、HTTP 请求无法携带，故不会成为绕过入口鉴权的后门；
// 无身份且未声明作用域的其他调用仍 fail-closed。
func cronCtx(ctx context.Context) context.Context {
	if contexts.HasIdentity(ctx) || contexts.GetSystemScope(ctx) != nil {
		return ctx
	}
	return contexts.WithSystemScope(ctx, contexts.NewPlatformScope("cron:rpc"))
}

// OnCronDelete 删除任务
func (s *sCronClient) OnCronDelete(ctx context.Context, req *servmsg.CronDeleteReq) (res *servmsg.CronDeleteRes, err error) {
	err = service.SysCron().Delete(cronCtx(ctx), req.CronDeleteInp)
	return
}

// OnCronEdit 编辑任务
func (s *sCronClient) OnCronEdit(ctx context.Context, req *servmsg.CronEditReq) (res *servmsg.CronEditRes, err error) {
	err = service.SysCron().Edit(cronCtx(ctx), req.CronEditInp)
	return
}

// OnCronStatus 修改任务状态
func (s *sCronClient) OnCronStatus(ctx context.Context, req *servmsg.CronStatusReq) (res *servmsg.CronStatusRes, err error) {
	err = service.SysCron().Status(cronCtx(ctx), req.CronStatusInp)
	return
}

// OnCronOnlineExec 执行一次任务
func (s *sCronClient) OnCronOnlineExec(ctx context.Context, req *servmsg.CronOnlineExecReq) (res *servmsg.CronOnlineExecRes, err error) {
	err = service.SysCron().OnlineExec(cronCtx(ctx), req.OnlineExecInp)
	return
}

// OnCronDispatchLog 查看调度日志
func (s *sCronClient) OnCronDispatchLog(ctx context.Context, req *servmsg.CronDispatchLogReq) (res *servmsg.CronDispatchLogRes, err error) {
	res = new(servmsg.CronDispatchLogRes)
	res.DispatchLogModel, err = service.SysCron().DispatchLog(cronCtx(ctx), req.DispatchLogInp)
	return
}
