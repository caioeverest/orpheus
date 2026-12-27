package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/caioeverest/orpheus/eurydice/auth"
	"github.com/caioeverest/orpheus/internal/domain"
)

func decode[T any](t *testing.T, body *bytes.Buffer) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(body.Bytes(), &out); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return out
}

func (h *harness) post(t *testing.T, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	return h.do(t, http.MethodPost, path, reqOpts{bearer: token, body: body})
}

func TestLoginWrongPasswordIsUnauthorized(t *testing.T) {
	h := newHarness(t)

	rec := h.post(t, "/auth/login", "", loginRequest{Username: "host", Password: "nope"})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d, want 401", rec.Code)
	}

	rec = h.post(t, "/auth/login", "", loginRequest{Username: "ghost", Password: testUserPassword})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unknown user: status %d, want 401", rec.Code)
	}
}

func TestLoginReturnsTokenAndUser(t *testing.T) {
	h := newHarness(t)

	rec := h.post(t, "/auth/login", "", loginRequest{Username: "host", Password: testUserPassword})
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	resp := decode[loginResponse](t, rec.Body)
	if resp.Token == "" || resp.User.Username != "host" || resp.User.Role != "user" {
		t.Fatalf("login response = %+v", resp)
	}

	rec = h.do(t, http.MethodGet, "/auth/me", reqOpts{bearer: resp.Token})
	if rec.Code != http.StatusOK {
		t.Fatalf("me: status %d", rec.Code)
	}
	if me := decode[meResponse](t, rec.Body); me.User.ID != h.hostUser.ID {
		t.Fatalf("me user = %+v", me.User)
	}
}

func TestLogoutInvalidatesToken(t *testing.T) {
	h := newHarness(t)
	token := h.login(t, "host", testUserPassword)

	rec := h.do(t, http.MethodPost, "/auth/logout", reqOpts{bearer: token})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("logout: status %d", rec.Code)
	}
	rec = h.do(t, http.MethodGet, "/auth/me", reqOpts{bearer: token})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("me after logout: status %d, want 401", rec.Code)
	}
}

func TestSessionsScopedByOwner(t *testing.T) {
	h := newHarness(t)
	hostToken := h.login(t, "host", testUserPassword)
	adminToken := h.login(t, "admin", testAdminPassword)

	hostID, _, _ := h.createSession(t)
	rec := h.do(t, http.MethodPost, "/sessions", reqOpts{bearer: adminToken})
	if rec.Code != http.StatusCreated {
		t.Fatalf("admin create: status %d", rec.Code)
	}
	adminID := decode[createSessionResponse](t, rec.Body).SessionID

	own := decode[summaryPageResponse](t,
		h.do(t, http.MethodGet, "/sessions", reqOpts{bearer: hostToken}).Body)
	if len(own.Sessions) != 1 || own.Sessions[0].ID != hostID {
		t.Fatalf("host sees %+v, want only %d", own.Sessions, hostID)
	}

	all := decode[summaryPageResponse](t,
		h.do(t, http.MethodGet, "/sessions", reqOpts{bearer: adminToken}).Body)
	if len(all.Sessions) != 2 {
		t.Fatalf("admin sees %d sessions, want 2", len(all.Sessions))
	}
	owners := map[int64]string{}
	for _, s := range all.Sessions {
		owners[s.ID] = s.Owner
	}
	if owners[hostID] != "host" || owners[adminID] != "admin" {
		t.Fatalf("owner column = %v, want host/admin", owners)
	}
}

func TestAdminAPIRequiresAdmin(t *testing.T) {
	h := newHarness(t)

	rec := h.do(t, http.MethodGet, "/admin/api/users",
		reqOpts{bearer: h.login(t, "host", testUserPassword)})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("normal user: status %d, want 403", rec.Code)
	}
	rec = h.do(t, http.MethodGet, "/admin/api/users", reqOpts{})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous: status %d, want 401", rec.Code)
	}
}

func TestAdminStats(t *testing.T) {
	h := newHarness(t)

	rec := h.do(t, http.MethodGet, "/admin/api/stats", reqOpts{})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous: status %d, want 401", rec.Code)
	}
	rec = h.do(t, http.MethodGet, "/admin/api/stats",
		reqOpts{bearer: h.login(t, "host", testUserPassword)})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("normal user: status %d, want 403", rec.Code)
	}

	rec = h.do(t, http.MethodGet, "/admin/api/stats",
		reqOpts{bearer: h.login(t, "admin", testAdminPassword)})
	if rec.Code != http.StatusOK {
		t.Fatalf("admin: status %d body %s", rec.Code, rec.Body.String())
	}
	got := decode[statsResponse](t, rec.Body)
	if got.Users != 3 || got.Admins != 1 || got.Sessions != 5 || got.ActiveSessions != 2 {
		t.Fatalf("stats = %+v", got)
	}
	if got.AverageScore != 81.5 || got.SongsDoneLast7d != 3 || got.ScoredSongs != 4 {
		t.Fatalf("stats = %+v", got)
	}
	if len(got.Daily) != 1 || got.Daily[0] != (dailyActivityResponse{Date: "2026-01-01", Sessions: 2, Songs: 3}) {
		t.Fatalf("daily activity = %+v", got.Daily)
	}
}

// An admin (and the session's owner) can read a session's queue, scoreboard
// and guest list with their login token — the desktop's session tokens keep
// working too.
func TestSessionDataReadableByAdminAndOwner(t *testing.T) {
	h := newHarness(t)
	id, sessionToken, hostToken := h.createSession(t)
	ownerToken := h.login(t, "host", testUserPassword)
	adminToken := h.login(t, "admin", testAdminPassword)
	h.users.seed(t, "bob", "bob-pass-123", domain.RoleUser, false)
	bobToken := h.login(t, "bob", "bob-pass-123")
	h.joinGuest(t, id, sessionToken, "dev-ana", "Ana")

	for _, path := range []string{"/queue", "/leaderboard", "/guests"} {
		url := "/sessions/" + itoa(id) + path

		for _, tc := range []struct {
			name  string
			token string
			want  int
		}{
			{"admin", adminToken, http.StatusOK},
			{"owner", ownerToken, http.StatusOK},
			{"guest session token", sessionToken, http.StatusOK},
			{"host token", hostToken, http.StatusOK},
			{"other user", bobToken, http.StatusForbidden},
			{"anonymous", "", http.StatusUnauthorized},
		} {
			rec := h.do(t, http.MethodGet, url, reqOpts{bearer: tc.token})
			if rec.Code != tc.want {
				t.Errorf("%s GET %s = %d, want %d", tc.name, url, rec.Code, tc.want)
			}
		}
	}

	rec := h.do(t, http.MethodGet, "/sessions/"+itoa(id)+"/guests", reqOpts{bearer: adminToken})
	body := rec.Body.String()
	if !strings.Contains(body, "Ana") || !strings.Contains(body, "dev-ana") {
		t.Fatalf("/guests body = %s, want the joined guest", body)
	}
}

func TestAdminUserCRUD(t *testing.T) {
	h := newHarness(t)
	admin := h.login(t, "admin", testAdminPassword)

	rec := h.post(t, "/admin/api/users", admin, createUserRequest{
		Username: "bob", Password: "bob-pass-123", Role: "user",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: status %d body %s", rec.Code, rec.Body.String())
	}
	bob := decode[userResponse](t, rec.Body)
	if bob.Username != "bob" || bob.Role != "user" {
		t.Fatalf("created = %+v", bob)
	}

	rec = h.post(t, "/admin/api/users", admin, createUserRequest{
		Username: "bob", Password: "bob-pass-123", Role: "user",
	})
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate: status %d, want 409", rec.Code)
	}

	rec = h.post(t, "/admin/api/users", admin, createUserRequest{
		Username: "short", Password: "tiny", Role: "user",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("short password: status %d, want 400", rec.Code)
	}
}

func TestAdminUserMutations(t *testing.T) {
	h := newHarness(t)
	admin := h.login(t, "admin", testAdminPassword)

	rec := h.post(t, "/admin/api/users", admin, createUserRequest{
		Username: "bob", Password: "bob-pass-123", Role: "user",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: status %d", rec.Code)
	}
	bob := decode[userResponse](t, rec.Body)

	rec = h.do(t, http.MethodPatch, "/admin/api/users/"+itoa(bob.ID)+"/role",
		reqOpts{bearer: admin, body: roleRequest{Role: "admin"}})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("set role: status %d", rec.Code)
	}
	listed := decode[usersResponse](t,
		h.do(t, http.MethodGet, "/admin/api/users", reqOpts{bearer: admin}).Body)
	var bobRole string
	for _, u := range listed.Users {
		if u.ID == bob.ID {
			bobRole = u.Role
		}
	}
	if bobRole != "admin" {
		t.Fatalf("bob role = %q, want admin", bobRole)
	}

	rec = h.post(t, "/admin/api/users/"+itoa(bob.ID)+"/force-change", admin,
		forceChangeRequest{Required: true})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("force change: status %d", rec.Code)
	}
	if !h.users.users[bob.ID].MustChangePassword {
		t.Fatal("must_change_password not set")
	}

	rec = h.post(t, "/admin/api/users/"+itoa(bob.ID)+"/reset-password", admin,
		resetPasswordRequest{NewPassword: "reset-pass-123"})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("reset password: status %d", rec.Code)
	}
	if !auth.CheckPassword(h.users.users[bob.ID].PasswordHash, "reset-pass-123") {
		t.Fatal("reset password not stored")
	}

	rec = h.post(t, "/admin/api/users/"+itoa(bob.ID)+"/temp-password", admin, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("temp password: status %d", rec.Code)
	}
	temp := decode[tempPasswordResponse](t, rec.Body)
	if len(temp.Password) != 12 {
		t.Fatalf("temp password length = %d, want 12", len(temp.Password))
	}
	if strings.ContainsAny(temp.Password, "0O1lI") {
		t.Fatalf("temp password has ambiguous glyphs: %q", temp.Password)
	}
	if h.login(t, "bob", temp.Password) == "" {
		t.Fatal("temp password does not log in")
	}

	rec = h.post(t, "/admin/api/users/9999/temp-password", admin, nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing user: status %d, want 404", rec.Code)
	}
}

func TestChangePasswordFlow(t *testing.T) {
	h := newHarness(t)
	admin := h.login(t, "admin", testAdminPassword)

	rec := h.post(t, "/admin/api/users", admin, createUserRequest{
		Username: "carol", Password: "carol-pass-123", Role: "user",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: status %d", rec.Code)
	}
	carol := decode[userResponse](t, rec.Body)
	if rec = h.post(t, "/admin/api/users/"+itoa(carol.ID)+"/force-change", admin,
		forceChangeRequest{Required: true}); rec.Code != http.StatusNoContent {
		t.Fatalf("force change: status %d", rec.Code)
	}

	token := h.login(t, "carol", "carol-pass-123")
	me := decode[meResponse](t, h.do(t, http.MethodGet, "/auth/me", reqOpts{bearer: token}).Body)
	if !me.User.MustChangePassword {
		t.Fatal("forced-change flag not reported")
	}

	rec = h.post(t, "/auth/change-password", token, changePasswordRequest{
		OldPassword: "wrong", NewPassword: "carol-new-pass",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("wrong old password: status %d, want 400", rec.Code)
	}

	rec = h.post(t, "/auth/change-password", token, changePasswordRequest{
		OldPassword: "carol-pass-123", NewPassword: "short",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("short new password: status %d, want 400", rec.Code)
	}

	rec = h.post(t, "/auth/change-password", token, changePasswordRequest{
		OldPassword: "carol-pass-123", NewPassword: "carol-new-pass",
	})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("change password: status %d body %s", rec.Code, rec.Body.String())
	}

	newToken := h.login(t, "carol", "carol-new-pass")
	me = decode[meResponse](t, h.do(t, http.MethodGet, "/auth/me", reqOpts{bearer: newToken}).Body)
	if me.User.MustChangePassword {
		t.Fatal("must_change_password not cleared")
	}
}

func TestEndSessionAuthorization(t *testing.T) {
	h := newHarness(t)
	id, _, hostToken := h.createSession(t)
	ownerToken := h.login(t, "host", testUserPassword)
	adminToken := h.login(t, "admin", testAdminPassword)
	h.users.seed(t, "bob", "bob-pass-123", domain.RoleUser, false)
	bobToken := h.login(t, "bob", "bob-pass-123")

	rec := h.do(t, http.MethodPost, "/sessions/"+itoa(id)+"/end", reqOpts{bearer: bobToken})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("non-owner: status %d, want 403", rec.Code)
	}

	rec = h.do(t, http.MethodPost, "/sessions/"+itoa(id)+"/end", reqOpts{bearer: ownerToken})
	if rec.Code != http.StatusOK {
		t.Fatalf("owner: status %d, want 200", rec.Code)
	}

	adminID, _, _ := h.createSession(t)
	rec = h.do(t, http.MethodPost, "/sessions/"+itoa(adminID)+"/end", reqOpts{bearer: adminToken})
	if rec.Code != http.StatusOK {
		t.Fatalf("admin: status %d, want 200", rec.Code)
	}

	// A foreign session's host token is refused; the session's own still works.
	otherID, _, _ := h.createSession(t)
	rec = h.do(t, http.MethodPost, "/sessions/"+itoa(otherID)+"/end", reqOpts{bearer: hostToken})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("foreign host token: status %d, want 403", rec.Code)
	}
	rec = h.do(t, http.MethodPost, "/sessions/"+itoa(id)+"/end", reqOpts{bearer: hostToken})
	if rec.Code != http.StatusOK {
		t.Fatalf("own host token: status %d, want 200", rec.Code)
	}
}
