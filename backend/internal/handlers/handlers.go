package handlers

import (
	"database/sql"

	"github.com/FUNKe-a/fun_list/internal/auth"
	"github.com/FUNKe-a/fun_list/internal/db/model"
)

type Handler struct {
	DB      *sql.DB // for transactions (Queries.WithTx)
	Queries *model.Queries
	Tokens  *auth.AuthService
}
