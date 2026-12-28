package handlers

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestJoinGuestRejectsDuplicateName(t *testing.T) {
	h := newHarness(t)
	id, sessionToken, _ := h.createSession(t)
	h.joinGuest(t, id, sessionToken, "device-a", "Alice")

	rec := h.do(t, http.MethodPost, "/sessions/"+itoa(id)+"/guests", reqOpts{
		bearer: sessionToken,
		// Different device, same name up to case and surrounding space.
		body: joinGuestRequest{DeviceUUID: "device-b", Name: "  alice "},
	})
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate name: status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestJoinGuestAllowsSameDeviceToRename(t *testing.T) {
	h := newHarness(t)
	id, sessionToken, _ := h.createSession(t)
	h.joinGuest(t, id, sessionToken, "device-a", "Alice")

	rec := h.do(t, http.MethodPost, "/sessions/"+itoa(id)+"/guests", reqOpts{
		bearer: sessionToken,
		body:   joinGuestRequest{DeviceUUID: "device-a", Name: "Alice"},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("re-join same device: status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestResolveGuestByDevice(t *testing.T) {
	h := newHarness(t)
	id, sessionToken, _ := h.createSession(t)
	h.joinGuest(t, id, sessionToken, "device-a", "Alice")

	rec := h.do(t, http.MethodGet,
		"/sessions/"+itoa(id)+"/guests/me?deviceUuid=device-a", reqOpts{bearer: sessionToken})
	if rec.Code != http.StatusOK {
		t.Fatalf("resolve guest: status %d body %s", rec.Code, rec.Body.String())
	}
	var got guestResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode guest: %v", err)
	}
	if got.Name != "Alice" || got.DeviceUUID != "device-a" {
		t.Fatalf("unexpected guest: %+v", got)
	}

	rec = h.do(t, http.MethodGet,
		"/sessions/"+itoa(id)+"/guests/me?deviceUuid=device-unknown", reqOpts{bearer: sessionToken})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown device: status %d body %s", rec.Code, rec.Body.String())
	}
}
