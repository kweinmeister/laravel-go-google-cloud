package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/tickets"
	"app/handlers/users"
)

func API(route *routing.Router, _ *config.Config) {
	route.Post("/register", users.Store).
		Name("users.store").
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("register"))

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/tickets", tickets.Store).
			Name("tickets.store").
			Middleware(middleware.ThrottlePerMinute(30).WithBucket("tickets"))
		route.Get("/tickets/{ticket}", tickets.Show).
			Name("tickets.show").
			Middleware(middleware.ThrottlePerMinute(120).WithBucket("tickets-read"))
	})
}
