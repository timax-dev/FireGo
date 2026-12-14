package adminin

import (
	"reflect"
	"strings"
	"testing"
)

func TestMemberUpdateProfileAllowsEmptyAvatar(t *testing.T) {
	typ := reflect.TypeOf(MemberUpdateProfileInp{})
	avatar, ok := typ.FieldByName("Avatar")
	if !ok {
		t.Fatal("MemberUpdateProfileInp 缺少 Avatar 字段")
	}
	if tag := avatar.Tag.Get("v"); strings.Contains(tag, "required") {
		t.Fatalf("头像允许为空以回退默认几何头像，不应要求 required；实际 v=%q", tag)
	}

	realName, ok := typ.FieldByName("RealName")
	if !ok {
		t.Fatal("MemberUpdateProfileInp 缺少 RealName 字段")
	}
	if tag := realName.Tag.Get("v"); !strings.Contains(tag, "required") {
		t.Fatalf("RealName 仍应要求必填，实际 v=%q", tag)
	}
}
