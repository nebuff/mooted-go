package mooted

import (
	"context"
	"net/http"
	"testing"
)

func TestRoleEndpoints(t *testing.T) {
	const roleJSON = `{"id":7,"name":"Support","color":"#447fd8","permissions":{"viewChannel":true,"sendMessages":true},"mentionable":true,"hoist":false,"position":2,"managed":false,"everyone":false}`
	const editedJSON = `{"id":7,"name":"Senior support","color":"#447fd8","permissions":{"viewChannel":true,"sendMessages":true},"mentionable":true,"hoist":false,"position":2,"managed":false,"everyone":false}`
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		switch req.Method + " " + req.Path {
		case "GET /communities/42/roles":
			writeJSON(w, http.StatusOK, `{"roles":[`+roleJSON+`]}`)
		case "POST /communities/42/roles":
			writeJSON(w, http.StatusCreated, roleJSON)
		case "PATCH /communities/42/roles/7":
			writeJSON(w, http.StatusOK, editedJSON)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	})
	ctx := context.Background()

	roles, err := c.ListRoles(ctx, 42)
	if err != nil {
		t.Fatalf("ListRoles: %v", err)
	}
	if len(roles) != 1 {
		t.Fatalf("roles = %d, want 1", len(roles))
	}
	role := roles[0]
	if role.ID != 7 || role.Name != "Support" || role.Color != "#447fd8" || role.Position != 2 {
		t.Errorf("role = %+v", role)
	}
	if !role.Permissions["viewChannel"] || !role.Permissions["sendMessages"] || !role.Mentionable || role.Hoist || role.Managed || role.Everyone {
		t.Errorf("role flags = %+v", role)
	}

	created, err := c.CreateRole(ctx, 42, CreateRoleOptions{
		Name:        "Support",
		Color:       "#447fd8",
		Permissions: map[string]bool{"viewChannel": true, "sendMessages": true},
		Mentionable: true,
	})
	if err != nil {
		t.Fatalf("CreateRole: %v", err)
	}
	if created.ID != 7 || created.Name != "Support" {
		t.Errorf("created role = %+v", created)
	}

	edited, err := c.EditRole(ctx, 42, 7, EditRoleOptions{Name: Some("Senior support")})
	if err != nil {
		t.Fatalf("EditRole: %v", err)
	}
	if edited.ID != 7 || edited.Name != "Senior support" {
		t.Errorf("edited role = %+v", edited)
	}

	if err := c.AddMemberRole(ctx, 42, 123, 7); err != nil {
		t.Fatalf("AddMemberRole: %v", err)
	}
	if err := c.RemoveMemberRole(ctx, 42, 123, 7); err != nil {
		t.Fatalf("RemoveMemberRole: %v", err)
	}
	if err := c.DeleteRole(ctx, 42, 7); err != nil {
		t.Fatalf("DeleteRole: %v", err)
	}

	reqs := ts.Requests()
	if len(reqs) != 6 {
		t.Fatalf("requests = %d, want 6", len(reqs))
	}
	want := []string{
		"GET /communities/42/roles",
		"POST /communities/42/roles",
		"PATCH /communities/42/roles/7",
		"PUT /communities/42/members/123/roles/7",
		"DELETE /communities/42/members/123/roles/7",
		"DELETE /communities/42/roles/7",
	}
	for i, req := range reqs {
		if got := req.Method + " " + req.Path; got != want[i] {
			t.Errorf("request %d = %s, want %s", i, got, want[i])
		}
		assertBotAuth(t, req)
	}
	assertJSONEqual(t, "create role body", reqs[1].Body, `{
		"name": "Support",
		"color": "#447fd8",
		"permissions": {"viewChannel": true, "sendMessages": true},
		"mentionable": true
	}`)
	assertJSONEqual(t, "edit role body", reqs[2].Body, `{"name":"Senior support"}`)
}
