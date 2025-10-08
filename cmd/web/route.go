package main

import (
	"github.com/justinas/alice"
	"github.com/ntiGideon/ui"
	"net/http"
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.FileServerFS(ui.Files))

	dynamic := alice.New(app.sessionManager.LoadAndSave, noSurf, app.authenticate)

	protected := dynamic.Append(app.requireAuthentication)

	// public routes initialization
	mux.Handle("GET /", dynamic.ThenFunc(app.homepage))
	mux.Handle("GET /register", dynamic.ThenFunc(app.registerPage))
	mux.Handle("POST /register", dynamic.ThenFunc(app.registerPost))
	mux.Handle("GET /login", dynamic.ThenFunc(app.loginPage))
	mux.Handle("POST /login", dynamic.ThenFunc(app.loginPost))

	//protected routes initialization
	mux.Handle("GET /dashboard", protected.ThenFunc(app.dashboard))
	mux.Handle("POST /logout", protected.ThenFunc(app.logout))
	mux.Handle("POST /links/create", protected.ThenFunc(app.createLink))
	mux.Handle("POST /links/toggle/{id}", protected.ThenFunc(app.toggleLinkStatus))
	mux.Handle("POST /links/reorder", protected.ThenFunc(app.reOrderLink))
	mux.Handle("GET /dashboard/appearance", protected.ThenFunc(app.customize))

	standard := alice.New(app.recoverPanic, app.logRequest, commonHeaders)
	return standard.Then(mux)
}
