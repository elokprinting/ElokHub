package app

import (
	"bufio"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"time"

	"elokhub/backend/internal/config"
	"elokhub/backend/internal/handlers"
	"elokhub/backend/internal/middleware"
	"elokhub/backend/internal/models"
	"elokhub/backend/internal/realtime"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func NewFiberApp(db *sql.DB, cfg *config.Config, hub *realtime.Hub) *fiber.App {
	fiberCfg := fiber.Config{
		AppName:   "ElokHub Backend API v1",
		BodyLimit: 210 * 1024 * 1024, // 210 MB max (supports 200 MB stage video + multipart overhead); photo handlers enforce 10 MB
	}
	// Only believe X-Forwarded-For when it comes from a configured reverse proxy.
	// Without this, c.IP() would return a client-controlled header (or "" for
	// every direct client), which breaks the per-IP rate limiters.
	if len(cfg.TrustedProxies) > 0 {
		fiberCfg.ProxyHeader = fiber.HeaderXForwardedFor
		fiberCfg.EnableTrustedProxyCheck = true
		fiberCfg.TrustedProxies = cfg.TrustedProxies
		fiberCfg.EnableIPValidation = true
	}
	app := fiber.New(fiberCfg)

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(compress.New(compress.Config{
		Level: compress.LevelDefault,
		Next: func(c *fiber.Ctx) bool {
			p := c.Path()
			if p == "/api/public/stream" || strings.HasPrefix(p, "/uploads/videos/") || strings.HasSuffix(p, ".zip") || strings.HasSuffix(p, ".mp3") || strings.HasSuffix(p, ".mp4") || strings.HasSuffix(p, ".webm") || strings.HasSuffix(p, ".mov") || strings.HasSuffix(p, ".ogv") || strings.HasSuffix(p, ".png") || strings.HasSuffix(p, ".jpg") || strings.HasSuffix(p, ".jpeg") || strings.HasSuffix(p, ".webp") {
				return true
			}
			return false
		},
	}))
	app.Use(middleware.SecurityHeaders())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     buildAllowedOrigins(cfg.FrontendOrigin, cfg.Port),
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowMethods:     "GET, POST, PUT, DELETE, OPTIONS",
		AllowCredentials: true,
	}))

	// Public uploaded photo serving with Canvas-safe CORS header
	app.Use("/uploads/photos", func(c *fiber.Ctx) error {
		c.Set("Access-Control-Allow-Origin", "*")
		c.Set("Cache-Control", "public, max-age=86400")
		return c.Next()
	})
	app.Static("/uploads/photos", cfg.UploadDir)

	pptDir := cfg.PPTDir
	if strings.TrimSpace(pptDir) == "" {
		pptDir = filepath.Join(filepath.Dir(cfg.MaterialsDir), "ppt")
	}
	app.Use("/uploads/ppt", func(c *fiber.Ctx) error {
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("Cache-Control", "public, max-age=3600")
		return c.Next()
	})
	app.Static("/uploads/ppt", pptDir)

	venue3DDir := handlers.ResolveVenue3DDir(cfg)
	app.Use("/uploads/venue3d", func(c *fiber.Ctx) error {
		c.Set("Access-Control-Allow-Origin", "*")
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("Cache-Control", "public, max-age=86400")
		return c.Next()
	})
	app.Static("/uploads/venue3d", venue3DDir)

	audioDir := handlers.ResolveAudioDir(cfg)
	app.Use("/uploads/audio", func(c *fiber.Ctx) error {
		c.Set("Access-Control-Allow-Origin", "*")
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("Cache-Control", "public, max-age=86400")
		return c.Next()
	})
	app.Static("/uploads/audio", audioDir)

	videoDir := handlers.ResolveVideoDir(cfg)
	_ = os.MkdirAll(videoDir, 0755)
	app.Use("/uploads/videos", func(c *fiber.Ctx) error {
		c.Set("Access-Control-Allow-Origin", "*")
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("Cache-Control", "public, max-age=86400")
		return c.Next()
	})
	app.Static("/uploads/videos", videoDir, fiber.Static{ByteRange: true})

	photoboothDir := handlers.ResolvePhotoboothDir(cfg)
	_ = os.MkdirAll(photoboothDir, 0755)
	app.Use("/uploads/photobooth", func(c *fiber.Ctx) error {
		c.Set("Access-Control-Allow-Origin", "*")
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("Cache-Control", "public, max-age=86400")
		return c.Next()
	})
	app.Static("/uploads/photobooth", photoboothDir)

	h := handlers.New(db, cfg, hub)

	// Access-controlled materials download (enforces is_public or Admin JWT)
	app.Get("/uploads/materials/:filename", h.ServeMaterialFile)

	app.Get("/api/health", func(c *fiber.Ctx) error {
		var pCount, rCount, qCount, rmCount int
		_ = db.QueryRow(`SELECT COUNT(*) FROM participants`).Scan(&pCount)
		_ = db.QueryRow(`SELECT COUNT(*) FROM rundown_items`).Scan(&rCount)
		_ = db.QueryRow(`SELECT COUNT(*) FROM quiz_questions`).Scan(&qCount)
		_ = db.QueryRow(`SELECT COUNT(*) FROM room_handovers`).Scan(&rmCount)

		wib := time.FixedZone("WIB", 7*3600)
		return c.JSON(models.APIResponse{
			Success: true,
			Message: "ElokHub Go Fiber + SQLite ready",
			Data: fiber.Map{
				"server_time_wib":    time.Now().In(wib).Format("2006-01-02 15:04:05 WIB"),
				"participants_count": pCount,
				"rundown_count":      rCount,
				"quiz_count":         qCount,
				"rooms_count":        rmCount,
				"sse_clients":        hub.ClientCount(),
			},
		})
	})

	// Public & Participant Routes
	pub := app.Group("/api/public")
	pub.Get("/sync", h.GetSyncSnapshot)
	pub.Get("/stream", func(c *fiber.Ctx) error {
		if cfg.SharedHostingMode {
			return c.JSON(models.APIResponse{
				Success: true,
				Message: "Shared hosting smart polling mode active",
				Data:    fiber.Map{"realtime_mode": "polling"},
			})
		}
		c.Set("Content-Type", "text/event-stream")
		c.Set("Cache-Control", "no-cache")
		c.Set("Connection", "keep-alive")
		c.Set("Transfer-Encoding", "chunked")
		c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
			hub.StreamWriter(w)
		})
		return nil
	})
	pub.Get("/event-info", h.GetEventInfo)
	pub.Get("/venue-3d", h.GetPublicVenue3D)
	pub.Get("/materials", h.GetPublicMaterials)
	pub.Get("/participants/lookup", h.LookupParticipants)
	// Generous per-IP limits: everyone on the hotel Wi-Fi may share one public IP.
	checkinLimiter := middleware.NewRateLimiter(60, 1*time.Minute, "Terlalu banyak percobaan absen. Tunggu 1 menit lalu coba lagi.")
	checkinCodeLimiter := middleware.NewRateLimiter(120, 1*time.Minute, "Terlalu banyak permintaan. Tunggu sebentar.")
	pub.Post("/checkin/self", checkinLimiter, h.SelfCheckIn)
	pub.Get("/checkin/code", checkinCodeLimiter, h.GetCheckinCodeStatus)
	pub.Get("/pass/:qr_token", h.GetParticipantPass)
	pub.Get("/photos", h.GetPhotos)
	pub.Get("/photobooth/templates", h.GetPublicPhotoboothTemplates)
	photoUploadLimiter := middleware.NewRateLimiter(12, 5*time.Minute, "Terlalu banyak unggahan foto Instan. Tunggu sebentar.")
	pub.Post("/photos/instan", photoUploadLimiter, h.UploadInstanPhoto)
	pub.Post("/photos/:id/react", h.ReactToPhoto)
	pub.Post("/photos/:id/trash", h.TrashOwnPhoto)
	pub.Get("/wall", h.GetWallData)
	pub.Post("/wall/spotlight", h.SpotlightWallPhoto)
	pub.Get("/timer", h.GetTimerState)
	pub.Get("/stage", h.GetStageState)
	pub.Get("/quiz/state", h.GetQuizState)
	pub.Post("/quiz/answer", h.SubmitQuizAnswer)
	pub.Get("/notes/:qr_token", h.GetParticipantNotes)
	pub.Post("/notes/:qr_token", h.SaveParticipantNote)
	pub.Delete("/notes/:qr_token/:id", h.DeleteParticipantNote)
	pub.Get("/push/vapid-key", h.GetVAPIDPublicKey)
	pub.Post("/push/subscribe", h.SubscribePush)
	pub.Post("/push/unsubscribe", h.UnsubscribePush)

	// Admin Auth (Rate-Limited)
	loginLimiter := middleware.NewRateLimiter(5, 1*time.Minute, "Terlalu banyak percobaan kode panitia. Coba lagi dalam 1 menit.")
	app.Post("/api/admin/login", loginLimiter, h.AdminLogin)
	app.Post("/api/admin/logout", h.AdminLogout)

	// Protected Committee / LO / Timekeeper Routes
	adm := app.Group("/api/admin", middleware.RequireAdminAuth(cfg.JWTSecret))
	adm.Get("/dashboard", h.GetAdminDashboard)
	adm.Get("/participants", h.AdminListParticipants)
	adm.Post("/participants", h.AdminCreateParticipant)
	adm.Put("/participants/:id", h.AdminUpdateParticipant)
	adm.Delete("/participants/:id", h.AdminDeleteParticipant)
	adm.Post("/participants/:id/reset-device", h.AdminResetParticipantDevice)
	adm.Post("/participants/import", h.AdminImportParticipants)
	adm.Post("/participants/import-file", h.AdminImportParticipantsFile)
	adm.Post("/attendance/toggle", h.AdminToggleAttendance)
	adm.Get("/attendance/export", h.AdminExportAttendanceCSV)
	adm.Get("/checkin-qr", h.AdminGetCheckinQR)
	adm.Post("/checkin-qr/rotate", h.AdminRotateCheckinQR)
	adm.Get("/rooms", h.AdminListRooms)
	adm.Put("/rooms/:room_number/handover", h.AdminUpdateRoomHandover)
	adm.Get("/rundown", h.AdminListRundown)
	adm.Post("/rundown", h.AdminCreateRundownItem)
	adm.Post("/rundown/import", h.AdminImportRundown)
	adm.Put("/rundown/:id", h.AdminUpdateRundownItem)
	adm.Delete("/rundown/:id", h.AdminDeleteRundownItem)
	adm.Post("/rundown/:id/activate", h.AdminActivateRundownItem)
	adm.Post("/rundown/:id/status", h.AdminUpdateRundownStatus)
	adm.Get("/acara/checklists", h.AdminListAcaraChecklists)
	adm.Post("/acara/checklists", h.AdminSaveAcaraChecklist)
	adm.Post("/acara/checklists/import", h.AdminImportAcaraChecklists)
	adm.Post("/acara/checklists/:id/toggle", h.AdminToggleAcaraChecklist)
	adm.Delete("/acara/checklists/:id", h.AdminDeleteAcaraChecklist)
	adm.Put("/settings", h.AdminUpdateSettings)
	adm.Post("/timekeeper/control", h.AdminTimekeeperControl)
	adm.Post("/stage/control", h.AdminStageControl)
	adm.Post("/stage/background", h.AdminUploadStageBackground)
	adm.Post("/stage/launching-logo", h.AdminUploadLaunchingLogo)
	adm.Get("/quiz/questions", h.AdminListQuizQuestions)
	adm.Post("/quiz/questions", h.AdminSaveQuizQuestion)
	adm.Post("/quiz/import", h.AdminImportQuizQuestions)
	adm.Delete("/quiz/questions/:id", h.AdminDeleteQuizQuestion)
	adm.Post("/quiz/control", h.AdminQuizControl)
	adm.Get("/templates/:kind", h.AdminDownloadTemplateXLSX)
	adm.Get("/photos", h.AdminListAllPhotos)
	adm.Get("/photobooth/templates", h.AdminListPhotoboothTemplates)
	adm.Post("/photobooth/templates", h.AdminCreatePhotoboothTemplate)
	adm.Put("/photobooth/templates/:id", h.AdminUpdatePhotoboothTemplate)
	adm.Delete("/photobooth/templates/:id", h.AdminDeletePhotoboothTemplate)
	adm.Get("/photos/export.zip", h.AdminExportPhotosZip)
	adm.Get("/photos/trash", h.AdminListTrashedPhotos)
	adm.Post("/photos/:id/restore", h.AdminRestorePhoto)
	adm.Delete("/photos/:id/permanent", h.AdminPurgePhoto)
	adm.Post("/photos", h.AdminUploadPhoto)
	adm.Post("/photos/batch", h.AdminBatchUploadPhotos)
	adm.Put("/photos/:id", h.AdminUpdatePhotoMeta)
	adm.Put("/photos/:id/visibility", h.AdminUpdatePhotoVisibility)
	adm.Post("/photos/:id/spotlight", h.AdminSpotlightPhoto)
	adm.Delete("/photos/:id", h.AdminDeletePhoto)
	adm.Get("/resolutions", h.AdminListResolutions)
	adm.Post("/resolutions/:id/toggle", h.AdminToggleResolutionWall)
	adm.Delete("/resolutions/:id", h.AdminDeleteResolution)
	adm.Get("/materials", h.AdminListMaterials)
	adm.Post("/materials", h.AdminCreateMaterial)
	adm.Delete("/materials/:id", h.AdminDeleteMaterial)
	adm.Get("/ppt/decks", h.AdminListPPTDecks)
	adm.Post("/ppt/import", h.AdminImportPPT)
	adm.Post("/ppt/import-images", h.AdminImportPPTImages)
	adm.Get("/ppt/decks/:id", h.AdminGetPPTDeck)
	adm.Post("/ppt/decks/:id/apply-theme", h.AdminApplyPPTDeckTheme)
	adm.Put("/ppt/slides/:id", h.AdminUpdatePPTSlide)
	adm.Delete("/ppt/decks/:id", h.AdminDeletePPTDeck)
	adm.Get("/venue-3d", h.AdminListVenueSpaces)
	adm.Post("/venue-3d", h.AdminCreateVenueSpace)
	adm.Put("/venue-3d/:id", h.AdminUpdateVenueSpace)
	adm.Post("/venue-3d/:id/activate", h.AdminActivateVenueSpace)
	adm.Delete("/venue-3d/:id", h.AdminDeleteVenueSpace)
	adm.Post("/venue-3d/upload", h.AdminUploadVenue3DAsset)
	adm.Get("/audio/tracks", h.AdminListAudioTracks)
	adm.Post("/audio/upload", h.AdminUploadAudioTrack)
	adm.Put("/audio/tracks/:id", h.AdminUpdateAudioTrack)
	adm.Delete("/audio/tracks/:id", h.AdminDeleteAudioTrack)
	adm.Post("/audio/cue", h.AdminDispatchAudioCue)
	adm.Get("/videos", h.AdminListStageVideos)
	adm.Post("/videos/upload", h.AdminUploadStageVideo)
	adm.Delete("/videos/:id", h.AdminDeleteStageVideo)
	adm.Get("/push/status", h.AdminGetPushStatus)
	adm.Post("/push/send", h.AdminSendPush)

	// Serve built Vue 3 SPA when dist directory exists (Single-Server Mode)
	if cfg.FrontendDistDir != "" {
		indexPath := filepath.Join(cfg.FrontendDistDir, "index.html")
		if _, err := os.Stat(indexPath); err == nil {
			app.Use(func(c *fiber.Ctx) error {
				p := c.Path()
				if strings.HasPrefix(p, "/assets/") {
					c.Set("Cache-Control", "public, max-age=31536000, immutable")
				} else if strings.HasPrefix(p, "/photobooth/") || strings.HasPrefix(p, "/audio/") || strings.HasSuffix(p, ".png") || strings.HasSuffix(p, ".jpg") {
					c.Set("Cache-Control", "public, max-age=604800")
				} else if p == "/" || p == "/index.html" {
					c.Set("Cache-Control", "no-cache")
				}
				return c.Next()
			})
			app.Static("/", cfg.FrontendDistDir)
			app.Use(func(c *fiber.Ctx) error {
				if strings.HasPrefix(c.Path(), "/api") || strings.HasPrefix(c.Path(), "/uploads") {
					return c.Next()
				}
				c.Set("Cache-Control", "no-cache")
				return c.SendFile(indexPath)
			})
		}
	}

	return app
}

func buildAllowedOrigins(configuredOrigin, port string) string {
	seen := map[string]bool{}
	origins := make([]string, 0, 5)
	candidates := []string{
		configuredOrigin,
		"http://localhost:5173",
		"http://127.0.0.1:5173",
		"http://localhost:" + port,
		"http://127.0.0.1:" + port,
	}
	for _, raw := range candidates {
		for _, item := range strings.Split(raw, ",") {
			o := strings.TrimSpace(item)
			if o != "" && !seen[o] {
				seen[o] = true
				origins = append(origins, o)
			}
		}
	}
	return strings.Join(origins, ", ")
}
