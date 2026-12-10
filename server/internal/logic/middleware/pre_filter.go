// Package middleware
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package middleware

import (
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gconv"
	"hotgo/internal/global"
	"hotgo/internal/library/response"
	"hotgo/utility/validate"
	"reflect"
)

func newRequestInput(inputType reflect.Type) reflect.Value {
	if inputType.Kind() == reflect.Ptr {
		return reflect.New(inputType.Elem())
	}
	return reflect.New(inputType).Elem()
}

// PreFilter 请求输入预处理
// api使用gf规范路由并且XxxReq结构体实现了validate.Filter接口即可
var preFilterRequestRoute = global.GetRequestRoute

func (s *sMiddleware) PreFilter(r *ghttp.Request) {
	router := preFilterRequestRoute(r)
	if router == nil {
		r.Middleware.Next()
		return
	}

	funcInfo := router.Handler.Info

	// 非规范路由不处理
	if funcInfo.Type.NumIn() != 2 {
		r.Middleware.Next()
		return
	}

	inputObject := newRequestInput(funcInfo.Type.In(1))

	// 仅实现 Filter 的规范路由在此解析；其余交给 GoFrame 单次绑定与校验。
	target := inputObject.Interface()
	_, ok := target.(validate.Filter)
	if !ok && inputObject.CanAddr() {
		addrTarget := inputObject.Addr().Interface()
		if _, ok = addrTarget.(validate.Filter); ok {
			target = addrTarget
		}
	}
	if !ok {
		r.Middleware.Next()
		return
	}

	if err := r.Parse(target); err != nil {
		resp := gerror.Code(err)
		response.JsonExit(r, resp.Code(), gerror.Current(err).Error(), resp.Detail())
		return
	}

	if err := validate.PreFilter(r.Context(), target); err != nil {
		resp := gerror.Code(err)
		response.JsonExit(r, resp.Code(), gerror.Current(err).Error(), resp.Detail())
		return
	}

	// 过滤后的参数
	r.SetParamMap(gconv.Map(target))
	r.Middleware.Next()
}
