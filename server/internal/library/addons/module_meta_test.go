package addons_test

import (
	"reflect"
	"testing"

	"hotgo/addons/hgexample/model/input/sysin"
	"hotgo/internal/library/addons"
)

func TestNormalizeScope(t *testing.T) {
	tests := []struct {
		name    string
		scope   string
		want    string
		wantErr bool
	}{
		{name: "empty defaults to tenant", scope: "", want: "tenant"},
		{name: "platform", scope: "platform", want: "platform"},
		{name: "tenant", scope: "tenant", want: "tenant"},
		{name: "account", scope: "account", want: "account"},
		{name: "unknown", scope: "public", wantErr: true},
		{name: "case sensitive", scope: "Tenant", wantErr: true},
		{name: "whitespace is invalid", scope: " tenant ", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := addons.NormalizeScope(tt.scope)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("NormalizeScope(%q) error = nil, want error", tt.scope)
				}
				return
			}
			if err != nil {
				t.Fatalf("NormalizeScope(%q) unexpected error: %v", tt.scope, err)
			}
			if got != tt.want {
				t.Fatalf("NormalizeScope(%q) = %q, want %q", tt.scope, got, tt.want)
			}
		})
	}
}

func TestTryGetModuleNotExists(t *testing.T) {
	module, ok := addons.TryGetModule("not_exists")
	if ok {
		t.Fatal("TryGetModule(not_exists) ok = true, want false")
	}
	if module != nil {
		t.Fatalf("TryGetModule(not_exists) module = %T, want nil", module)
	}
}

func TestTenantOrderOwnershipFields(t *testing.T) {
	ownershipFields := []string{"TenantId", "MerchantId", "UserId"}
	for _, typeName := range []string{"TenantOrderListInp", "TenantOrderExportModel"} {
		t.Run(typeName+" hides ownership filters", func(t *testing.T) {
			var typ reflect.Type
			switch typeName {
			case "TenantOrderListInp":
				typ = reflect.TypeOf(sysin.TenantOrderListInp{})
			case "TenantOrderExportModel":
				typ = reflect.TypeOf(sysin.TenantOrderExportModel{})
			}
			for _, field := range ownershipFields {
				if _, ok := typ.FieldByName(field); ok {
					t.Errorf("%s must not expose client-controlled %s", typeName, field)
				}
			}
		})
	}

	for _, typ := range []reflect.Type{
		reflect.TypeOf(sysin.TenantOrderInsertFields{}),
		reflect.TypeOf(sysin.TenantOrderUpdateFields{}),
	} {
		t.Run(typ.Name()+" retains ORM ownership whitelist", func(t *testing.T) {
			for _, field := range ownershipFields {
				if _, ok := typ.FieldByName(field); !ok {
					t.Errorf("%s must retain ORM field %s for SaveTenant", typ.Name(), field)
				}
			}
		})
	}
}
