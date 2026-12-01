package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
)

// writeJSON sends v as JSON with the given status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// writeError sends {"error": msg}. Vue can show err.error to the user.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// writeErrors sends {"errors": [...]} for validation problems (422).
func writeErrors(w http.ResponseWriter, errs []string) {
	writeJSON(w, http.StatusUnprocessableEntity, map[string][]string{"errors": errs})
}

// readJSON decodes a JSON request body into dst, capped at 1 MB.
func readJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return errors.New("invalid JSON body")
	}
	return nil
}
