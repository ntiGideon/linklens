package main

import (
	"github.com/justinas/alice"
	"github.com/ntiGideon/ui"
	"net/http"
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.FileServerFS(ui.Files))

	dynamic := alice.New(app.sessionManager.LoadAndSave, noSurf)

	mux.Handle("GET /", dynamic.ThenFunc(app.homepage))
	mux.Handle("GET /register", dynamic.ThenFunc(app.registerPage))
	mux.Handle("POST /register", dynamic.ThenFunc(app.registerPost))
	mux.Handle("GET /login", dynamic.ThenFunc(app.loginPage))

	standard := alice.New(app.recoverPanic, app.logRequest, commonHeaders)
	return standard.Then(mux)
}
