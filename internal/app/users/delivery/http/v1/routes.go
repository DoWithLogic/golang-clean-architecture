package v1

import (
	"github.com/labstack/echo/v4"
)

func (h *Handlers) MapRoutes(group *echo.Group, authMiddleware echo.MiddlewareFunc) {
	h.registerPublicRoutes(group.Group("/user/public"))
	h.registerPrivateRoutes(group.Group("/user", authMiddleware))
}

func (h *Handlers) registerPublicRoutes(group *echo.Group) {
	group.POST("/login", h.LoginHandler)
	group.POST("/sign-up", h.SignUpHandler)
}

func (h *Handlers) registerPrivateRoutes(group *echo.Group) {
	group.GET("/:id/detail", h.UserDetailByIDHandler)
	group.GET("/contact/:contact_value/detail", h.UserDetailByContactValueHandler)
	group.PATCH("/:id/update", h.UpdateUserHandler)
	group.PUT("/:id/status/transition", h.TransitionUserStatusHandler)
}
