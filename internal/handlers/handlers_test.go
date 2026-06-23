package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/caioeverest/orpheus/internal/realtime"
	"github.com/caioeverest/orpheus/internal/serverconfig"
	"github.com/caioeverest/orpheus/internal/usecase"
)

const testHostKey = "test-host-key"

type harness struct {
	engine *gin.Engine
	store  *fakeSessionStore
	queue  *fakeQueueRepo
	guests *fakeGuestRepo
	hub    *realtime.Hub
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	gin.SetMode(gin.TestMode)

	store := newFakeSessionStore()
	queue := newFakeQueueRepo()
	guests := newFakeGuestRepo()
	pushRepo := newFakePushRepo()
	hub := realtime.NewHub(queue, guests, store, nil, zap.NewNop())

	cfg := serverconfig.Config{HostKey: testHostKey, PublicURL: "https://orpheus.everest.codes"}
	authz := NewAuth(cfg, store)

	router := NewRouter(
		cfg,
		authz,
		usecase.NewCloudSession(store, store, store, hub),
		usecase.NewManageQueue(queue, hub),
		usecase.NewManageGuest(guests),
		usecase.NewSearchSongs(fakeSearcher{}, fakeMetadata{}),
		usecase.NewGetLeaderboard(queue),
		usecase.NewManagePush(guests, pushRepo),
		hub,
		zap.NewNop(),
	)

	engine := gin.New()
	router.Register(engine)
	return &harness{engine: engine, store: store, queue: queue, guests: guests, hub: hub}
}

type reqOpts struct {
	hostKey string
	bearer  string
	body    any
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
	if opts.hostKey != "" {
		req.Header.Set(hostKeyHeader, opts.hostKey)
	}
	if opts.bearer != "" {
		req.Header.Set("Authorization", "Bearer "+opts.bearer)
	}
	rec := httptest.NewRecorder()
	h.engine.ServeHTTP(rec, req)
	return rec
}

// createSession bootstraps a session and returns its id + tokens.
func (h *harness) createSession(t *testing.T) (int64, string, string) {
	t.Helper()
	rec := h.do(t, http.MethodPost, "/sessions", reqOpts{hostKey: testHostKey})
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

func TestCreateSessionRequiresHostKey(t *testing.T) {
	h := newHarness(t)

	rec := h.do(t, http.MethodPost, "/sessions", reqOpts{})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("no host key: status %d, want 401", rec.Code)
	}

	rec = h.do(t, http.MethodPost, "/sessions", reqOpts{hostKey: "wrong"})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("bad host key: status %d, want 401", rec.Code)
	}

	rec = h.do(t, http.MethodPost, "/sessions", reqOpts{hostKey: testHostKey})
	if rec.Code != http.StatusCreated {
		t.Fatalf("good host key: status %d, want 201", rec.Code)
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
	stored := h.store.hostHash[resp.SessionID]
	if stored == resp.HostToken || stored == "" {
		t.Fatalf("host token not hashed at rest: stored=%q", stored)
	}
}

func TestSubscribePushStoresOwnSubscription(t *testing.T) {
	h := newHarness(t)
	id, sessionToken, _ := h.createSession(t)
	guestID := h.joinGuest(t, id, sessionToken, "device-a", "Alice")

	body := pushSubscribeRequest{DeviceUUID: "device-a", Endpoint: "https://push/a"}
	body.Keys.P256dh = "p"
	body.Keys.Auth = "a"
	rec := h.do(t, http.MethodPost,
		"/sessions/"+itoa(id)+"/guests/"+itoa(guestID)+"/push",
		reqOpts{bearer: sessionToken, body: body})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("subscribe own: status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestSubscribePushRejectsAnotherGuest(t *testing.T) {
	h := newHarness(t)
	id, sessionToken, _ := h.createSession(t)
	h.joinGuest(t, id, sessionToken, "device-a", "Alice")
	bobID := h.joinGuest(t, id, sessionToken, "device-b", "Bob")

	// Alice's device tries to register a push subscription against Bob's guest id.
	body := pushSubscribeRequest{DeviceUUID: "device-a", Endpoint: "https://push/a"}
	body.Keys.P256dh = "p"
	body.Keys.Auth = "a"
	rec := h.do(t, http.MethodPost,
		"/sessions/"+itoa(id)+"/guests/"+itoa(bobID)+"/push",
		reqOpts{bearer: sessionToken, body: body})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("subscribe for another guest: status %d, want 403", rec.Code)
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
	if got := h.queue.rows[item.ID]; got.Score == nil || *got.Score != 91 ||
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
	rec = h.do(t, http.MethodGet, "/search?q=hello", reqOpts{hostKey: testHostKey})
	if rec.Code != http.StatusOK {
		t.Fatalf("search with host key: status %d, want 200", rec.Code)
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
	if _, err := h.store.GetActive(context.Background()); err == nil {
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
