package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apiposts"
)

// API registers the stateless JSON endpoints. They sit behind the /api prefix
// and never read a session, so a caller can only ever see what an anonymous
// visitor sees.
func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	// Reading published posts is open to everyone, so the rate limit is what
	// keeps one client from crowding out the rest.
	route.
		Middleware(middleware.ThrottlePerMinute(90).WithBucket("api-posts")).
		Group(func(route *routing.Router) {
			route.Get("/posts", apiposts.Index).Name("api.posts.index")
			route.Get("/posts/{post}", apiposts.Show).Name("api.posts.show").Where("post", routing.Number)
		})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"Api Version": laravel.Version})
}
