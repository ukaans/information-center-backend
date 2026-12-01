package model

import (
	"reflect"
	"testing"
)

// 所有含 TenantID 字段的表都必须在白名单里。
// 新增业务表忘记带 tenant_id 时，这个测试会失败——这是行级隔离的最后一道兜底。
func TestTenantScopedModels(t *testing.T) {
	// tenants 本身是租户表；其余业务表必须带 tenant_id
	allow := map[string]bool{
		"Tenant": true,
	}

	models := []interface{}{
		Tenant{}, User{}, Comment{}, Rule{}, Alert{},
	}

	for _, m := range models {
		typ := reflect.TypeOf(m)
		name := typ.Name()
		if allow[name] {
			continue
		}
		f, ok := typ.FieldByName("TenantID")
		if !ok {
			t.Fatalf("%s 缺少 TenantID 字段，行级隔离会被绕过", name)
		}
		if tag := f.Tag.Get("gorm"); tag == "" || f.Type.Kind() != reflect.Uint64 {
			t.Fatalf("%s.TenantID 应为 uint64 且带 column tag，实际: %s", name, tag)
		}
	}
}

func TestTableNames(t *testing.T) {
	cases := map[string]string{
		Tenant{}.TableName():  "tenants",
		User{}.TableName():    "users",
		Comment{}.TableName(): "comments",
		Rule{}.TableName():    "rules",
		Alert{}.TableName():   "alerts",
	}
	for got, want := range cases {
		if got != want {
			t.Fatalf("表名不符：got %s want %s", got, want)
		}
	}
}
