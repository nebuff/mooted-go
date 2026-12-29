package mooted

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestEditChannelOptionsJSON(t *testing.T) {
	zero, err := json.Marshal(EditChannelOptions{})
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "zero edit channel", zero, `{}`)

	edit, err := json.Marshal(EditChannelOptions{
		Name:                 Some("resolved-tickets"),
		Topic:                Some(""),
		CategoryID:           Null[int64](),
		Slowmode:             Some(5),
		Position:             Some(0),
		Private:              Some(false),
		AllowedUsers:         Some([]int64{}),
		AllowedRoles:         Some([]int64{7}),
		PermissionOverwrites: Some([]Overwrite{}),
	})
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "edit channel", edit, `{
		"name": "resolved-tickets",
		"topic": "",
		"categoryId": null,
		"slowmode": 5,
		"position": 0,
		"private": false,
		"allowedUsers": [],
		"allowedRoles": [7],
		"permissionOverwrites": []
	}`)
}

func TestChannelEndpoints(t *testing.T) {
	const listJSON = `{"channels":[{"id":100,"communityId":42,"name":"general","kind":"text","topic":"","categoryId":null,"position":0,"slowmode":0,"private":false,"permissionOverwrites":[{"id":7,"type":"role","allow":["viewChannel","readHistory"],"deny":["sendMessages","addReactions"]}]}]}`
	const getJSON = `{"id":100,"communityId":42,"name":"general","kind":"text","topic":"","categoryId":5,"position":0,"slowmode":0,"private":false,"permissionOverwrites":[{"id":7,"type":"role","allow":["viewChannel","readHistory"],"deny":["sendMessages","addReactions"]},{"id":123,"type":"member","allow":[],"deny":["viewChannel"]}]}`
	const createJSON = `{"id":101,"communityId":42,"name":"ticket-sam","kind":"text","topic":"","categoryId":5,"position":4,"private":true,"permissionOverwrites":[{"id":1,"type":"role","allow":[],"deny":["viewChannel"]},{"id":7,"type":"role","allow":["viewChannel","readHistory","sendMessages"],"deny":[]}]}`
	const editJSON = `{"id":101,"name":"resolved-tickets","topic":"Open a ticket here","categoryId":null,"slowmode":5,"position":3,"private":false,"permissionOverwrites":[]}`

	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		switch req.Method + " " + req.Path {
		case "GET /communities/42/channels":
			writeJSON(w, http.StatusOK, listJSON)
		case "GET /channels/100":
			writeJSON(w, http.StatusOK, getJSON)
		case "POST /communities/42/channels":
			writeJSON(w, http.StatusCreated, createJSON)
		case "PATCH /channels/101":
			writeJSON(w, http.StatusOK, editJSON)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	})
	ctx := context.Background()

	channels, err := c.ListChannels(ctx, 42)
	if err != nil {
		t.Fatalf("ListChannels: %v", err)
	}
	if len(channels) != 1 {
		t.Fatalf("channels = %d, want 1", len(channels))
	}
	channel := channels[0]
	if channel.ID != 100 || channel.CommunityID != 42 || channel.Name != "general" || channel.Kind != ChannelKindText || channel.CategoryID != nil {
		t.Errorf("channel = %+v", channel)
	}
	if len(channel.PermissionOverwrites) != 1 || channel.PermissionOverwrites[0].ID != 7 || len(channel.PermissionOverwrites[0].Allow) != 2 {
		t.Errorf("overwrites = %+v", channel.PermissionOverwrites)
	}

	full, err := c.GetChannel(ctx, 100)
	if err != nil {
		t.Fatalf("GetChannel: %v", err)
	}
	if full.CategoryID == nil || *full.CategoryID != 5 || len(full.PermissionOverwrites) != 2 {
		t.Errorf("channel detail = %+v", full)
	}

	created, err := c.CreateChannel(ctx, 42, CreateChannelOptions{
		Name:         "ticket-sam",
		Kind:         ChannelKindText,
		CategoryID:   Ptr(int64(5)),
		Position:     Ptr(0),
		Private:      true,
		AllowedUsers: []int64{321},
		AllowedRoles: []int64{7},
	})
	if err != nil {
		t.Fatalf("CreateChannel: %v", err)
	}
	if created.ID != 101 || !created.Private || created.CategoryID == nil || *created.CategoryID != 5 {
		t.Errorf("created channel = %+v", created)
	}

	edited, err := c.EditChannel(ctx, 101, EditChannelOptions{
		Name:       Some("resolved-tickets"),
		Slowmode:   Some(5),
		CategoryID: Null[int64](),
	})
	if err != nil {
		t.Fatalf("EditChannel: %v", err)
	}
	if edited.ID != 101 || edited.Topic != "Open a ticket here" || edited.Slowmode != 5 || edited.CategoryID != nil {
		t.Errorf("edited channel = %+v", edited)
	}

	if err := c.DeleteChannel(ctx, 101); err != nil {
		t.Fatalf("DeleteChannel: %v", err)
	}
	if err := c.SetChannelPermission(ctx, 100, OverwriteTypeMember, 123, nil, []string{"viewChannel"}); err != nil {
		t.Fatalf("SetChannelPermission: %v", err)
	}
	if err := c.DeleteChannelPermission(ctx, 100, OverwriteTypeMember, 123); err != nil {
		t.Fatalf("DeleteChannelPermission: %v", err)
	}

	reqs := ts.Requests()
	if len(reqs) != 7 {
		t.Fatalf("requests = %d, want 7", len(reqs))
	}
	want := []string{
		"GET /communities/42/channels",
		"GET /channels/100",
		"POST /communities/42/channels",
		"PATCH /channels/101",
		"DELETE /channels/101",
		"PUT /channels/100/permissions/member/123",
		"DELETE /channels/100/permissions/member/123",
	}
	for i, req := range reqs {
		if got := req.Method + " " + req.Path; got != want[i] {
			t.Errorf("request %d = %s, want %s", i, got, want[i])
		}
		assertBotAuth(t, req)
	}
	assertJSONEqual(t, "create channel body", reqs[2].Body, `{
		"name": "ticket-sam",
		"kind": "text",
		"categoryId": 5,
		"position": 0,
		"private": true,
		"allowedUsers": [321],
		"allowedRoles": [7]
	}`)
	assertJSONEqual(t, "edit channel body", reqs[3].Body, `{"name":"resolved-tickets","categoryId":null,"slowmode":5}`)
	assertJSONEqual(t, "channel permission body", reqs[5].Body, `{"allow":[],"deny":["viewChannel"]}`)
}

func TestCategoryEndpoints(t *testing.T) {
	const categoryJSON = `{"id":5,"name":"Support","position":1,"parentId":null,"permissionOverwrites":[{"id":7,"type":"role","allow":["viewChannel","readHistory"],"deny":["sendMessages","addReactions"]}]}`
	const createdJSON = `{"id":5,"name":"Support","position":0,"parentId":null,"permissionOverwrites":[]}`
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		switch req.Method + " " + req.Path {
		case "GET /communities/42/categories":
			writeJSON(w, http.StatusOK, `{"categories":[`+categoryJSON+`]}`)
		case "POST /communities/42/categories":
			writeJSON(w, http.StatusCreated, createdJSON)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	})
	ctx := context.Background()

	categories, err := c.ListCategories(ctx, 42)
	if err != nil {
		t.Fatalf("ListCategories: %v", err)
	}
	if len(categories) != 1 || categories[0].ID != 5 || categories[0].Name != "Support" || categories[0].ParentID != nil || len(categories[0].PermissionOverwrites) != 1 {
		t.Errorf("categories = %+v", categories)
	}

	created, err := c.CreateCategory(ctx, 42, CreateCategoryOptions{Name: "Support", Position: Ptr(0)})
	if err != nil {
		t.Fatalf("CreateCategory: %v", err)
	}
	if created.ID != 5 || created.Position != 0 || created.ParentID != nil || len(created.PermissionOverwrites) != 0 {
		t.Errorf("created category = %+v", created)
	}

	if err := c.EditCategory(ctx, 42, 5, EditCategoryOptions{Name: Some("Help desk"), ParentID: Null[int64]()}); err != nil {
		t.Fatalf("EditCategory: %v", err)
	}
	if err := c.SetCategoryPermission(ctx, 42, 5, OverwriteTypeMember, 123, nil, []string{"viewChannel"}); err != nil {
		t.Fatalf("SetCategoryPermission: %v", err)
	}
	if err := c.DeleteCategoryPermission(ctx, 42, 5, OverwriteTypeMember, 123); err != nil {
		t.Fatalf("DeleteCategoryPermission: %v", err)
	}
	if err := c.DeleteCategory(ctx, 42, 5); err != nil {
		t.Fatalf("DeleteCategory: %v", err)
	}

	reqs := ts.Requests()
	if len(reqs) != 6 {
		t.Fatalf("requests = %d, want 6", len(reqs))
	}
	want := []string{
		"GET /communities/42/categories",
		"POST /communities/42/categories",
		"PATCH /communities/42/categories/5",
		"PUT /communities/42/categories/5/permissions/member/123",
		"DELETE /communities/42/categories/5/permissions/member/123",
		"DELETE /communities/42/categories/5",
	}
	for i, req := range reqs {
		if got := req.Method + " " + req.Path; got != want[i] {
			t.Errorf("request %d = %s, want %s", i, got, want[i])
		}
		assertBotAuth(t, req)
	}
	assertJSONEqual(t, "create category body", reqs[1].Body, `{"name":"Support","position":0}`)
	assertJSONEqual(t, "edit category body", reqs[2].Body, `{"name":"Help desk","parentId":null}`)
	assertJSONEqual(t, "category permission body", reqs[3].Body, `{"allow":[],"deny":["viewChannel"]}`)
}
