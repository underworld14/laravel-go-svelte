package bootstrap

import (
	"io/fs"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/usecases"
)

// Options builds the application. public is the embedded public directory
// that the binary serves when the directory is missing on disk; pass nil to
// serve public files from disk only, as tests do.
func Options(public fs.FS) laravel.Options {
	embedded, err := newEmbeddedPublic(public)
	if err != nil {
		panic(err)
	}

	options := laravel.Options{
		Configure: createStorageDirs,
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			pages := inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			}
			if embedded != nil {
				m.Global.Append(embedded)
				pages.Version = embedded.version
			}
			m.Web.Append(pages)
		},
		Views: resources.Views,

		// Both drivers are compiled in, so DATABASE_URL alone picks SQLite
		// (sqlite:) or PostgreSQL (postgres://).
		Drivers:    []db.Driver{sqlite.Driver, postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
	if embedded != nil {
		options.ViewFuncs = embedded.viewFuncs
	}

	return options
}

func share(r *web.Request) (inertia.Props, error) {
	sidebarMenus, err := usecases.DefaultSidebarMenuUsecase().ListActiveForUser(r, models.CurrentUser(r))
	if err != nil {
		return nil, err
	}

	return inertia.Props{
		"name":         config.From(r).App.Name,
		"status":       r.Session().Get("status"),
		"auth":         inertia.Props{"user": models.CurrentUser(r)},
		"sidebarMenus": sidebarMenus,
	}, nil
}

// createStorageDirs makes the storage directories that a binary deployed to
// an empty folder lacks. SQLite creates its file only inside a directory that
// exists. A failure here shows up as the clearer error of whatever then
// opens the missing path, so it is not reported twice.
func createStorageDirs(cfg *config.Config, _ *config.Env) {
	for _, dir := range []string{"app/private", "app/public", "framework/sessions", "logs"} {
		_ = os.MkdirAll(cfg.App.StoragePath(dir), 0o755)
	}
}
