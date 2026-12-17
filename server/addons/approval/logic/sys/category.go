package sys

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/addons/approval/consts"
	"hotgo/addons/approval/model/input/sysin"
	"hotgo/internal/library/hgorm/handler"
)

// ApprovalCategoryRow hg_approval_category 行结构。
type ApprovalCategoryRow struct {
	Id         int64       `json:"id"          orm:"id"`
	TenantId   int64       `json:"tenant_id"   orm:"tenant_id"`
	Pid        int64       `json:"pid"         orm:"pid"`
	Name       string      `json:"name"        orm:"name"`
	Code       string      `json:"code"        orm:"code"`
	Sort       int         `json:"sort"        orm:"sort"`
	IsExternal int         `json:"is_external" orm:"is_external"`
	CreatedBy  int64       `json:"created_by"  orm:"created_by"`
	UpdatedBy  int64       `json:"updated_by"  orm:"updated_by"`
	CreatedAt  *gtime.Time `json:"created_at"  orm:"created_at"`
	UpdatedAt  *gtime.Time `json:"updated_at"  orm:"updated_at"`
	DeletedAt  *gtime.Time `json:"deleted_at"  orm:"deleted_at"`
}

var categoryCodePattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func categoryModel(ctx context.Context) *gdb.Model {
	return handler.Model(g.DB().Model(consts.TableCategory).Ctx(ctx), &handler.Option{FilterAuth: false}).
		WhereNull("deleted_at")
}

func loadAllCategories(ctx context.Context) ([]*ApprovalCategoryRow, error) {
	var rows []*ApprovalCategoryRow
	if err := categoryModel(ctx).OrderAsc("sort").OrderAsc("id").Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "读取审批分类失败")
	}
	return rows, nil
}

// loadCategoryMaps 返回分类编码到名称/排序的映射，内置字典项作为历史编码兜底。
func loadCategoryMaps(ctx context.Context) (names map[string]string, sorts map[string]int) {
	names = make(map[string]string, len(consts.ApprovalCategoryOptions))
	sorts = make(map[string]int, len(consts.ApprovalCategoryOptions))
	for i, opt := range consts.ApprovalCategoryOptions {
		code := fmt.Sprintf("%v", opt.Key)
		names[code] = opt.Label
		sorts[code] = 1000 + i
	}
	rows, err := loadAllCategories(ctx)
	if err != nil {
		return names, sorts
	}
	for _, row := range rows {
		if row == nil || strings.TrimSpace(row.Code) == "" {
			continue
		}
		if name := strings.TrimSpace(row.Name); name != "" {
			names[row.Code] = name
		}
		sorts[row.Code] = row.Sort
	}
	return names, sorts
}

// categoryDescendantCodes 返回指定分类编码及其所有子分类编码；未建分类时回退精确匹配。
func categoryDescendantCodes(ctx context.Context, code string) []string {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil
	}
	result := []string{code}
	rows, err := loadAllCategories(ctx)
	if err != nil {
		return result
	}
	idToCode := make(map[int64]string, len(rows))
	children := make(map[int64][]int64)
	startId := int64(0)
	for _, row := range rows {
		if row == nil {
			continue
		}
		idToCode[row.Id] = row.Code
		children[row.Pid] = append(children[row.Pid], row.Id)
		if row.Code == code {
			startId = row.Id
		}
	}
	if startId == 0 {
		return result
	}
	visited := map[int64]bool{startId: true}
	queue := []int64{startId}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, childId := range children[cur] {
			if visited[childId] {
				continue
			}
			visited[childId] = true
			queue = append(queue, childId)
			if childCode := idToCode[childId]; childCode != "" {
				result = append(result, childCode)
			}
		}
	}
	return result
}

func buildCategoryTree(rows []*ApprovalCategoryRow, flowCount map[string]int) (flat []*sysin.FlowCategoryModel, tree []*sysin.FlowCategoryModel) {
	flat = make([]*sysin.FlowCategoryModel, 0, len(rows))
	tree = make([]*sysin.FlowCategoryModel, 0)
	treeById := make(map[int64]*sysin.FlowCategoryModel, len(rows))
	flatById := make(map[int64]*sysin.FlowCategoryModel, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		node := &sysin.FlowCategoryModel{
			Id: row.Id, Pid: row.Pid, Name: row.Name, Code: row.Code, Sort: row.Sort,
			IsExternal: row.IsExternal == 1, EffectiveExternal: row.IsExternal == 1,
			FlowCount: flowCount[row.Code], CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		}
		treeById[row.Id] = node
		flatNode := *node
		flat = append(flat, &flatNode)
		flatById[row.Id] = &flatNode
	}
	for _, row := range rows {
		if row == nil {
			continue
		}
		node := treeById[row.Id]
		if row.Pid > 0 {
			if parent, ok := treeById[row.Pid]; ok && parent.Id != node.Id {
				parent.Children = append(parent.Children, node)
				continue
			}
		}
		tree = append(tree, node)
	}
	var calcTotal func(node *sysin.FlowCategoryModel, parentExternal bool, seen map[int64]bool) int
	calcTotal = func(node *sysin.FlowCategoryModel, parentExternal bool, seen map[int64]bool) int {
		if node == nil || seen[node.Id] {
			return 0
		}
		seen[node.Id] = true
		effExternal := parentExternal || node.IsExternal
		node.EffectiveExternal = effExternal
		total := node.FlowCount
		for _, child := range node.Children {
			total += calcTotal(child, effExternal, seen)
		}
		node.TotalFlowCount = total
		if flatNode, ok := flatById[node.Id]; ok {
			flatNode.TotalFlowCount = total
			flatNode.EffectiveExternal = effExternal
		}
		return total
	}
	for _, root := range tree {
		calcTotal(root, false, map[int64]bool{})
	}
	return flat, tree
}

// loadExternalCategoryCodes 返回当前租户所有标记为外部业务（含继承上级外部业务）的分类编码集合。
func loadExternalCategoryCodes(ctx context.Context) map[string]bool {
	out := map[string]bool{}
	rows, err := loadAllCategories(ctx)
	if err != nil || len(rows) == 0 {
		return out
	}
	flat, _ := buildCategoryTree(rows, map[string]int{})
	for _, item := range flat {
		if item != nil && item.EffectiveExternal && strings.TrimSpace(item.Code) != "" {
			out[strings.TrimSpace(item.Code)] = true
		}
	}
	return out
}

// Categories 返回当前租户的流程分类树与扁平列表（含各分类流程数量）。
func (s *sSysFlow) Categories(ctx context.Context) (res *sysin.FlowCategoryListModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	rows, err := loadAllCategories(ctx)
	if err != nil {
		return nil, err
	}
	var flows []*FlowDefRow
	if ferr := flowDefModel(ctx).Fields("category").Scan(&flows); ferr != nil {
		return nil, gerror.Wrap(ferr, "统计分类流程数量失败")
	}
	counts := make(map[string]int, len(flows))
	for _, flow := range flows {
		if flow != nil {
			counts[flow.Category]++
		}
	}
	flat, tree := buildCategoryTree(rows, counts)
	return &sysin.FlowCategoryListModel{List: flat, Tree: tree}, nil
}

// CategoryEdit 新增或编辑流程分类。
func (s *sSysFlow) CategoryEdit(ctx context.Context, in *sysin.FlowCategoryEditInp) (err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil {
		return gerror.New("参数不能为空")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return gerror.New("分类名称不能为空")
	}
	if utf8.RuneCountInString(name) > 100 {
		return gerror.New("分类名称不能超过100个字符")
	}
	code := strings.TrimSpace(in.Code)
	var existing *ApprovalCategoryRow
	if in.Id > 0 {
		var row *ApprovalCategoryRow
		if err = categoryModel(ctx).Where("id", in.Id).Scan(&row); err != nil {
			return gerror.Wrap(err, "读取分类失败")
		}
		if row == nil || row.Id == 0 {
			return gerror.New("分类不存在或已被删除")
		}
		existing = row
		if code == "" {
			code = existing.Code
		}
		if code != existing.Code {
			return gerror.New("分类编码创建后不可修改")
		}
	} else {
		if code == "" {
			return gerror.New("分类编码不能为空")
		}
		if len(code) > 64 {
			return gerror.New("分类编码不能超过64个字符")
		}
		if !categoryCodePattern.MatchString(code) {
			return gerror.New("分类编码仅支持字母、数字、下划线、短横线")
		}
	}
	dupMod := categoryModel(ctx).Where("code", code)
	if in.Id > 0 {
		dupMod = dupMod.WhereNot("id", in.Id)
	}
	dup, derr := dupMod.Count()
	if derr != nil {
		return gerror.Wrap(derr, "校验分类编码失败")
	}
	if dup > 0 {
		return gerror.New("分类编码已存在")
	}
	pid := in.Pid
	if pid < 0 {
		pid = 0
	}
	if pid > 0 {
		if in.Id > 0 && pid == in.Id {
			return gerror.New("上级分类不能选择自身")
		}
		var parent *ApprovalCategoryRow
		if perr := categoryModel(ctx).Where("id", pid).Scan(&parent); perr != nil {
			return gerror.Wrap(perr, "读取上级分类失败")
		}
		if parent == nil || parent.Id == 0 {
			return gerror.New("上级分类不存在或已被删除")
		}
		if in.Id > 0 {
			rows, rerr := loadAllCategories(ctx)
			if rerr != nil {
				return rerr
			}
			parentById := make(map[int64]int64, len(rows))
			for _, row := range rows {
				if row != nil {
					parentById[row.Id] = row.Pid
				}
			}
			cur := pid
			for i := 0; i <= len(rows) && cur > 0; i++ {
				if cur == in.Id {
					return gerror.New("不能将分类移动到自身或子分类下")
				}
				cur = parentById[cur]
			}
		}
	}
	isExternalVal := 0
	if in.IsExternal {
		isExternalVal = 1
	}
	now := gtime.Now()
	if in.Id > 0 {
		if _, uerr := categoryModel(ctx).Where("id", in.Id).Data(g.Map{
			"pid": pid, "name": name, "sort": in.Sort, "is_external": isExternalVal,
			"updated_by": userId, "updated_at": now,
		}).Update(); uerr != nil {
			return gerror.Wrap(uerr, "更新分类失败")
		}
		return nil
	}
	if _, ierr := categoryModel(ctx).Data(g.Map{
		"tenant_id": tenantId, "pid": pid, "name": name, "code": code, "sort": in.Sort, "is_external": isExternalVal,
		"created_by": userId, "updated_by": userId, "created_at": now, "updated_at": now,
	}).InsertAndGetId(); ierr != nil {
		return gerror.Wrap(ierr, "创建分类失败")
	}
	return nil
}

// CategoryDelete 删除流程分类：存在子分类或已绑定流程时禁止删除，避免产生悬空分类。
func (s *sSysFlow) CategoryDelete(ctx context.Context, in *sysin.FlowCategoryDeleteInp) (err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	_, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return gerror.New("分类ID不能为空")
	}
	var row *ApprovalCategoryRow
	if err = categoryModel(ctx).Where("id", in.Id).Scan(&row); err != nil {
		return gerror.Wrap(err, "读取分类失败")
	}
	if row == nil || row.Id == 0 {
		return gerror.New("分类不存在或已被删除")
	}
	childCount, cerr := categoryModel(ctx).Where("pid", in.Id).Count()
	if cerr != nil {
		return gerror.Wrap(cerr, "校验子分类失败")
	}
	if childCount > 0 {
		return gerror.New("该分类下存在子分类，请先删除或迁移子分类")
	}
	flowCount, ferr := flowDefModel(ctx).Where("category", row.Code).Count()
	if ferr != nil {
		return gerror.Wrap(ferr, "校验分类引用失败")
	}
	if flowCount > 0 {
		return gerror.Newf("该分类下存在 %d 个流程，请先迁移或删除流程", flowCount)
	}
	now := gtime.Now()
	if _, uerr := categoryModel(ctx).Where("id", in.Id).Data(g.Map{
		"deleted_at": now, "updated_by": userId, "updated_at": now,
	}).Update(); uerr != nil {
		return gerror.Wrap(uerr, "删除分类失败")
	}
	return nil
}
