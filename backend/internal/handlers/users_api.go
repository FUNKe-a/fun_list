package handlers

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"

	"github.com/FUNKe-a/fun_list/internal/db/model"
)

// The roles a user can have, lowest to highest. Must match the CHECK in the
// app_users table.
var roles = []string{"user", "moderator", "admin"}

// GET /api/users?page=1&page_size=20&q=   (admin only)
// Returns {"items": [...], "total": N, "page": 1, "page_size": 20}.
// q filters by username or email.
func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	page, pageSize, ok := parsePaging(w, r)
	if !ok {
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))

	total, err := h.Queries.CountUsers(r.Context(), q)
	if err != nil {
		slog.Error("count users", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	users, err := h.Queries.ListUsersPage(r.Context(), model.ListUsersPageParams{
		Q:        q,
		PageSize: pageSize,
		Offset:   (page - 1) * pageSize,
	})
	if err != nil {
		slog.Error("list users", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if users == nil {
		users = []model.ListUsersPageRow{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items":     users,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// PUT /api/users/{id}/role   {"role": "user" | "moderator" | "admin"}   (admin only)
//
// The new role is in the user's access token from their next refresh,
// i.e. within the access token lifetime (10 minutes).
func (h *Handler) PutUserRole(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	var in struct {
		Role string `json:"role"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !slices.Contains(roles, in.Role) {
		writeErrors(w, []string{"Role must be one of: " + strings.Join(roles, ", ") + "."})
		return
	}

	// An admin demoting themselves could leave nobody able to undo it.
	if id == userIDFrom(claimsFrom(r)) {
		writeError(w, http.StatusConflict, "you can't change your own role")
		return
	}

	user, err := h.Queries.UpdateUserRole(r.Context(), model.UpdateUserRoleParams{
		Role:   in.Role,
		UserID: id,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}
		slog.Error("update user role", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to update role")
		return
	}
	writeJSON(w, http.StatusOK, user)
}
