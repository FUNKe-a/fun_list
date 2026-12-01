package handlers

import (
	"github.com/FUNKe-a/fun_list/internal/auth"
	"github.com/FUNKe-a/fun_list/internal/db/model"
)

type Handler struct {
	Queries *model.Queries
	Tokens  *auth.AuthService
}
