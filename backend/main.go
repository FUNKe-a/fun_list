package main

import (
	"github.com/FUNKe-a/fun_list/internal/auth"
	"github.com/FUNKe-a/fun_list/internal/configs"
	"github.com/FUNKe-a/fun_list/internal/db"
	"github.com/FUNKe-a/fun_list/internal/db/model"
	"github.com/FUNKe-a/fun_list/internal/handlers"
	"github.com/FUNKe-a/fun_list/internal/routes"
	"log/slog"
	_ "modernc.org/sqlite"
	"net/http"
	"os"
	"time"
)

func main() {
	configs.LoadEnvFile(".env")

	db_conn := db.Init("data/data.db")
	defer db_conn.Close()

	priv, pub := configs.ParseJWTKeys()
	queries := model.New(db_conn)
	handler := handlers.Handler{
		DB:      db_conn,
		Queries: queries,
		Tokens:  auth.NewAuthService(priv, pub, "fun_list", 10*time.Minute, 24*time.Hour),
	}

	mux := routes.CreateMux(&handler)

	addr := configs.Addr()
	slog.Info("listening", "addr", "http://localhost"+addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
