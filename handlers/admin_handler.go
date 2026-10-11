package handlers

import (
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/services"
	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	adminService *services.AdminService
}

func NewAdminHandler(adminService *services.AdminService) *AdminHandler {
	return &AdminHandler{adminService: adminService}
}

func (h *AdminHandler) Stats(g *gin.Context) {
	stats, err := h.adminService.Stats(g.Request.Context())
	if err != nil {
		g.JSON(500, gin.H{"error": "Failed to load statistics"})
		return
	}
	g.JSON(200, stats)
}

func (h *AdminHandler) ListUsers(g *gin.Context) {
	users, err := h.adminService.ListUsers(g.Request.Context())
	if err != nil {
		g.JSON(500, gin.H{"error": "Failed to load users"})
		return
	}
	g.JSON(200, users)
}

func (h *AdminHandler) UserDetail(g *gin.Context) {
	detail, err := h.adminService.UserDetail(g.Request.Context(), g.Param("user_id"))
	if err != nil {
		g.JSON(404, gin.H{"error": "User not found"})
		return
	}
	g.JSON(200, detail)
}

func isSelf(g *gin.Context) bool {
	actingID, _ := g.Get("user_id")
	return actingID == g.Param("user_id")
}

func (h *AdminHandler) UpdateRole(g *gin.Context) {
	var payload requests.UpdateUserRoleRequest
	if err := g.BindJSON(&payload); err != nil {
		g.JSON(400, gin.H{"error": "Invalid request payload"})
		return
	}
	if isSelf(g) {
		g.JSON(403, gin.H{"error": "You cannot change your own role"})
		return
	}
	if err := h.adminService.SetRole(g.Request.Context(), g.Param("user_id"), payload.Role); err != nil {
		if err == services.ErrInvalidRole {
			g.JSON(400, gin.H{"error": err.Error()})
			return
		}
		g.JSON(500, gin.H{"error": "Failed to update role"})
		return
	}
	g.JSON(200, gin.H{"status": "ok"})
}

func (h *AdminHandler) BlockUser(g *gin.Context) {
	var payload requests.BlockUserRequest
	if err := g.BindJSON(&payload); err != nil {
		g.JSON(400, gin.H{"error": "Invalid request payload"})
		return
	}
	if isSelf(g) {
		g.JSON(403, gin.H{"error": "You cannot block your own account"})
		return
	}
	if err := h.adminService.SetBlocked(g.Request.Context(), g.Param("user_id"), payload.Blocked); err != nil {
		g.JSON(500, gin.H{"error": "Failed to update user"})
		return
	}
	g.JSON(200, gin.H{"status": "ok"})
}
