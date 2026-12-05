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
	provided := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	if expected == "" || provided == "" || subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) != 1 {
		writeError(w, http.StatusUnauthorized, "unauthorized", "A valid migration token is required.")
		return
	}

	ctx, cancel := timeLimit(r)
	defer cancel()

	if err := migrations.Apply(ctx, api.db); err != nil {
		writeError(w, http.StatusInternalServerError, "migration_failed", "Database migration failed. Check application logs for details.")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("{\"status\":\"migration_applied\"}\n"))
}
