package menu

import (
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/addons/cms/model/input/sysin"
	"hotgo/internal/model/input/form"
)

type TreeReq struct {
	g.Meta `path:"/menu/tree" method:"get" tags:"CMS栏目" summary:"获取栏目树"`
	sysin.MenuTreeInp
}

type TreeRes struct {
	List []*sysin.MenuItemModel `json:"list" dc:"栏目树"`
}

type ListReq struct {
	g.Meta `path:"/menu/list" method:"get" tags:"CMS栏目" summary:"获取栏目列表"`
	form.PageReq
	sysin.MenuTreeInp
}

type ListRes struct {
	form.PageRes
	List []*sysin.MenuItemModel `json:"list" dc:"栏目树"`
}

type ViewReq struct {
	g.Meta `path:"/menu/view" method:"get" tags:"CMS栏目" summary:"获取栏目详情"`
	sysin.MenuViewInp
}

type ViewRes struct {
	*sysin.MenuViewModel
}

type EditReq struct {
	g.Meta `path:"/menu/edit" method:"post" tags:"CMS栏目" summary:"新增/编辑栏目"`
	sysin.MenuEditInp
}

type EditRes struct{}

type DeleteReq struct {
	g.Meta `path:"/menu/delete" method:"post" tags:"CMS栏目" summary:"删除栏目"`
	sysin.MenuDeleteInp
}

type DeleteRes struct{}

type StatusReq struct {
	g.Meta `path:"/menu/status" method:"post" tags:"CMS栏目" summary:"更新栏目状态"`
	sysin.MenuStatusInp
}

type StatusRes struct{}

type OptionsReq struct {
	g.Meta `path:"/menu/options" method:"get" tags:"CMS栏目" summary:"获取栏目选项树"`
	sysin.MenuOptionsInp
}

type OptionsRes struct {
	List []*sysin.MenuItemModel `json:"list" dc:"栏目选项树"`
}
