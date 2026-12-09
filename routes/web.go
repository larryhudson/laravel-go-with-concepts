package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/bookmarks"
	"app/handlers/downloads"
	"app/handlers/finishes"
	"app/handlers/guide"
	"app/handlers/internals"
	"app/handlers/narrations"
	"app/handlers/places"
	"app/handlers/registrations"
	"app/handlers/sessions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/guide", guide.Show).Name("guide")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", bookmarks.Index).Name("home")
		route.Post("/bookmarks", bookmarks.Store)
		route.Get("/bookmarks/{bookmark}", bookmarks.Show).Name("bookmarks.show")
		route.Delete("/bookmarks/{bookmark}", bookmarks.Destroy)
		route.Post("/bookmarks/{bookmark}/narration", narrations.Store)
		route.Delete("/bookmarks/{bookmark}/narration", narrations.Destroy)
		route.Put("/bookmarks/{bookmark}/place", places.Update)
		route.Delete("/bookmarks/{bookmark}/place", places.Destroy)
		route.Post("/bookmarks/{bookmark}/finish", finishes.Store)
		route.Get("/downloads", downloads.Index)
		route.Get("/guide/internals", internals.Show).Name("internals")
		route.Delete("/logout", sessions.Destroy)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
