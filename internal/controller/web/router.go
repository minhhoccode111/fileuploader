package web

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/minhhoccode111/fileuploader/config"
	"github.com/minhhoccode111/fileuploader/internal/controller/web/middleware"
	"github.com/minhhoccode111/fileuploader/internal/usecase"
	"github.com/minhhoccode111/fileuploader/pkg/logger"
)

// Controller renders HTML pages and handles page form submissions.
type Controller struct {
	u       usecase.User
	folders usecase.Folder
	files   usecase.File
	shares  usecase.Share
	l       logger.Interface
	v       *validator.Validate
	cfg     *config.Config
}

// NewRouter registers the transport middleware, static assets and HTML/page routes.
//
//nolint:funlen // route registration for all transports
func NewRouter(
	app *fiber.App,
	u usecase.User,
	folders usecase.Folder,
	files usecase.File,
	shares usecase.Share,
	l logger.Interface,
	m middleware.RequestObserver,
	v *validator.Validate,
	cfg *config.Config,
) {
	c := &Controller{
		u:       u,
		folders: folders,
		files:   files,
		shares:  shares,
		l:       l,
		v:       v,
		cfg:     cfg,
	}

	// Options
	app.Use(middleware.RequestID())
	app.Use(middleware.Logger(l))
	app.Use(middleware.Metrics(m))
	app.Use(middleware.Recovery(l))
	app.Use(middleware.Latency(cfg.HTTP.FakeLatencyMin, cfg.HTTP.FakeLatencyMax))
	app.Use(middleware.CSRF())
	app.Use(middleware.BodyLimit(
		_generalBodyLimitBytes,
		cfg.Upload.PartBytes+config.UploadOverheadBytes,
		"/htmx/uploads/",
	))

	// K8s probe
	app.Get("/healthz", func(ctx *fiber.Ctx) error {
		return ctx.SendStatus(http.StatusOK)
	})

	// Static assets
	app.Static("/static", "./web/static")

	// Pages
	app.Get("/", middleware.RequireAuth(u), c.home)
	app.Get("/folders/:folder", middleware.RequireAuth(u), c.folderPage)
	app.Get(_searchPath, middleware.RequireAuth(u), c.searchPage)
	app.Get("/share", middleware.RequireAuth(u), c.shareIndex)
	app.Get(_accountPath, middleware.RequireAuth(u), c.accountPage)
	app.Get("/htmx/account/storage", middleware.RequireAuth(u), c.accountStorage)
	app.Get("/share/:share", c.sharedRoot)
	app.Get("/share/:share/folders/:folder", c.sharedFolderRoute)
	app.Get("/share/:share/files/:file/download", c.sharedFileDownload)
	app.Get("/htmx/share/:share/entries", c.sharedEntries)
	app.Get("/htmx/share/:share/folders/:folder/entries", c.sharedEntriesRoute)
	app.Get("/admin", middleware.RequireAdmin(u), c.admin)
	app.Get("/admin/users", middleware.RequireAdmin(u), c.adminUsers)
	app.Get("/admin/settings", middleware.RequireAdmin(u), c.adminSettings)
	app.Get(_adminAccessRequestsPath, middleware.RequireAdmin(u), c.adminAccessRequests)
	app.Get("/login", middleware.RequireGuest(u), c.login)
	app.Get("/register", middleware.RequireGuest(u), c.register)
	app.Get("/logout", middleware.RequireAuth(u), c.logout)

	// HTMX partial endpoints
	app.Post("/htmx/login", c.loginSubmit)
	app.Post("/htmx/register", c.registerSubmit)
	app.Post("/htmx/logout", c.logoutSubmit)
	app.Post("/htmx/account/profile", middleware.RequireAuth(u), c.accountProfileSubmit)
	app.Post("/htmx/account/password", middleware.RequireAuth(u), c.accountPasswordSubmit)
	app.Post("/htmx/admin/role", middleware.RequireAdmin(u), c.roleSubmit)

	// Shares
	app.Get("/htmx/folders/:folder/share", middleware.RequireAuth(u), c.shareForm)
	app.Get("/htmx/shares/:share", middleware.RequireAuth(u), c.shareDrawer)
	app.Post("/htmx/shares", middleware.RequireAuth(u), c.shareCreate)
	app.Post("/htmx/shares/:share/time", middleware.RequireAuth(u), c.shareUpdateTime)
	app.Post("/htmx/shares/:share/delete", middleware.RequireAuth(u), c.shareDelete)

	// Drive
	app.Get("/htmx/folders/tree", middleware.RequireAuth(u), c.folderTree)
	app.Get("/htmx/folders/new", middleware.RequireAuth(u), c.folderNew)
	app.Get("/htmx/folders/:folder/entries", middleware.RequireAuth(u), c.folderEntries)
	app.Get("/htmx/search", middleware.RequireAuth(u), c.searchEntries)
	app.Post("/htmx/folders", middleware.RequireAuth(u), c.folderCreate)
	app.Get("/htmx/folders/:folder/edit", middleware.RequireAuth(u), c.folderEdit)
	app.Get("/htmx/folders/:folder/move", middleware.RequireAuth(u), c.folderMoveForm)
	app.Post("/htmx/folders/:folder/rename", middleware.RequireAuth(u), c.folderRename)
	app.Post("/htmx/folders/:folder/move", middleware.RequireAuth(u), c.folderMove)
	app.Get("/htmx/folders/:folder/duplicate", middleware.RequireAuth(u), c.folderDuplicateForm)
	app.Post("/htmx/folders/:folder/duplicate", middleware.RequireAuth(u), c.folderDuplicate)
	app.Post("/htmx/folders/:folder/delete", middleware.RequireAuth(u), c.folderDelete)
	app.Get("/htmx/files/new", middleware.RequireAuth(u), c.fileNew)
	app.Get("/htmx/files/:file", middleware.RequireAuth(u), c.fileDrawer)
	app.Get("/htmx/files/:file/move", middleware.RequireAuth(u), c.fileMoveForm)
	app.Post("/htmx/files/:file/rename", middleware.RequireAuth(u), c.fileRename)
	app.Post("/htmx/files/:file/delete", middleware.RequireAuth(u), c.fileDelete)
	app.Post("/htmx/files/:file/move", middleware.RequireAuth(u), c.fileMove)
	app.Get("/htmx/files/:file/duplicate", middleware.RequireAuth(u), c.fileDuplicateForm)
	app.Post("/htmx/files/:file/duplicate", middleware.RequireAuth(u), c.fileDuplicate)

	// Uploads
	app.Post("/htmx/uploads", middleware.RequireAuth(u), c.uploadStart)
	app.Put("/htmx/uploads/:upload/parts/:part", middleware.RequireAuth(u), c.uploadPart)
	app.Post("/htmx/uploads/:upload/complete", middleware.RequireAuth(u), c.uploadComplete)
	app.Post("/htmx/uploads/:upload/abort", middleware.RequireAuth(u), c.uploadAbort)

	app.Get("/files/:file/download", middleware.RequireAuth(u), c.fileDownload)
	app.Get("/folders/:folder/download", middleware.RequireAuth(u), c.folderDownloadZip)
	app.Get("/download", middleware.RequireAuth(u), c.folderDownloadZip)

	app.Get("/htmx/admin/users/edit", middleware.RequireAdmin(u), c.adminUsersEdit)
	app.Post("/htmx/admin/users/edit", middleware.RequireAdmin(u), c.adminUsersEditSubmit)

	app.Get("/htmx/admin/users", middleware.RequireAdmin(u), c.adminUsersTable)

	app.Get("/htmx/admin/access-requests", middleware.RequireAdmin(u), c.adminAccessRequestsTable)
	app.Post("/htmx/admin/access-requests/approve", middleware.RequireAdmin(u), c.adminAccessRequestApprove)
}
