package handlers

import (
	"context"
	"crypto/sha256"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/FUNKe-a/fun_list/internal/auth"
	"github.com/FUNKe-a/fun_list/internal/db/model"
	"golang.org/x/crypto/bcrypt"
)

const refreshCookiePath = "/api/auth"

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email,omitempty"` // register only
}

// userResponse is what login, register and /me return, so Vue knows who is
// logged in (it can't read the HttpOnly cookies itself).
type userResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

// POST /api/auth/register   {"username", "password", "email"?}
func (h *Handler) HandleRegister(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if err := readJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	in.Username = strings.TrimSpace(in.Username)
	in.Email = strings.TrimSpace(in.Email)

	var errs []string
	if len(in.Username) < 3 {
		errs = append(errs, "Username must be at least 3 characters.")
	}
	if len(in.Password) < 8 {
		errs = append(errs, "Password must be at least 8 characters.")
	}
	if len(in.Password) > 72 { // bcrypt ignores everything past 72 bytes
		errs = append(errs, "Password must be at most 72 characters.")
	}
	if len(errs) > 0 {
		writeErrors(w, errs)
		return
	}

	passHash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "server error")
		return
	}

	var email *string
	if in.Email != "" {
		email = &in.Email
	}
	user, err := h.Queries.CreateUser(r.Context(), model.CreateUserParams{
		Username:     in.Username,
		Email:        email,
		PasswordHash: string(passHash),
	})
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			writeError(w, http.StatusConflict, "username already taken")
			return
		}
		slog.Error("create user", "error", err)
		writeError(w, http.StatusInternalServerError, "could not create user")
		return
	}

	if err := h.startSession(r.Context(), w, user.UserID, user.Username, user.Role); err != nil {
		slog.Error("start session", "error", err)
		writeError(w, http.StatusInternalServerError, "could not start session")
		return
	}
	writeJSON(w, http.StatusCreated, userResponse{user.UserID, user.Username, user.Role})
}

// POST /api/auth/login   {"username", "password"}
func (h *Handler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if err := readJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	dbUser, err := h.Queries.GetUserByUsername(r.Context(), strings.TrimSpace(in.Username))
	if err != nil {
		// Same message as a wrong password, so usernames can't be probed.
		writeError(w, http.StatusUnauthorized, "incorrect username or password")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(dbUser.PasswordHash), []byte(in.Password)) != nil {
		writeError(w, http.StatusUnauthorized, "incorrect username or password")
		return
	}

	// Logging in again on this device: drop the previous refresh token.
	if rc, err := r.Cookie("refresh_token"); err == nil && rc.Value != "" {
		old := sha256.Sum256([]byte(rc.Value))
		_ = h.Queries.DeleteRefreshToken(r.Context(), old[:])
	}

	if err := h.startSession(r.Context(), w, dbUser.UserID, dbUser.Username, dbUser.Role); err != nil {
		slog.Error("start session", "error", err)
		writeError(w, http.StatusInternalServerError, "could not start session")
		return
	}
	writeJSON(w, http.StatusOK, userResponse{dbUser.UserID, dbUser.Username, dbUser.Role})
}

// POST /api/auth/refresh
// Rotates the refresh token and issues a new access token.
// Vue calls this automatically when any request gets a 401.
func (h *Handler) HandleRefresh(w http.ResponseWriter, r *http.Request) {
	rc, err := r.Cookie("refresh_token")
	if err != nil || rc.Value == "" {
		writeError(w, http.StatusUnauthorized, "missing refresh token")
		return
	}

	now := time.Now()
	newRefresh := auth.CreateRef()
	nHash := sha256.Sum256([]byte(newRefresh))
	oHash := sha256.Sum256([]byte(rc.Value))

	row, err := h.Queries.RotateToken(r.Context(), model.RotateTokenParams{
		NewHash: nHash[:],
		OldHash: oHash[:],
		Now:     now.Unix(),
	})
	if err != nil {
		clearAuthCookies(w)
		writeError(w, http.StatusUnauthorized, "invalid or expired refresh token")
		return
	}

	user, err := h.Queries.GetUserByUserID(r.Context(), row.UserID)
	if err != nil {
		clearAuthCookies(w)
		writeError(w, http.StatusUnauthorized, "user no longer exists")
		return
	}
	access, err := h.Tokens.IssueAcc(strconv.FormatInt(user.UserID, 10), user.Username, user.Role)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to issue access token")
		return
	}

	setAuthCookie(w, "access_token", access, now.Add(h.Tokens.AccTTL()), "/")
	setAuthCookie(w, "refresh_token", newRefresh, time.Unix(row.ExpiresAt, 0), refreshCookiePath)
	writeJSON(w, http.StatusOK, userResponse{user.UserID, user.Username, user.Role})
}

// POST /api/auth/logout
func (h *Handler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	if rc, err := r.Cookie("refresh_token"); err == nil && rc.Value != "" {
		hash := sha256.Sum256([]byte(rc.Value))
		_ = h.Queries.DeleteRefreshToken(r.Context(), hash[:])
	}
	clearAuthCookies(w)
	w.WriteHeader(http.StatusNoContent)
}

// GET /api/auth/me   (behind ValidateToken)
// Vue calls this on startup to find out whether someone is logged in.
func (h *Handler) HandleMe(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r)
	id, _ := strconv.ParseInt(c.Subject, 10, 64)
	writeJSON(w, http.StatusOK, userResponse{id, c.Name, c.Role})
}

func (h *Handler) startSession(ctx context.Context, w http.ResponseWriter, userID int64, name, role string) error {
	now := time.Now()

	access, err := h.Tokens.IssueAcc(strconv.FormatInt(userID, 10), name, role)
	if err != nil {
		return err
	}

	refresh := auth.CreateRef()
	hash := sha256.Sum256([]byte(refresh))
	res, err := h.Queries.CreateRefreshToken(ctx, model.CreateRefreshTokenParams{
		TokenHash: hash[:],
		UserID:    userID,
		IssuedAt:  now.Unix(),
		ExpiresAt: now.Add(h.Tokens.RefTTL()).Unix(),
	})
	if err != nil {
		return errors.Join(errors.New("store refresh token"), err)
	}

	setAuthCookie(w, "access_token", access, now.Add(h.Tokens.AccTTL()), "/")
	setAuthCookie(w, "refresh_token", refresh, time.Unix(res.ExpiresAt, 0), refreshCookiePath)
	return nil
}

func setAuthCookie(w http.ResponseWriter, name, value string, expires time.Time, path string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Expires:  expires,
	})
}

// clearAuthCookies deletes both cookies. The path must match the one they
// were set with, or the browser keeps them.
func clearAuthCookies(w http.ResponseWriter) {
	for name, path := range map[string]string{
		"access_token":  "/",
		"refresh_token": refreshCookiePath,
	} {
		http.SetCookie(w, &http.Cookie{
			Name:     name,
			Value:    "",
			Path:     path,
			MaxAge:   -1,
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteLaxMode,
		})
	}
}
