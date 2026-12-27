package handlers

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/caioeverest/orpheus/internal/domain"
)

func (h *harness) appendRaw(t *testing.T, id int64, bearer string, body addQueueRequest) queueItemResponse {
	t.Helper()
	rec := h.do(t, http.MethodPost, "/sessions/"+itoa(id)+"/queue", reqOpts{bearer: bearer, body: body})
	if rec.Code != http.StatusCreated {
		t.Fatalf("append item: status %d body %s", rec.Code, rec.Body.String())
	}
	var resp queueItemResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode item: %v", err)
	}
	return resp
}

func TestHostAttributesSongToGuest(t *testing.T) {
	h := newHarness(t)
	id, sessionToken, hostToken := h.createSession(t)
	guestID := h.joinGuest(t, id, sessionToken, "device-a", "Amanda")

	item := h.appendRaw(t, id, hostToken, addQueueRequest{
		VideoID: "vid", Title: "t", SingerName: "ignored", GuestID: new(guestID),
	})
	if item.GuestID == nil || *item.GuestID != guestID {
		t.Fatalf("host append guestId = %v, want %d", item.GuestID, guestID)
	}
	if item.SingerName != "Amanda" {
		t.Errorf("singerName = %q, want the guest's name", item.SingerName)
	}
}

func TestPlaybackStaysWithinSession(t *testing.T) {
	h := newHarness(t)
	id, _, host := h.createSession(t)
	other, _, otherHost := h.createSession(t)
	item := h.appendRaw(t, other, otherHost, addQueueRequest{VideoID: "v1", SingerName: "Ana"})
	path := "/sessions/" + itoa(id) + "/queue/" + itoa(item.ID) + "/"

	for _, action := range []string{"play", "skip", "score"} {
		rec := h.do(t, http.MethodPost, path+action, reqOpts{bearer: host, body: scoreRequest{Score: 91}})
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404", action, rec.Code)
		}
	}
	if got := h.queue.Rows[item.ID]; got.Status != domain.StatusQueued || got.Score != nil {
		t.Errorf("another session's item changed: %+v", got)
	}
}

func TestHostUnknownGuestRejected(t *testing.T) {
	h := newHarness(t)
	id, _, hostToken := h.createSession(t)

	rec := h.do(t, http.MethodPost, "/sessions/"+itoa(id)+"/queue", reqOpts{
		bearer: hostToken,
		body:   addQueueRequest{VideoID: "vid", SingerName: "X", GuestID: new(int64(999))},
	})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown guest: status %d, want 404", rec.Code)
	}
}

func TestHostKeepsFreeTextSingerWithoutGuest(t *testing.T) {
	h := newHarness(t)
	id, _, hostToken := h.createSession(t)

	item := h.appendRaw(t, id, hostToken, addQueueRequest{
		VideoID: "vid", Title: "t", SingerName: "Bruno",
	})
	if item.GuestID != nil {
		t.Errorf("unattributed song must carry no guest, got %v", item.GuestID)
	}
	if item.SingerName != "Bruno" {
		t.Errorf("singerName = %q, want Bruno", item.SingerName)
	}
}

func TestGuestSharesSongWithOtherGuests(t *testing.T) {
	h := newHarness(t)
	id, sessionToken, _ := h.createSession(t)
	amanda := h.joinGuest(t, id, sessionToken, "device-a", "Amanda")
	caio := h.joinGuest(t, id, sessionToken, "device-b", "Caio")

	item := h.appendRaw(t, id, sessionToken, addQueueRequest{
		VideoID: "vid", Title: "t", SingerName: "Amanda", DeviceUUID: "device-a",
		CompanionGuestIDs: []int64{caio},
	})
	if item.GuestID == nil || *item.GuestID != amanda {
		t.Fatalf("guestId = %v, want %d", item.GuestID, amanda)
	}
	if len(item.CompanionGuestIDs) != 1 || item.CompanionGuestIDs[0] != caio {
		t.Fatalf("companionGuestIds = %v, want [%d]", item.CompanionGuestIDs, caio)
	}
	if item.SingerName != "Amanda"+domain.SingerJoin+"Caio" {
		t.Errorf("singerName = %q, want both singers", item.SingerName)
	}
}

func TestGuestCannotAttributeSongToSomeoneElse(t *testing.T) {
	h := newHarness(t)
	id, sessionToken, _ := h.createSession(t)
	amanda := h.joinGuest(t, id, sessionToken, "device-a", "Amanda")
	caio := h.joinGuest(t, id, sessionToken, "device-b", "Caio")

	item := h.appendRaw(t, id, sessionToken, addQueueRequest{
		VideoID: "vid", Title: "t", SingerName: "Amanda", DeviceUUID: "device-a",
		GuestID: new(caio),
	})
	if item.GuestID == nil || *item.GuestID != amanda {
		t.Fatalf("guestId = %v, want the caller %d", item.GuestID, amanda)
	}
}

func TestQueueRejectsSingersFromAnotherSession(t *testing.T) {
	h := newHarness(t)
	id, _, host := h.createSession(t)
	other, token, _ := h.createSession(t)
	guest := h.joinGuest(t, other, token, "device-a", "Amanda")
	for _, song := range []addQueueRequest{
		{VideoID: "v1", GuestID: &guest},
		{VideoID: "v2", SingerName: "Ana", CompanionGuestIDs: []int64{guest}},
	} {
		rec := h.do(t, http.MethodPost, "/sessions/"+itoa(id)+"/queue", reqOpts{bearer: host, body: song})
		if rec.Code != http.StatusNotFound {
			t.Errorf("status %d, want 404", rec.Code)
		}
	}
	if len(h.queue.Rows) != 0 {
		t.Fatal("unexpected queued songs")
	}
}

func TestSharedSongDropsRepeatsAndCapsAtMaxSingers(t *testing.T) {
	h := newHarness(t)
	id, sessionToken, _ := h.createSession(t)
	amanda := h.joinGuest(t, id, sessionToken, "device-a", "Amanda")
	others := make([]int64, 0, 5)
	for _, name := range []string{"Bia", "Caio", "Duda", "Edu", "Fabio"} {
		others = append(others, h.joinGuest(t, id, sessionToken, "device-"+name, name))
	}

	// The caller repeating itself as a companion is dropped, not rejected.
	item := h.appendRaw(t, id, sessionToken, addQueueRequest{
		VideoID: "vid", Title: "t", SingerName: "Amanda", DeviceUUID: "device-a",
		CompanionGuestIDs: []int64{amanda, others[0], others[0]},
	})
	if len(item.CompanionGuestIDs) != 1 || item.CompanionGuestIDs[0] != others[0] {
		t.Fatalf("companionGuestIds = %v, want [%d]", item.CompanionGuestIDs, others[0])
	}

	// Four companions plus the primary singer is the ceiling.
	item = h.appendRaw(t, id, sessionToken, addQueueRequest{
		VideoID: "vid", Title: "t", SingerName: "Amanda", DeviceUUID: "device-a",
		CompanionGuestIDs: others[:4],
	})
	if len(item.CompanionGuestIDs) != 4 {
		t.Fatalf("expected 4 companions, got %v", item.CompanionGuestIDs)
	}

	rec := h.do(t, http.MethodPost, "/sessions/"+itoa(id)+"/queue", reqOpts{
		bearer: sessionToken,
		body: addQueueRequest{
			VideoID: "vid", Title: "t", SingerName: "Amanda", DeviceUUID: "device-a",
			CompanionGuestIDs: others,
		},
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("six singers: status %d, want 400", rec.Code)
	}
}

func TestJoinClaimsUnattributedItems(t *testing.T) {
	h := newHarness(t)
	id, sessionToken, hostToken := h.createSession(t)

	host := h.appendRaw(t, id, hostToken, addQueueRequest{
		VideoID: "vid", Title: "t", SingerName: "Bruno",
	})
	if host.GuestID != nil {
		t.Fatalf("host item should start unattributed, got %v", host.GuestID)
	}

	bruno := h.joinGuest(t, id, sessionToken, "device-b", " bruno ")

	rec := h.do(t, http.MethodGet, "/sessions/"+itoa(id)+"/queue", reqOpts{bearer: sessionToken})
	if rec.Code != http.StatusOK {
		t.Fatalf("list queue: status %d body %s", rec.Code, rec.Body.String())
	}
	var list struct {
		Items []queueItemResponse `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode queue: %v", err)
	}
	if len(list.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(list.Items))
	}
	got := list.Items[0]
	if got.GuestID == nil || *got.GuestID != bruno {
		t.Fatalf("claimed guestId = %v, want %d", got.GuestID, bruno)
	}
}
