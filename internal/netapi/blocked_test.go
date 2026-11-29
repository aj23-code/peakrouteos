package netapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func (e *env) block(mac, body string) *httptest.ResponseRecorder {
	e.t.Helper()
	req := httptest.NewRequest(http.MethodPut, "/x", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("mac", mac)
	rec := httptest.NewRecorder()
	e.api.HandleBlockDevice(rec, req)
	return rec
}

func TestBlockingADeviceStagesItAndUnblockingTakesItOutAgain(t *testing.T) {
	e := standard(t)
	rec := e.block("A8-BB-CC-00-00-01", `{"blocked":true,"name":"  Alec's iPhone  "}`)
	r := decodeInto[blockedResponse](t, rec)
	if rec.Code != http.StatusOK || len(r.Devices) != 1 || r.Devices[0].MAC != "a8:bb:cc:00:00:01" || r.Devices[0].Name != "Alec's iPhone" || r.Devices[0].Pending != "added" {
		t.Fatalf("%d %+v", rec.Code, r)
	}
	if len(e.mgr.NetworkConfig().BlockedDevices) != 0 {
		t.Fatal("the active configuration changed: blocking must only stage")
	}
	changes := e.mgr.StagedChanges()
	if len(changes) != 1 || changes[0].New != "blocked" || !strings.Contains(changes[0].Label, "Alec's iPhone") {
		t.Fatalf("%+v", changes)
	}
	// twice is once; unblocking before the commit leaves nothing to commit
	e.block("a8:bb:cc:00:00:01", `{"blocked":true}`)
	if d, _ := e.mgr.StagedNetworkConfig(); len(d.BlockedDevices) != 1 {
		t.Fatalf("%+v", d.BlockedDevices)
	}
	e.block("a8:bb:cc:00:00:01", `{"blocked":false}`)
	if len(e.mgr.StagedChanges()) != 0 {
		t.Fatalf("%+v", e.mgr.StagedChanges())
	}
	// committed, then unblocked in the draft: said so; blocked again: nothing left to commit, the name as it was
	e.block("a8:bb:cc:00:00:01", `{"blocked":true,"name":"Phone"}`)
	if err := e.mgr.CommitNetwork(); err != nil {
		t.Fatal(err)
	}
	r = decodeInto[blockedResponse](t, e.block("a8:bb:cc:00:00:01", `{"blocked":false}`))
	if len(r.Devices) != 1 || r.Devices[0].Pending != "removed" {
		t.Fatalf("%+v", r)
	}
	r = decodeInto[blockedResponse](t, e.block("a8:bb:cc:00:00:01", `{"blocked":true,"name":"another name"}`))
	if len(r.Devices) != 1 || r.Devices[0].Pending != "" || r.Devices[0].Name != "Phone" || len(e.mgr.StagedChanges()) != 0 {
		t.Fatalf("%+v %+v", r, e.mgr.StagedChanges())
	}
	if got := decodeInto[blockedResponse](t, e.get(e.api.HandleBlocked)); len(got.Devices) != 1 || !got.Editable {
		t.Fatalf("%+v", got)
	}
	// what is wrong is refused; a long name with control characters is cleaned, not refused
	for mac, body := range map[string]string{"nonsense": `{"blocked":true}`, "a8:bb:cc:00:00:02": `{}`} {
		if rec := e.block(mac, body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s %s: %d", mac, body, rec.Code)
		}
	}
	r = decodeInto[blockedResponse](t, e.block("a8:bb:cc:00:00:03", `{"blocked":true,"name":"a\n`+strings.Repeat("b", 100)+`"}`))
	if last := r.Devices[len(r.Devices)-1]; len(last.Name) != 64 || strings.Contains(last.Name, "\n") {
		t.Errorf("%q", last.Name)
	}
}
