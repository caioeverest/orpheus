package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/caioeverest/orpheus/eurydice/config"
	"github.com/caioeverest/orpheus/eurydice/internal/testutil"
	"github.com/caioeverest/orpheus/eurydice/realtime"
	"github.com/caioeverest/orpheus/eurydice/usecase"
	"github.com/caioeverest/orpheus/internal/domain"
)

const (
	testUserPassword  = "host-pass-123"
	testAdminPassword = "admin-pass-123"
)

type harness struct {
	router      *Router
	engine      *gin.Engine
	store       *testutil.Sessions
	queue       *testutil.Queue
	hub         *realtime.Hub
	users       *fakeUserStore
	manageAuth  *usecase.ManageAuth
	manageUsers *usecase.ManageUsers
	hostUser    domain.User
	adminUser   domain.User
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	gin.SetMode(gin.TestMode)

	store := testutil.NewSessions()
	queue := testutil.NewQueue()
	guests := testutil.NewGuests()
	hub := realtime.NewHub(queue, store, zap.NewNop())
	users := newFakeUserStore()

	manageAuth := usecase.NewManageAuth(users.usersRepo(), users.tokensRepo(), time.Now)
	manageUsers := usecase.NewManageUsers(users.usersRepo())

	cfg := config.Config{PublicURL: "https://orpheus.everest.codes"}
	authz := NewAuth(manageAuth, store)

	router := NewRouter(
		cfg,
		authz,
		manageAuth,
		manageUsers,
		usecase.NewGetSystemStats(fakeStatsRepo{stats: domain.SystemStats{
			Users: 3, Admins: 1, Sessions: 5, ActiveSessions: 2, Guests: 7,
			Songs: 11, SongsDone: 4, SessionsLast7d: 2, SongsDoneLast7d: 3,
			AverageScore: 81.5, ScoredSongs: 4,
			Daily: []domain.DailyActivity{{Date: "2026-01-01", Sessions: 2, Songs: 3}},
		}}),
		usecase.NewManageSession(store, hub),
		usecase.NewManageQueue(queue, guests, hub),
		usecase.NewManageGuest(guests, queue, hub),
		usecase.NewSearchSongs(fakeSearcher{}, fakeMetadata{}),
		usecase.NewGetLeaderboard(queue, guests),
		hub,
		zap.NewNop(),
	)

	store.Username = func(id int64) string { return users.users[id].Username }

	engine := gin.New()
	router.Register(engine)
	return &harness{
		router:      router,
		engine:      engine,
		store:       store,
		queue:       queue,
		hub:         hub,
		users:       users,
		manageAuth:  manageAuth,
		manageUsers: manageUsers,
		hostUser:    users.seed(t, "host", testUserPassword, domain.RoleUser, false),
		adminUser:   users.seed(t, "admin", testAdminPassword, domain.RoleAdmin, false),
	}
}

type reqOpts struct {
	bearer string
	body   any
}

func (h *harness) do(t *testing.T, method, path string, opts reqOpts) *httptest.ResponseRecorder {
	t.Helper()
	var body *bytes.Reader
	if opts.body != nil {
		raw, err := json.Marshal(opts.body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		body = bytes.NewReader(raw)
	} else {
		body = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, body)
	if opts.bearer != "" {
		req.Header.Set("Authorization", "Bearer "+opts.bearer)
	}
	rec := httptest.NewRecorder()
	h.engine.ServeHTTP(rec, req)
	return rec
}

// login mints a bearer token for a seeded user.
func (h *harness) login(t *testing.T, username, password string) string {
	t.Helper()
	_, token, err := h.manageAuth.Login(context.Background(), username, password)
	if err != nil {
		t.Fatalf("login %s: %v", username, err)
	}
	return token
}

// createSession bootstraps a session for the host user and returns its id + tokens.
func (h *harness) createSession(t *testing.T) (int64, string, string) {
	t.Helper()
	rec := h.do(t, http.MethodPost, "/sessions", reqOpts{bearer: h.login(t, "host", testUserPassword)})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create session: status %d body %s", rec.Code, rec.Body.String())
	}
	var resp createSessionResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode create: %v", err)
	}
	return resp.SessionID, resp.SessionToken, resp.HostToken
}

func (h *harness) joinGuest(t *testing.T, id int64, sessionToken, device, name string) int64 {
	t.Helper()
	rec := h.do(t, http.MethodPost, "/sessions/"+itoa(id)+"/guests", reqOpts{
		bearer: sessionToken,
		body:   joinGuestRequest{DeviceUUID: device, Name: name},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("join guest: status %d body %s", rec.Code, rec.Body.String())
	}
	var resp guestResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode guest: %v", err)
	}
	return resp.ID
}

func (h *harness) appendItem(t *testing.T, id int64, sessionToken, device, singer string) queueItemResponse {
	t.Helper()
	rec := h.do(t, http.MethodPost, "/sessions/"+itoa(id)+"/queue", reqOpts{
		bearer: sessionToken,
		body: addQueueRequest{
			VideoID: "vid", Title: "t", SingerName: singer, DeviceUUID: device,
		},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("append item: status %d body %s", rec.Code, rec.Body.String())
	}
	var resp queueItemResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode item: %v", err)
	}
	return resp
}

func itoa(id int64) string { return strconv.FormatInt(id, 10) }

func TestCreateSessionRequiresLogin(t *testing.T) {
	h := newHarness(t)

	rec := h.do(t, http.MethodPost, "/sessions", reqOpts{})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("no token: status %d, want 401", rec.Code)
	}

	rec = h.do(t, http.MethodPost, "/sessions", reqOpts{bearer: "garbage"})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("bad token: status %d, want 401", rec.Code)
	}

	rec = h.do(t, http.MethodPost, "/sessions", reqOpts{bearer: h.login(t, "host", testUserPassword)})
	if rec.Code != http.StatusCreated {
		t.Fatalf("user token: status %d, want 201", rec.Code)
	}
	var resp createSessionResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.SessionToken == "" || resp.HostToken == "" {
		t.Fatal("expected both tokens minted")
	}
	wantQR := "https://orpheus.everest.codes/s/" + resp.SessionToken
	if resp.QRURL != wantQR {
		t.Fatalf("qrUrl = %q, want %q", resp.QRURL, wantQR)
	}
	// Host token must be stored hashed, never in clear.
	stored, _ := h.store.HostTokenHash(t.Context(), resp.SessionID)
	if stored == resp.HostToken || stored == "" {
		t.Fatalf("host token not hashed at rest: stored=%q", stored)
	}
	sess, _ := h.store.Get(t.Context(), resp.SessionID)
	if owner := sess.OwnerID; owner != h.hostUser.ID {
		t.Fatalf("session owner = %d, want %d", owner, h.hostUser.ID)
	}
}

func TestMissingAuthRejected(t *testing.T) {
	h := newHarness(t)
	id, _, _ := h.createSession(t)

	rec := h.do(t, http.MethodGet, "/sessions/"+itoa(id), reqOpts{})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing token: status %d, want 401", rec.Code)
	}
}

func TestGuestCannotDeleteOthersItem(t *testing.T) {
	h := newHarness(t)
	id, sessionToken, _ := h.createSession(t)
	h.joinGuest(t, id, sessionToken, "device-a", "Alice")
	h.joinGuest(t, id, sessionToken, "device-b", "Bob")

	item := h.appendItem(t, id, sessionToken, "device-a", "Alice")

	rec := h.do(t, http.MethodDelete,
		"/sessions/"+itoa(id)+"/queue/"+itoa(item.ID)+"?deviceUuid=device-b",
		reqOpts{bearer: sessionToken})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("guest deleting another's item: status %d, want 403", rec.Code)
	}
}

func TestGuestCanDeleteOwnQueuedItem(t *testing.T) {
	h := newHarness(t)
	id, sessionToken, _ := h.createSession(t)
	h.joinGuest(t, id, sessionToken, "device-a", "Alice")
	item := h.appendItem(t, id, sessionToken, "device-a", "Alice")

	rec := h.do(t, http.MethodDelete,
		"/sessions/"+itoa(id)+"/queue/"+itoa(item.ID)+"?deviceUuid=device-a",
		reqOpts{bearer: sessionToken})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("guest deleting own item: status %d, want 204", rec.Code)
	}
}

func TestGuestCannotDeleteNonQueuedItem(t *testing.T) {
	h := newHarness(t)
	id, sessionToken, hostToken := h.createSession(t)
	h.joinGuest(t, id, sessionToken, "device-a", "Alice")
	item := h.appendItem(t, id, sessionToken, "device-a", "Alice")

	// Host marks it playing; guest may no longer manage it.
	rec := h.do(t, http.MethodPost,
		"/sessions/"+itoa(id)+"/queue/"+itoa(item.ID)+"/play", reqOpts{bearer: hostToken})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("host play: status %d, want 204", rec.Code)
	}

	rec = h.do(t, http.MethodDelete,
		"/sessions/"+itoa(id)+"/queue/"+itoa(item.ID)+"?deviceUuid=device-a",
		reqOpts{bearer: sessionToken})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("guest deleting playing item: status %d, want 403", rec.Code)
	}
}

func TestGuestCannotReorder(t *testing.T) {
	h := newHarness(t)
	id, sessionToken, _ := h.createSession(t)

	rec := h.do(t, http.MethodPost, "/sessions/"+itoa(id)+"/queue/reorder", reqOpts{
		bearer: sessionToken,
		body:   reorderRequest{OrderedIDs: []int64{1}},
	})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("guest reorder: status %d, want 403", rec.Code)
	}
}

func TestHostCanReorderAndDeleteAnyItem(t *testing.T) {
	h := newHarness(t)
	id, sessionToken, hostToken := h.createSession(t)
	h.joinGuest(t, id, sessionToken, "device-a", "Alice")
	a := h.appendItem(t, id, sessionToken, "device-a", "Alice")
	b := h.appendItem(t, id, sessionToken, "device-a", "Alice")

	rec := h.do(t, http.MethodPost, "/sessions/"+itoa(id)+"/queue/reorder", reqOpts{
		bearer: hostToken,
		body:   reorderRequest{OrderedIDs: []int64{b.ID, a.ID}},
	})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("host reorder: status %d, want 204", rec.Code)
	}

	// Host deletes a guest's item (deviceUuid irrelevant for host).
	rec = h.do(t, http.MethodDelete, "/sessions/"+itoa(id)+"/queue/"+itoa(a.ID), reqOpts{bearer: hostToken})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("host delete any: status %d, want 204", rec.Code)
	}
}

func TestAppendStampsGuestID(t *testing.T) {
	h := newHarness(t)
	id, sessionToken, _ := h.createSession(t)
	guestID := h.joinGuest(t, id, sessionToken, "device-a", "Alice")

	item := h.appendItem(t, id, sessionToken, "device-a", "Alice")
	if item.GuestID == nil || *item.GuestID != guestID {
		t.Fatalf("appended item guestId = %v, want %d", item.GuestID, guestID)
	}
}

func TestHostTokenRejectedAsGuestToken(t *testing.T) {
	h := newHarness(t)
	id, _, hostToken := h.createSession(t)

	// Host token is valid for session-access endpoints (host role).
	rec := h.do(t, http.MethodGet, "/sessions/"+itoa(id), reqOpts{bearer: hostToken})
	if rec.Code != http.StatusOK {
		t.Fatalf("host reading session: status %d, want 200", rec.Code)
	}

	// A random token must not pass.
	rec = h.do(t, http.MethodGet, "/sessions/"+itoa(id), reqOpts{bearer: "garbage"})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("garbage token: status %d, want 403", rec.Code)
	}
}

func TestScoreRequiresHostToken(t *testing.T) {
	h := newHarness(t)
	id, sessionToken, hostToken := h.createSession(t)
	h.joinGuest(t, id, sessionToken, "device-a", "Alice")
	item := h.appendItem(t, id, sessionToken, "device-a", "Alice")

	rec := h.do(t, http.MethodPost, "/sessions/"+itoa(id)+"/queue/"+itoa(item.ID)+"/score",
		reqOpts{bearer: sessionToken, body: scoreRequest{Score: 91}})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("guest scoring: status %d, want 403", rec.Code)
	}

	rec = h.do(t, http.MethodPost, "/sessions/"+itoa(id)+"/queue/"+itoa(item.ID)+"/score",
		reqOpts{bearer: hostToken, body: scoreRequest{Score: 91}})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("host scoring: status %d, want 204", rec.Code)
	}
	if got := h.queue.Rows[item.ID]; got.Score == nil || *got.Score != 91 ||
		got.Status != "done" {
		t.Fatalf("score not recorded/marked done: %+v", got)
	}
}

func TestSearchRequiresAuth(t *testing.T) {
	h := newHarness(t)
	id, sessionToken, _ := h.createSession(t)
	_ = id

	rec := h.do(t, http.MethodGet, "/search?q=hello", reqOpts{})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("search no auth: status %d, want 401", rec.Code)
	}

	rec = h.do(t, http.MethodGet, "/search?q=hello", reqOpts{bearer: sessionToken})
	if rec.Code != http.StatusOK {
		t.Fatalf("search with session token: status %d, want 200", rec.Code)
	}
	rec = h.do(t, http.MethodGet, "/search?q=hello", reqOpts{bearer: h.login(t, "host", testUserPassword)})
	if rec.Code != http.StatusOK {
		t.Fatalf("search with user token: status %d, want 200", rec.Code)
	}
}

func TestEndSessionRequiresHostToken(t *testing.T) {
	h := newHarness(t)
	id, sessionToken, hostToken := h.createSession(t)

	rec := h.do(t, http.MethodPost, "/sessions/"+itoa(id)+"/end", reqOpts{bearer: sessionToken})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("guest ending session: status %d, want 403", rec.Code)
	}

	rec = h.do(t, http.MethodPost, "/sessions/"+itoa(id)+"/end", reqOpts{bearer: hostToken})
	if rec.Code != http.StatusOK {
		t.Fatalf("host ending session: status %d, want 200", rec.Code)
	}
	if sess, err := h.store.Get(t.Context(), id); err != nil || sess.Active() {
		t.Fatal("session should be ended")
	}
}

func TestSessionAccessAcceptsQueryToken(t *testing.T) {
	h := newHarness(t)
	id, sessionToken, _ := h.createSession(t)

	rec := h.do(t, http.MethodGet, "/sessions/"+itoa(id)+"?access_token="+sessionToken, reqOpts{})
	if rec.Code != http.StatusOK {
		t.Fatalf("query-token read: status %d body %s", rec.Code, rec.Body.String())
	}

	rec = h.do(t, http.MethodGet, "/sessions/"+itoa(id)+"?access_token=bogus", reqOpts{})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("bad query token: status %d, want 403", rec.Code)
	}
}
