package routes

import (
	"github.com/labstack/echo/v5"
	"github.com/lc-Master/impresion-etiquetas/internal/platform/http/handlers"
	appmw "github.com/lc-Master/impresion-etiquetas/internal/platform/http/middleware"
	"github.com/lc-Master/impresion-etiquetas/internal/services"
)

func RegisterInternalRoutes(
	e *echo.Echo,
	authService services.AuthService,
	authHandler *handlers.AuthHandler,
	userHandler *handlers.UserHandler,
	floorHandler *handlers.FloorHandler,
	printHandler *handlers.PrintHandler,
	auditHandler *handlers.AuditHandler,
) {
	v1 := e.Group("/api/v1")
	v1.GET("/auth/status", authHandler.Status)
	v1.POST("/auth/login", authHandler.Login)
	v1.POST("/auth/recovery/questions", authHandler.GetRecoveryQuestions)
	v1.POST("/auth/recovery/reset", authHandler.ResetPassword)

	internal := v1.Group("/internal", appmw.JWTAuth(authService))

	internal.GET("/me", authHandler.Me)
	internal.POST("/security-questions", authHandler.SaveSecurityQuestions)

	internal.GET("/aisles", floorHandler.ListAisles)
	internal.POST("/aisles", floorHandler.CreateAisle)
	internal.PATCH("/aisles/reorder", floorHandler.ReorderAisles)
	internal.PUT("/aisles/:aisle_id", floorHandler.UpdateAisle)
	internal.PATCH("/aisles/:aisle_id", floorHandler.UpdateAisle)
	internal.DELETE("/aisles/:aisle_id", floorHandler.DeleteAisle)

	internal.GET("/aisles/:aisle_id/gondolas", floorHandler.ListGondolas)
	internal.POST("/aisles/:aisle_id/gondolas", floorHandler.CreateGondola)
	internal.GET("/gondolas", floorHandler.ListGondolas)
	internal.POST("/gondolas", floorHandler.CreateGondola)
	internal.PATCH("/gondolas/reorder", floorHandler.ReorderGondolas)
	internal.PUT("/gondolas/:gondola_id", floorHandler.UpdateGondola)
	internal.PATCH("/gondolas/:gondola_id", floorHandler.UpdateGondola)
	internal.DELETE("/gondolas/:gondola_id", floorHandler.DeleteGondola)

	internal.GET("/gondolas/:gondola_id/levels", floorHandler.ListLevels)
	internal.POST("/gondolas/:gondola_id/levels", floorHandler.CreateLevel)
	internal.GET("/levels", floorHandler.ListLevels)
	internal.POST("/levels", floorHandler.CreateLevel)
	internal.PATCH("/levels/reorder", floorHandler.ReorderLevels)
	internal.PUT("/levels/:level_id", floorHandler.UpdateLevel)
	internal.PATCH("/levels/:level_id", floorHandler.UpdateLevel)
	internal.DELETE("/levels/:level_id", floorHandler.DeleteLevel)

	internal.GET("/levels/:level_id/list", floorHandler.GetOpenListByLevel)
	internal.POST("/levels/:level_id/items", floorHandler.AddItemToLevel)

	internal.PATCH("/lists/:list_id/items/reorder", floorHandler.ReorderListItems)
	internal.PATCH("/lists/:list_id/items/:item_id", floorHandler.UpdateListItem)
	internal.DELETE("/lists/:list_id/items/:item_id", floorHandler.DeleteListItem)

	internal.POST("/print/preview", printHandler.PreviewBatch)
	internal.POST("/print/execute", printHandler.ExecuteBatch)
	internal.POST("/print/ondemand", printHandler.PrintOnDemand)
	internal.POST("/print/ondemand/validate", auditHandler.ValidateOnDemand)
	internal.POST("/print/dispatch-tcp", printHandler.DispatchTCP)
	internal.POST("/print/outdated", printHandler.PrintOutdated)

	internal.POST("/floor/items-status", auditHandler.EvaluateFloorItems)
	internal.GET("/printed-items", auditHandler.ListPrintedItems)
	internal.GET("/price-alerts", auditHandler.ListPriceAlerts)
	internal.POST("/price-alerts/run", auditHandler.RunDailyAudit)

	admin := internal.Group("", appmw.RequireAdmin())
	admin.GET("/print-settings", auditHandler.GetPrintSettings)
	admin.PUT("/print-settings", auditHandler.UpdatePrintSettings)

	admin.GET("/users", userHandler.ListUsers)
	admin.POST("/users", userHandler.CreateUser)
	admin.PUT("/users/:user_id", userHandler.UpdateUser)
	admin.PATCH("/users/:user_id/status", userHandler.SetUserStatus)
}
