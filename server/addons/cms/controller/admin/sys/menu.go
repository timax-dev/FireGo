package sys

import (
	"context"

	"hotgo/addons/cms/api/admin/menu"
	"hotgo/addons/cms/model/input/sysin"
	"hotgo/addons/cms/service"
)

var Menu = cMenu{}

type cMenu struct{}

func (c *cMenu) Tree(ctx context.Context, req *menu.TreeReq) (res *menu.TreeRes, err error) {
	list, err := service.SysMenu().Tree(ctx, &req.MenuTreeInp)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.MenuItemModel{}
	}
	res = new(menu.TreeRes)
	res.List = list
	return
}

func (c *cMenu) List(ctx context.Context, req *menu.ListReq) (res *menu.ListRes, err error) {
	list, err := service.SysMenu().Tree(ctx, &req.MenuTreeInp)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.MenuItemModel{}
	}
	res = new(menu.ListRes)
	res.List = list
	res.PageRes.Pack(req, len(list))
	return
}

func (c *cMenu) View(ctx context.Context, req *menu.ViewReq) (res *menu.ViewRes, err error) {
	data, err := service.SysMenu().View(ctx, &req.MenuViewInp)
	if err != nil {
		return
	}
	res = new(menu.ViewRes)
	res.MenuViewModel = data
	return
}

func (c *cMenu) Edit(ctx context.Context, req *menu.EditReq) (res *menu.EditRes, err error) {
	err = service.SysMenu().Edit(ctx, &req.MenuEditInp)
	return
}

func (c *cMenu) Delete(ctx context.Context, req *menu.DeleteReq) (res *menu.DeleteRes, err error) {
	err = service.SysMenu().Delete(ctx, &req.MenuDeleteInp)
	return
}

func (c *cMenu) Status(ctx context.Context, req *menu.StatusReq) (res *menu.StatusRes, err error) {
	err = service.SysMenu().Status(ctx, &req.MenuStatusInp)
	return
}

func (c *cMenu) Options(ctx context.Context, req *menu.OptionsReq) (res *menu.OptionsRes, err error) {
	list, err := service.SysMenu().Options(ctx, &req.MenuOptionsInp)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.MenuItemModel{}
	}
	res = new(menu.OptionsRes)
	res.List = list
	return
}
