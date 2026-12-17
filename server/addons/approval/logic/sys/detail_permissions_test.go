package sys

import (
	"testing"
	"time"

	gflowmodel "github.com/rulego/gflow-engine/model"
)

func TestNodePermissionsFromTreeAndFallback(t *testing.T) {
	tree := `{"nodes":[{"id":"route_1","type":"conditionGroup","branches":[{"key":"b1","nodes":[{"id":"node_1","type":"approver","actionPermissions":{"addComment":false,"transfer":true,"uploadAttachment":true},"formPermissions":{"reason":"r","amount":"h"}}]}]},{"id":"node_2","type":"approver","actionPermissions":{"addComment":true,"addSign":true},"formPermissions":{"reason":"w"}}]}`
	ap, fp := nodePermissionsFromTree(tree, "node_1")
	if ap["addComment"] != false || ap["transfer"] != true || ap["uploadAttachment"] != true {
		t.Fatalf("actionPermissions mismatch: %v", ap)
	}
	if fp["reason"] != "r" || fp["amount"] != "h" {
		t.Fatalf("formPermissions mismatch: %v", fp)
	}
	ap2, _ := nodePermissionsFromTree(tree, "node_2")
	if ap2["addComment"] != true || ap2["addSign"] != true {
		t.Fatalf("node_2 actionPermissions mismatch: %v", ap2)
	}
	now := time.Now()
	active := &gflowmodel.WfTask{ID: "t1", Status: "active", ClaimedAt: &now}
	perms := fallbackTaskActionPermissions(active, ap, true)
	if perms["approve"] != true || perms["reject"] != true || perms["unclaim"] != true {
		t.Fatalf("active core perms mismatch: %v", perms)
	}
	if _, ok := perms["addComment"]; ok {
		t.Fatalf("addComment should be disabled: %v", perms)
	}
	if perms["transfer"] != true || perms["uploadAttachment"] != true {
		t.Fatalf("optional enabled perms mismatch: %v", perms)
	}
	if _, ok := perms["addSign"]; ok {
		t.Fatalf("addSign should be off when not explicitly enabled: %v", perms)
	}
	pending := &gflowmodel.WfTask{ID: "t2", Status: "pending"}
	pp := fallbackTaskActionPermissions(pending, ap, true)
	if pp["claim"] != true || len(pp) != 1 {
		t.Fatalf("pending perms mismatch: %v", pp)
	}
	var nilTask *gflowmodel.WfTask
	if len(fallbackTaskActionPermissions(nilTask, ap, true)) != 0 {
		t.Fatal("nil task should have no permissions")
	}
}
