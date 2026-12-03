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

// pathInt reads a positive integer path value like {id} or {mediaID}.
func pathInt(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid "+name)
		return 0, false
	}
	return id, true
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	return pathInt(w, r, "id")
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

// commentInput is what clients may send. user_id and media_id are never taken
// from the body: the owner comes from the token, the media from the URL.
type commentInput struct {
	Content string `json:"content"`
	Rating  int64  `json:"rating"`
}

func (in *commentInput) validate() []string {
	var errs []string
	in.Content = strings.TrimSpace(in.Content)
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

// requireMedia answers 404 if the media in the URL doesn't exist, so lists
// for unknown media aren't a misleading empty [].
func (h *Handler) requireMedia(w http.ResponseWriter, r *http.Request, mediaID int64) bool {
	if _, err := h.Queries.GetMedia(r.Context(), mediaID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "media not found")
			return false
		}
		slog.Error("get media", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return false
	}
	return true
}

// loadComment reads {mediaID} and {commentID} from the URL and fetches the
// comment. A comment that exists but belongs to other media is a 404 too:
// /media/1/comments/42 must not reach a comment on /media/7.
func (h *Handler) loadComment(w http.ResponseWriter, r *http.Request) (model.GetCommentRow, bool) {
	mediaID, ok := pathInt(w, r, "mediaID")
	if !ok {
		return model.GetCommentRow{}, false
	}
	commentID, ok := pathInt(w, r, "commentID")
	if !ok {
		return model.GetCommentRow{}, false
	}

	comm, err := h.Queries.GetComment(r.Context(), commentID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "comment not found")
			return comm, false
		}
		slog.Error("get comment", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return comm, false
	}
	if comm.MediaID != mediaID {
		writeError(w, http.StatusNotFound, "comment not found")
		return comm, false
	}
	return comm, true
}

// GET /api/media/{mediaID}/comments/{commentID}
func (h *Handler) GetComment(w http.ResponseWriter, r *http.Request) {
	comm, ok := h.loadComment(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, comm)
}

// GET /api/media/{mediaID}/comments/mine   (ValidateToken)
// The logged-in user's review of this media: 200 with the review, or
// 204 No Content if they haven't reviewed it (each user gets one per media).
func (h *Handler) GetMyComment(w http.ResponseWriter, r *http.Request) {
	mediaID, ok := pathInt(w, r, "mediaID")
	if !ok {
		return
	}
	comm, err := h.Queries.GetUserMediaComment(r.Context(), model.GetUserMediaCommentParams{
		MediaID: mediaID,
		UserID:  userIDFrom(claimsFrom(r)),
	})
	if errors.Is(err, sql.ErrNoRows) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err != nil {
		slog.Error("get my comment", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, comm)
}

// GET /api/media/{mediaID}/comments?before=0&page_size=20
// Returns {"comments": [...], "next_before": <id or null>}, newest first.
// For the next page, call again with before=next_before.
func (h *Handler) ListComments(w http.ResponseWriter, r *http.Request) {
	mediaID, ok := pathInt(w, r, "mediaID")
	if !ok {
		return
	}
	q := r.URL.Query()

	var err error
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

	if !h.requireMedia(w, r, mediaID) {
		return
	}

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

// POST /api/media/{mediaID}/comments   {"content", "rating"}   (ValidateToken)
func (h *Handler) PostComment(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r)
	mediaID, ok := pathInt(w, r, "mediaID")
	if !ok {
		return
	}

	var in commentInput
	if err := readJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if errs := in.validate(); len(errs) > 0 {
		writeErrors(w, errs)
		return
	}

	comm, err := h.Queries.CreateComment(r.Context(), model.CreateCommentParams{
		UserID:  userIDFrom(c),
		MediaID: mediaID,
		Content: in.Content,
		Rating:  in.Rating,
	})
	if err != nil {
		if isFKError(err) {
			writeError(w, http.StatusNotFound, "media not found")
			return
		}
		// The unique index on (user_id, media_id): one review per title
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			writeError(w, http.StatusConflict, "you've already reviewed this; edit your review instead")
			return
		}
		slog.Error("create comment", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to create comment")
		return
	}

	// Same shape as GET/list, so Vue can drop it straight into the list.
	w.Header().Set("Location", fmt.Sprintf("/api/media/%d/comments/%d", mediaID, comm.CommentID))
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

// PUT /api/media/{mediaID}/comments/{commentID}   {"content", "rating"}
// (ValidateToken, owner only)
func (h *Handler) PutComment(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r)
	existing, ok := h.loadComment(w, r)
	if !ok {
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
	if errs := in.validate(); len(errs) > 0 {
		writeErrors(w, errs)
		return
	}

	comm, err := h.Queries.UpdateComment(r.Context(), model.UpdateCommentParams{
		Content:   in.Content,
		Rating:    in.Rating,
		CommentID: existing.CommentID,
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

// DELETE /api/media/{mediaID}/comments/{commentID}
// (ValidateToken; owner, moderator or admin)
func (h *Handler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r)
	comm, ok := h.loadComment(w, r)
	if !ok {
		return
	}
	if !isStaff(c) && comm.UserID != userIDFrom(c) {
		writeError(w, http.StatusForbidden, "you can only delete your own comments")
		return
	}

	if err := h.Queries.DeleteComment(r.Context(), comm.CommentID); err != nil {
		slog.Error("delete comment", "error", err)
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
// Also deletes all of its comments, in one transaction.
func (h *Handler) DeleteMedia(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		slog.Error("begin tx", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to delete media")
		return
	}
	defer tx.Rollback() // no-op after Commit
	q := h.Queries.WithTx(tx)

	if err := q.DeleteMediaComments(r.Context(), id); err != nil {
		slog.Error("delete media comments", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to delete media")
		return
	}
	n, err := q.DeleteMedia(r.Context(), id)
	if err != nil {
		slog.Error("delete media", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to delete media")
		return
	}
	if n == 0 {
		writeError(w, http.StatusNotFound, "media not found")
		return
	}

	if err := tx.Commit(); err != nil {
		slog.Error("commit delete media", "error", err)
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
