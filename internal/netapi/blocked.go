package netapi

import (
	"errors"
	"net/http"
	"strings"
	"unicode"

	"peakroute/internal/config"
)

// BlockedDevice is a blocked device as a page sees it: from the draft, with what the draft changes about it.
type BlockedDevice struct {
	MAC     string `json:"mac"`
	Name    string `json:"name,omitempty"`
	Pending string `json:"pending,omitempty"` // "added": blocked once committed; "removed": unblocked once committed
}

type blockedResponse struct {
	Devices  []BlockedDevice `json:"devices"`
	Editable bool            `json:"editable"`
}

func (a *API) blockedView() blockedResponse {
	active := a.Manager.NetworkConfig()
	draft, ok := a.Manager.StagedNetworkConfig()
	if !ok {
		draft = active
	}
	resp := blockedResponse{Devices: []BlockedDevice{}, Editable: a.editable()}
	for _, b := range draft.BlockedDevices {
		d := BlockedDevice{MAC: b.MAC, Name: b.Name}
		if !active.IsBlocked(b.MAC) {
			d.Pending = "added"
		}
		resp.Devices = append(resp.Devices, d)
	}
	for _, b := range active.BlockedDevices {
		if !draft.IsBlocked(b.MAC) {
			resp.Devices = append(resp.Devices, BlockedDevice{MAC: b.MAC, Name: b.Name, Pending: "removed"})
		}
	}
	return resp
}

// HandleBlocked: GET /api/v1/blocked lists the blocked devices.
func (a *API) HandleBlocked(w http.ResponseWriter, r *http.Request) {
	if !allowMethods(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, a.blockedView())
}

// HandleBlockDevice: PUT /api/v1/clients/{mac}/block {"blocked": true, "name": "..."} blocks or unblocks a device in the draft.
func (a *API) HandleBlockDevice(w http.ResponseWriter, r *http.Request) {
	if !allowMethods(w, r, http.MethodPut) {
		return
	}
	if !a.requireEditable(w) {
		return
	}
	mac, ok := config.NormalizeMAC(r.PathValue("mac"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "that is not a hardware address"})
		return
	}
	var req struct {
		Blocked *bool  `json:"blocked"`
		Name    string `json:"name"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req.Blocked == nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: `say whether it is "blocked"`})
		return
	}
	// the name is only for people: shortened and cleaned, never a reason to refuse
	name := []rune(strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, req.Name)))
	if len(name) > 64 {
		name = name[:64]
	}
	active := a.Manager.NetworkConfig() // read first: the draft is edited under the manager's lock
	err := a.Manager.StageNetwork(func(c *config.NetworkConfig) error {
		var keep []config.BlockedDevice
		had := false
		for _, b := range c.BlockedDevices {
			if b.MAC == mac {
				had = true
				if !*req.Blocked {
					continue
				}
			}
			keep = append(keep, b)
		}
		if *req.Blocked && !had {
			// blocked again before the removal was committed: as it is running, so that nothing is left to commit
			entry := config.BlockedDevice{MAC: mac, Name: string(name)}
			for _, b := range active.BlockedDevices {
				if b.MAC == mac {
					entry = b
				}
			}
			keep = append(keep, entry)
		}
		c.BlockedDevices = keep
		return ownedErrorsOrNil(c.Validate(), "blocked_devices")
	})
	var ve config.ValidationError
	if errors.As(err, &ve) {
		fieldErrors(w, http.StatusBadRequest, "The device cannot be blocked: "+ve.Error(), ve)
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorBody{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, a.blockedView())
}
