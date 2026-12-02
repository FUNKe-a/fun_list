package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/FUNKe-a/fun_list/internal/auth"
	"github.com/FUNKe-a/fun_list/internal/db/model"
	_ "modernc.org/sqlite"
)

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return id, true
}

// userIDFrom returns the logged-in user's id from the token claims.
func userIDFrom(c *auth.Claims) int64 {
	id, _ := strconv.ParseInt(c.Subject, 10, 64)
	return id
}

func isStaff(c *auth.Claims) bool {
	return c.Role == "moderator" || c.Role == "admin"
}

func isFKError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "FOREIGN KEY constraint failed")
}

// parsePaging reads ?page=1&page_size=20 (page is 1-based).
func parsePaging(w http.ResponseWriter, r *http.Request) (page, pageSize int64, ok bool) {
	q := r.URL.Query()
	page, pageSize = 1, 20

	if v := q.Get("page"); v != "" {
		p, err := strconv.ParseInt(v, 10, 64)
		if err != nil || p < 1 {
			writeError(w, http.StatusBadRequest, "invalid page")
			return 0, 0, false
		}
		page = p
	}
	if v := q.Get("page_size"); v != "" {
		s, err := strconv.ParseInt(v, 10, 64)
		if err != nil || s < 1 {
			writeError(w, http.StatusBadRequest, "invalid page_size")
			return 0, 0, false
		}
		pageSize = min(s, 100)
	}
	// Keep (page-1)*pageSize from overflowing on silly inputs like page=9e18
	if page > math.MaxInt64/pageSize {
		writeError(w, http.StatusBadRequest, "invalid page")
		return 0, 0, false
	}
	return page, pageSize, true
}

// ---------------------------------------------------------------------------
// Comments
// ---------------------------------------------------------------------------

// commentInput is what clients may send. user_id and media_id are NOT taken
// from an update body: the owner comes from the token, the media can't change.
type commentInput struct {
	MediaID int64  `json:"media_id"`
	Content string `json:"content"`
	Rating  int64  `json:"rating"`
}

func (in *commentInput) validate(requireMedia bool) []string {
	var errs []string
	in.Content = strings.TrimSpace(in.Content)
	if requireMedia && in.MediaID <= 0 {
		errs = append(errs, "media_id is required.")
	}
	if in.Content == "" {
		errs = append(errs, "Comment cannot be empty.")
	}
	if utf8.RuneCountInString(in.Content) > 2000 {
		errs = append(errs, "Comment can be at most 2000 characters.")
	}
	if in.Rating < 1 || in.Rating > 10 {
		errs = append(errs, "Rating must be between 1 and 10.")
	}
	return errs
}

// GET /api/comments/{id}
func (h *Handler) GetComment(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	comm, err := h.Queries.GetComment(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "comment not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, comm)
}

// GET /api/comments?media_id=1&before=0&page_size=20
// Returns {"comments": [...], "next_before": <id or null>}.
// For the next page, call again with before=next_before.
func (h *Handler) ListComments(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	mediaID, err := strconv.ParseInt(q.Get("media_id"), 10, 64)
	if err != nil || mediaID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid media_id")
		return
	}

	before := int64(math.MaxInt64) // first page
	if v := q.Get("before"); v != "" && v != "0" {
		if before, err = strconv.ParseInt(v, 10, 64); err != nil || before <= 0 {
			writeError(w, http.StatusBadRequest, "invalid before")
			return
		}
	}

	pageSize := int64(20)
	if v := q.Get("page_size"); v != "" {
		if pageSize, err = strconv.ParseInt(v, 10, 64); err != nil || pageSize < 1 {
			writeError(w, http.StatusBadRequest, "invalid page_size")
			return
		}
	}
	pageSize = min(pageSize, 100)

	rows, err := h.Queries.ListMediaComments(r.Context(), model.ListMediaCommentsParams{
		MediaID:  mediaID,
		Before:   before,
		PageSize: pageSize,
	})
	if err != nil {
		slog.Error("list comments", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if rows == nil {
		rows = []model.ListMediaCommentsRow{} // send [] instead of null
	}

	var next *int64
	if int64(len(rows)) == pageSize {
		last := rows[len(rows)-1].CommentID
		next = &last
	}
	writeJSON(w, http.StatusOK, map[string]any{"comments": rows, "next_before": next})
}

// POST /api/comments   {"media_id", "content", "rating"}   (ValidateToken)
func (h *Handler) PostComment(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r)

	var in commentInput
	if err := readJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if errs := in.validate(true); len(errs) > 0 {
		writeErrors(w, errs)
		return
	}

	comm, err := h.Queries.CreateComment(r.Context(), model.CreateCommentParams{
		UserID:  userIDFrom(c),
		MediaID: in.MediaID,
		Content: in.Content,
		Rating:  in.Rating,
	})
	if err != nil {
		if isFKError(err) {
			writeError(w, http.StatusUnprocessableEntity, "media does not exist")
			return
		}
		slog.Error("create comment", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to create comment")
		return
	}

	// Same shape as GET/list, so Vue can drop it straight into the list.
	w.Header().Set("Location", fmt.Sprintf("/api/comments/%d", comm.CommentID))
	writeJSON(w, http.StatusCreated, model.GetCommentRow{
		CommentID: comm.CommentID,
		UserID:    comm.UserID,
		MediaID:   comm.MediaID,
		Content:   comm.Content,
		Rating:    comm.Rating,
		CreatedAt: comm.CreatedAt,
		Username:  c.Name,
	})
}

// PUT /api/comments/{id}   {"content", "rating"}   (ValidateToken, owner only)
func (h *Handler) PutComment(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r)
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	existing, err := h.Queries.GetComment(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "comment not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if existing.UserID != userIDFrom(c) {
		writeError(w, http.StatusForbidden, "you can only edit your own comments")
		return
	}

	var in commentInput
	if err := readJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if errs := in.validate(false); len(errs) > 0 {
		writeErrors(w, errs)
		return
	}

	comm, err := h.Queries.UpdateComment(r.Context(), model.UpdateCommentParams{
		Content:   in.Content,
		Rating:    in.Rating,
		CommentID: id,
	})
	if err != nil {
		slog.Error("update comment", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to update comment")
		return
	}

	existing.Content = comm.Content
	existing.Rating = comm.Rating
	writeJSON(w, http.StatusOK, existing)
}

// DELETE /api/comments/{id}   (ValidateToken; owner, moderator or admin)
func (h *Handler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r)
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	comm, err := h.Queries.GetComment(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "comment not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if !isStaff(c) && comm.UserID != userIDFrom(c) {
		writeError(w, http.StatusForbidden, "you can only delete your own comments")
		return
	}

	if err := h.Queries.DeleteComment(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete comment")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------------------------------------------------------------------------
// Directors  (bodies decode straight into the model params)
// ---------------------------------------------------------------------------

func validateDirector(name *string, born, died *int64) []string {
	var errs []string
	*name = strings.TrimSpace(*name)
	if *name == "" {
		errs = append(errs, "Name is required.")
	}
	if born != nil && died != nil && *died < *born {
		errs = append(errs, "Date of death can't be before date of birth.")
	}
	return errs
}

// GET /api/directors/{id}
func (h *Handler) GetDirector(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	director, err := h.Queries.GetDirector(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "director not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, director)
}

// GET /api/directors?page=1&page_size=20
// Returns {"items": [...], "total": N, "page": 1, "page_size": 20}.
func (h *Handler) ListDirectors(w http.ResponseWriter, r *http.Request) {
	page, pageSize, ok := parsePaging(w, r)
	if !ok {
		return
	}

	total, err := h.Queries.CountDirectors(r.Context())
	if err != nil {
		slog.Error("count directors", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	directors, err := h.Queries.ListDirectors(r.Context(), model.ListDirectorsParams{
		PageSize: pageSize,
		Offset:   (page - 1) * pageSize,
	})
	if err != nil {
		slog.Error("list directors", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if directors == nil {
		directors = []model.Director{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items":     directors,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// POST /api/directors   {"name", "date_of_birth"?, "date_of_death"?, "biography"?}
func (h *Handler) PostDirector(w http.ResponseWriter, r *http.Request) {
	var params model.CreateDirectorParams
	if err := readJSON(w, r, &params); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if errs := validateDirector(&params.Name, params.DateOfBirth, params.DateOfDeath); len(errs) > 0 {
		writeErrors(w, errs)
		return
	}

	director, err := h.Queries.CreateDirector(r.Context(), params)
	if err != nil {
		slog.Error("create director", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to create director")
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/api/directors/%d", director.DirectorID))
	writeJSON(w, http.StatusCreated, director)
}

// PUT /api/directors/{id}   full object (missing optional fields become null)
func (h *Handler) PutDirector(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var params model.UpdateDirectorParams
	if err := readJSON(w, r, &params); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	params.DirectorID = id // the URL wins over any id in the body
	if errs := validateDirector(&params.Name, params.DateOfBirth, params.DateOfDeath); len(errs) > 0 {
		writeErrors(w, errs)
		return
	}

	director, err := h.Queries.UpdateDirector(r.Context(), params)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "director not found")
			return
		}
		slog.Error("update director", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to update director")
		return
	}
	writeJSON(w, http.StatusOK, director)
}

// DELETE /api/directors/{id}
func (h *Handler) DeleteDirector(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.Queries.DeleteDirector(r.Context(), id); err != nil {
		if isFKError(err) {
			writeError(w, http.StatusConflict, "director still has media; delete or reassign it first")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete director")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------------------------------------------------------------------------
// Media  (bodies decode straight into the model params)
// ---------------------------------------------------------------------------

func validateMedia(title *string, directorID int64) []string {
	var errs []string
	*title = strings.TrimSpace(*title)
	if *title == "" {
		errs = append(errs, "Title is required.")
	}
	if directorID <= 0 {
		errs = append(errs, "director_id is required.")
	}
	return errs
}

// GET /api/media/{id}
func (h *Handler) GetMedia(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	media, err := h.Queries.GetMedia(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "media not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, media)
}

// GET /api/media?page=1&page_size=20
// Returns {"items": [...], "total": N, "page": 1, "page_size": 20}.
func (h *Handler) ListMedia(w http.ResponseWriter, r *http.Request) {
	page, pageSize, ok := parsePaging(w, r)
	if !ok {
		return
	}

	total, err := h.Queries.CountMedia(r.Context())
	if err != nil {
		slog.Error("count media", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	media, err := h.Queries.ListMedia(r.Context(), model.ListMediaParams{
		PageSize: pageSize,
		Offset:   (page - 1) * pageSize,
	})
	if err != nil {
		slog.Error("list media", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if media == nil {
		media = []model.Medium{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items":     media,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// POST /api/media   {"title", "director_id", "released_at"?, "synopsis"?}
func (h *Handler) PostMedia(w http.ResponseWriter, r *http.Request) {
	var params model.CreateMediaParams
	if err := readJSON(w, r, &params); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if errs := validateMedia(&params.Title, params.DirectorID); len(errs) > 0 {
		writeErrors(w, errs)
		return
	}

	media, err := h.Queries.CreateMedia(r.Context(), params)
	if err != nil {
		if isFKError(err) {
			writeError(w, http.StatusUnprocessableEntity, "director does not exist")
			return
		}
		slog.Error("create media", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to create media")
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/api/media/%d", media.MediaID))
	writeJSON(w, http.StatusCreated, media)
}

// PUT /api/media/{id}   full object (missing optional fields become null)
func (h *Handler) PutMedia(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var params model.UpdateMediaParams
	if err := readJSON(w, r, &params); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	params.MediaID = id
	if errs := validateMedia(&params.Title, params.DirectorID); len(errs) > 0 {
		writeErrors(w, errs)
		return
	}

	media, err := h.Queries.UpdateMedia(r.Context(), params)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "media not found")
			return
		}
		if isFKError(err) {
			writeError(w, http.StatusUnprocessableEntity, "director does not exist")
			return
		}
		slog.Error("update media", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to update media")
		return
	}
	writeJSON(w, http.StatusOK, media)
}

// DELETE /api/media/{id}
func (h *Handler) DeleteMedia(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.Queries.DeleteMedia(r.Context(), id); err != nil {
		if isFKError(err) {
			writeError(w, http.StatusConflict, "media still has comments")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete media")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GET /api/directors/{id}/media?page=1&page_size=12
// Returns {"items": [...], "total": N, "page": 1, "page_size": 12},
// newest first (unknown release dates last).
func (h *Handler) ListDirectorMedia(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	page, pageSize, ok := parsePaging(w, r)
	if !ok {
		return
	}

	// 404 for a director that doesn't exist, instead of a misleading empty list
	if _, err := h.Queries.GetDirector(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "director not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	total, err := h.Queries.CountMediaByDirector(r.Context(), id)
	if err != nil {
		slog.Error("count director media", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	media, err := h.Queries.ListMediaByDirector(r.Context(), model.ListMediaByDirectorParams{
		DirectorID: id,
		PageSize:   pageSize,
		Offset:     (page - 1) * pageSize,
	})
	if err != nil {
		slog.Error("list director media", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if media == nil {
		media = []model.Medium{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items":     media,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}
