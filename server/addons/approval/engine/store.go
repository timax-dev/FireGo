package engine

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/addons/approval/consts"
	"hotgo/internal/library/hgorm/handler"
)

// BizRecord 审批业务台账记录（hg_approval_biz_record）。
type BizRecord struct {
	Id            int64       `json:"id" orm:"id"`
	TenantId      int64       `json:"tenant_id" orm:"tenant_id"`
	InstanceId    string      `json:"instance_id" orm:"instance_id"`
	FlowKey       string      `json:"flow_key" orm:"flow_key"`
	FlowName      string      `json:"flow_name" orm:"flow_name"`
	BizType       string      `json:"biz_type" orm:"biz_type"`
	BizId         int64       `json:"biz_id" orm:"biz_id"`
	BizTitle      string      `json:"biz_title" orm:"biz_title"`
	Summary       string      `json:"summary" orm:"summary"`
	JumpPath      string      `json:"jump_path" orm:"jump_path"`
	SubmitterId   int64       `json:"submitter_id" orm:"submitter_id"`
	SubmitterName string      `json:"submitter_name" orm:"submitter_name"`
	CurrentNode   string      `json:"current_node" orm:"current_node"`
	Status        string      `json:"status" orm:"status"`
	LastComment   string      `json:"last_comment" orm:"last_comment"`
	FinishedAt    *gtime.Time `json:"finished_at" orm:"finished_at"`
	CreatedAt     *gtime.Time `json:"created_at" orm:"created_at"`
	UpdatedAt     *gtime.Time `json:"updated_at" orm:"updated_at"`
}

func bizRecordModel(ctx context.Context) *gdb.Model {
	return handler.Model(g.DB().Model(consts.TableBizRecord).Ctx(ctx), &handler.Option{FilterAuth: false})
}

func findRecordByInstance(ctx context.Context, tenantId int64, instanceId string) (*BizRecord, error) {
	var rec *BizRecord
	err := bizRecordModel(ctx).
		Where("tenant_id", tenantId).
		Where("instance_id", instanceId).
		Scan(&rec)
	if err != nil {
		return nil, err
	}
	return rec, nil
}

func findRecordByBiz(ctx context.Context, tenantId int64, bizType string, bizId int64) (*BizRecord, error) {
	var rec *BizRecord
	err := bizRecordModel(ctx).
		Where("tenant_id", tenantId).
		Where("biz_type", bizType).
		Where("biz_id", bizId).
		OrderDesc("id").
		Scan(&rec)
	if err != nil {
		return nil, err
	}
	return rec, nil
}

func updateBizRecord(ctx context.Context, id int64, data g.Map) error {
	data["updated_at"] = gtime.Now()
	_, err := bizRecordModel(ctx).Where("id", id).Data(data).Update()
	return err
}

// InsertBizRecord 写入业务审批台账记录。
func InsertBizRecord(ctx context.Context, rec *BizRecord) (int64, error) {
	id, err := bizRecordModel(ctx).Data(g.Map{
		"tenant_id":      rec.TenantId,
		"instance_id":    rec.InstanceId,
		"flow_key":       rec.FlowKey,
		"flow_name":      rec.FlowName,
		"biz_type":       rec.BizType,
		"biz_id":         rec.BizId,
		"biz_title":      rec.BizTitle,
		"summary":        rec.Summary,
		"jump_path":      rec.JumpPath,
		"submitter_id":   rec.SubmitterId,
		"submitter_name": rec.SubmitterName,
		"current_node":   rec.CurrentNode,
		"status":         rec.Status,
		"created_at":     gtime.Now(),
		"updated_at":     gtime.Now(),
	}).InsertAndGetId()
	return id, err
}

// FindBizRecordByInstance 按实例ID查询业务台账（限定租户作用域上下文）。
func FindBizRecordByInstance(ctx context.Context, tenantId int64, instanceId string) (*BizRecord, error) {
	return findRecordByInstance(ctx, tenantId, instanceId)
}

// FindBizRecordByBiz 按业务类型+业务ID查询最新台账。
func FindBizRecordByBiz(ctx context.Context, tenantId int64, bizType string, bizId int64) (*BizRecord, error) {
	return findRecordByBiz(ctx, tenantId, bizType, bizId)
}

// FindBizRecordsByInstances 批量查询实例台账。
func FindBizRecordsByInstances(ctx context.Context, tenantId int64, instanceIds []string) ([]*BizRecord, error) {
	if len(instanceIds) == 0 {
		return []*BizRecord{}, nil
	}
	var list []*BizRecord
	err := bizRecordModel(ctx).
		Where("tenant_id", tenantId).
		WhereIn("instance_id", instanceIds).
		Scan(&list)
	if err != nil {
		return nil, err
	}
	return list, nil
}

// UpdateBizRecord 更新台账字段。
func UpdateBizRecord(ctx context.Context, id int64, data g.Map) error {
	return updateBizRecord(ctx, id, data)
}

// LookupTaskComment 按租户与任务ID读取该任务的最近一条审批意见（不跨任务回退）。
func LookupTaskComment(tenantId int64, taskId string) string {
	return lookupLatestTaskComment(tenantId, taskId, "", false)
}
