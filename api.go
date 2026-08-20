package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"

	"psychro-mix/internal/mix"
	"psychro-mix/internal/state"
)

// apiStateResponse is the JSON payload returned by POST /api/state.
type apiStateResponse struct {
	T    float64 `json:"t"`
	P    float64 `json:"p"`
	W    float64 `json:"w"`
	H    float64 `json:"h"`
	V    float64 `json:"v"`
	Twb  float64 `json:"twb"`
	Tdew float64 `json:"tdew"`
	Phi  float64 `json:"phi"`
	Error string `json:"error,omitempty"`
}

// apiMixResponse is the JSON payload returned by POST /api/mix.
type apiMixResponse struct {
	P    float64      `json:"p"`
	Tm   float64      `json:"tm"`
	Wm   float64      `json:"wm"`
	Hm   float64      `json:"hm"`
	Phim float64      `json:"phim"`
	A    state.Result `json:"a"`
	B    state.Result `json:"b"`
	Error string      `json:"error,omitempty"`
}

// handleState serves POST /api/state: it parses an Input document, derives
// the moist-air state and returns the table of W/h/v/Twb/Tdew/phi. Illegal
// input or out-of-model states return a JSON error body, never an empty table.
func handleState(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiStateResponse{Error: "method not allowed"})
		return
	}
	body, err := readBody(r, 1<<20)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiStateResponse{Error: err.Error()})
		return
	}
	var in state.Input
	if err := json.Unmarshal(body, &in); err != nil {
		writeJSON(w, http.StatusBadRequest, apiStateResponse{Error: "invalid JSON: " + err.Error()})
		return
	}
	res, err := state.Derive(in)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiStateResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, apiStateResponse{
		T: res.T, P: res.P, W: res.W, H: res.H, V: res.V,
		Twb: res.Twb, Tdew: res.Tdew, Phi: res.Phi,
	})
}

// handleMix serves POST /api/mix: it parses a MixIn document, mixes the two
// streams by dry-air mass weighting and returns the mixture state plus the
// two derived inlet states.
func handleMix(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiMixResponse{Error: "method not allowed"})
		return
	}
	body, err := readBody(r, 1<<20)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiMixResponse{Error: err.Error()})
		return
	}
	var in mix.MixIn
	if err := json.Unmarshal(body, &in); err != nil {
		writeJSON(w, http.StatusBadRequest, apiMixResponse{Error: "invalid JSON: " + err.Error()})
		return
	}
	res, err := mix.Mix(in)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiMixResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, apiMixResponse{
		P: res.P, Tm: res.Tm, Wm: res.Wm, Hm: res.Hm, Phim: res.Phim,
		A: res.A, B: res.B,
	})
}

// handleExample serves GET /api/example returning the bundled summer case so
// the page can load a working input with one click.
func handleExample(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	writeJSON(w, http.StatusOK, json.RawMessage(summerJSON))
}

// readBody reads at most max bytes from the request body.
func readBody(r *http.Request, max int64) ([]byte, error) {
	if r.Body == nil {
		return nil, fmt.Errorf("empty request body")
	}
	defer r.Body.Close()
	if r.ContentLength > max {
		return nil, fmt.Errorf("request body too large")
	}
	data, err := io.ReadAll(io.LimitReader(r.Body, max+1))
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	if int64(len(data)) > max {
		return nil, fmt.Errorf("request body too large")
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("empty request body")
	}
	return data, nil
}

// writeJSON encodes v as JSON into the response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

// jsonUnmarshal is a thin wrapper used by the CLI so the main file does not
// need to import encoding/json directly.
func jsonUnmarshal(data []byte, v any) error {
	return json.Unmarshal(data, v)
}

// fsSub returns the named subdirectory of an embedded filesystem.
func fsSub(fsys fs.FS, name string) (fs.FS, error) {
	return fs.Sub(fsys, name)
}
