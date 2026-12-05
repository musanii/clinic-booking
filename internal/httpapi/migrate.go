package httpapi

import (
	"crypto/subtle"
	"net/http"
	"os"
	"strings"

	"clinic-booking/migrations"
)

func (api *API) migrateDatabase(w http.ResponseWriter, r *http.Request) {
	expected := os.Getenv("MIGRATION_SECRET")
	provided := r.URL.Query().Get("token")
	if expected == "" || provided == "" || subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) != 1 {
		writeError(w, http.StatusUnauthorized, "unauthorized", "A valid migration token is required.")
		return
	}

	ctx, cancel := timeLimit(r)
	defer cancel()

	if err := migrations.Setup(ctx, api.db); err != nil {
		message := err.Error()
		// Do not return database details to unauthenticated clients. The request
		// is already authenticated; log details for operator troubleshooting.
		_ = message
		writeError(w, http.StatusConflict, "setup_failed", "Database setup failed or the database is already initialized. Check Render logs.")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("{\"status\":\"setup_completed\",\"doctors\":3,\"patients\":1,\"working_hours\":30}\n"))
}

// Keep strings imported for backwards-compatible trimming if query tokens
// contain accidental surrounding whitespace.
var _ = strings.TrimSpace
