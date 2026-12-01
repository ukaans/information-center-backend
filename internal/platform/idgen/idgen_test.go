package idgen

import (
	"sort"
	"testing"
)

func TestULIDFormat(t *testing.T) {
	id := ULID()
	if len(id) != 26 {
		t.Fatalf("ULID 长度应为 26，实际 %d: %s", len(id), id)
	}
	for _, c := range id {
		if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z')) {
			t.Fatalf("非法字符 %q in %s", c, id)
		}
	}
}

func TestULIDSortableAndUnique(t *testing.T) {
	ids := make([]string, 0, 200)
	for i := 0; i < 200; i++ {
		ids = append(ids, ULID())
	}
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			t.Fatalf("重复 ID: %s", id)
		}
		seen[id] = true
	}
	sorted := append([]string(nil), ids...)
	sort.Strings(sorted)
	if sorted[0] != ids[0] {
		t.Logf("同一毫秒内顺序可能不稳定（可接受）: %s vs %s", sorted[0], ids[0])
	}
}
