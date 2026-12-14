package model

import (
	"testing"

	"github.com/DictumMortuum/servus-extapi/pkg/auth"
)

func TestAdminMayWriteEventGroup(t *testing.T) {
	athens := "athens-bgc"
	cases := []struct {
		role   string
		groups []string
		gid    *string
		want   bool
	}{
		{auth.AdminRoleSuper, nil, nil, true},
		{auth.AdminRoleSuper, nil, &athens, true},
		{auth.AdminRoleAdmin, []string{"athens-bgc"}, &athens, true},
		{auth.AdminRoleAdmin, []string{"other"}, &athens, false},
		{auth.AdminRoleAdmin, []string{"athens-bgc"}, nil, false},
		{auth.AdminRoleAdmin, nil, nil, false},
	}
	for _, tc := range cases {
		if got := AdminMayWriteEventGroup(tc.role, tc.groups, tc.gid); got != tc.want {
			t.Fatalf("role=%s groups=%v gid=%v: got %v want %v", tc.role, tc.groups, tc.gid, got, tc.want)
		}
	}
}

func TestNormalizeGroupList_dedupes(t *testing.T) {
	got := normalizeGroupList([]string{"a", " a", "b", "a"})
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("%v", got)
	}
}