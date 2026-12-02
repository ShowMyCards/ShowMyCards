package server

import (
	"backend/api"
	"backend/services"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

// DashboardRoutes registers dashboard-related routes.
func DashboardRoutes(app *fiber.App, db *gorm.DB, settings *services.SettingsService) {
	handler := api.NewDashboardHandler(db, settings)
	app.Get("/api/dashboard", handler.GetDashboard)
	app.Get("/api/dashboard/stats", handler.GetStats)
}
