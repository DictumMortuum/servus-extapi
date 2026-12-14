package model

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/DictumMortuum/servus-extapi/pkg/auth"
	"gorm.io/datatypes"
)

func normalizeGroupID(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}

func normalizeGroupList(groups []string) []string {
	if len(groups) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(groups))
	for _, g := range groups {
		g = strings.TrimSpace(g)
		if g != "" && !slices.Contains(out, g) {
			out = append(out, g)
		}
	}
	return out
}

func AdminGroupsFromJSON(raw datatypes.JSON) []string {
	if len(raw) == 0 {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return []string{}
	}
	return normalizeGroupList(out)
}

func groupsToJSON(groups []string) datatypes.JSON {
	b, _ := json.Marshal(normalizeGroupList(groups))
	return datatypes.JSON(b)
}

func adminGroupsFromReq(req *Map) []string {
	val, ok := req.Get("admin_groups")
	if !ok {
		return []string{}
	}
	switch g := val.(type) {
	case []string:
		return normalizeGroupList(g)
	default:
		return []string{}
	}
}

// AdminMayWriteEventGroup returns whether an admin may create or modify an event for groupID.
// groupID nil means ungrouped events (superadmin only).
func AdminMayWriteEventGroup(role string, adminGroups []string, groupID *string) bool {
	if role == auth.AdminRoleSuper {
		return true
	}
	gid := normalizeGroupID(groupID)
	if gid == nil {
		return false
	}
	return slices.Contains(adminGroups, *gid)
}

func forbidden(res *Map) {
	res.Headers["http-status"] = "403"
	res.Set("data", map[string]any{"error": "forbidden"})
}