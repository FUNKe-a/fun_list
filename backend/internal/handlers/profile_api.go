package handlers

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"

	"github.com/FUNKe-a/fun_list/internal/db/model"
	"golang.org/x/crypto/bcrypt"
)

// validatePassword is shared by register and change-password.
func validatePassword(pw string) []string {
	var errs []string
	if len(pw) < 8 {
		errs = append(errs, "Password must be at least 8 characters.")
	}
	if len(pw) > 72 { // bcrypt ignores everything past 72 bytes
		errs = append(errs, "Password must be at most 72 characters.")
	}
	return errs
}

// GET /api/me   (ValidateToken)
// The logged-in user's profile: {user_id, username, email, role}.
// The role comes from the database, so it's current even if the access
// token still carries an older one.
func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	profile, err := h.Queries.GetProfile(r.Context(), userIDFrom(claimsFrom(r)))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusUnauthorized, "user no longer exists")
			return
		}
		slog.Error("get profile", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, profile)
}

// GET /api/me/comments?page=1&page_size=10   (ValidateToken)
// The logged-in user's reviews, newest first, each with its media_title.
// Returns {"items": [...], "total": N, "page": 1, "page_size": 10}.
func (h *Handler) ListMyComments(w http.ResponseWriter, r *http.Request) {
	page, pageSize, ok := parsePaging(w, r)
	if !ok {
		return
	}
	userID := userIDFrom(claimsFrom(r))

	total, err := h.Queries.CountUserComments(r.Context(), userID)
	if err != nil {
		slog.Error("count user comments", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	rows, err := h.Queries.ListUserComments(r.Context(), model.ListUserCommentsParams{
		UserID:   userID,
		PageSize: pageSize,
		Offset:   (page - 1) * pageSize,
	})
	if err != nil {
		slog.Error("list user comments", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if rows == nil {
		rows = []model.ListUserCommentsRow{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items":     rows,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// PUT /api/me/password   {"current_password", "new_password"}   (ValidateToken)
// Logs the user out on every other device (all refresh tokens are dropped)
// and starts a fresh session here, so this browser stays logged in.
func (h *Handler) PutMyPassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.Queries.GetUserByUserID(r.Context(), userIDFrom(claimsFrom(r)))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusUnauthorized, "user no longer exists")
			return
		}
		slog.Error("get user", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.CurrentPassword)) != nil {
		writeErrors(w, []string{"Current password is incorrect."})
		return
	}
	if errs := validatePassword(in.NewPassword); len(errs) > 0 {
		writeErrors(w, errs)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "server error")
		return
	}

	// New password and "log out everywhere" happen together or not at all.
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		slog.Error("begin tx", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to change password")
		return
	}
	defer tx.Rollback() // no-op after Commit
	q := h.Queries.WithTx(tx)

	if err := q.UpdatePassword(r.Context(), model.UpdatePasswordParams{
		PasswordHash: string(hash),
		UserID:       user.UserID,
	}); err != nil {
		slog.Error("update password", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to change password")
		return
	}
	if err := q.DeleteUserRefreshTokens(r.Context(), user.UserID); err != nil {
		slog.Error("delete refresh tokens", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to change password")
		return
	}
	if err := tx.Commit(); err != nil {
		slog.Error("commit password change", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to change password")
		return
	}

	if err := h.startSession(r.Context(), w, user.UserID, user.Username, user.Role); err != nil {
		slog.Error("start session", "error", err)
		writeError(w, http.StatusInternalServerError, "password changed, but please log in again")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
