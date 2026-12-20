package handlers

import (
	"edumatch/backend/internal/domain"
	"edumatch/backend/internal/entities"
	"edumatch/backend/internal/repositories"
	"edumatch/backend/internal/services"
	"edumatch/backend/pkg/response"
	"github.com/gin-gonic/gin"
)

type SmartHandler struct {
	store       *repositories.Store
	builder     *services.TeamBuilderService
	invitations *services.InvitationService
	reviews     *services.PeerReviewService
	telegram    *services.TelegramService
}

func NewSmartHandler(store *repositories.Store, builder *services.TeamBuilderService, invitations *services.InvitationService, reviews *services.PeerReviewService, telegram *services.TelegramService) *SmartHandler {
	return &SmartHandler{store: store, builder: builder, invitations: invitations, reviews: reviews, telegram: telegram}
}

func (h *SmartHandler) Roles(c *gin.Context) {
	projectID, err := paramID(c, "id")
	if err != nil {
		response.Error(c, err)
		return
	}
	roles, err := h.store.ProjectRoles(projectID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, roles)
}
func (h *SmartHandler) SetRoles(c *gin.Context) {
	userID, err := currentUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	projectID, err := paramID(c, "id")
	if err != nil {
		response.Error(c, err)
		return
	}
	var input []services.RoleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, err)
		return
	}
	roles, err := h.builder.SetRoles(userID, projectID, input)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, roles)
}
func (h *SmartHandler) Build(c *gin.Context) {
	userID, err := currentUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	projectID, err := paramID(c, "id")
	if err != nil {
		response.Error(c, err)
		return
	}
	result, err := h.builder.Build(userID, projectID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, result)
}
func (h *SmartHandler) CreateInvitation(c *gin.Context) {
	userID, err := currentUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	projectID, err := paramID(c, "id")
	if err != nil {
		response.Error(c, err)
		return
	}
	var input struct {
		StudentID uint `json:"student_id"`
		RoleID    uint `json:"role_id"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, err)
		return
	}
	if input.StudentID == 0 || input.RoleID == 0 {
		response.Error(c, domain.ErrValidation)
		return
	}
	invitation, err := h.invitations.Create(userID, projectID, input.StudentID, input.RoleID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, invitation)
}
func (h *SmartHandler) InvitationsMine(c *gin.Context) {
	userID, err := currentUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	items, err := h.invitations.Mine(userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, items)
}
func (h *SmartHandler) InvitationsOutgoing(c *gin.Context) {
	userID, err := currentUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	items, err := h.invitations.Outgoing(userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, items)
}
func (h *SmartHandler) RespondInvitation(c *gin.Context) {
	userID, err := currentUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	id, err := paramID(c, "id")
	if err != nil {
		response.Error(c, err)
		return
	}
	var input struct {
		Status entities.InvitationStatus `json:"status"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, err)
		return
	}
	invitation, err := h.invitations.Respond(userID, id, input.Status)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, invitation)
}
func (h *SmartHandler) Review(c *gin.Context) {
	userID, err := currentUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	projectID, err := paramID(c, "id")
	if err != nil {
		response.Error(c, err)
		return
	}
	var input services.PeerReviewInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, err)
		return
	}
	if err := h.reviews.Submit(projectID, userID, input); err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, gin.H{"message": "Отзыв сохранён"})
}
func (h *SmartHandler) CreateTelegramLink(c *gin.Context) {
	userID, err := currentUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	link, err := h.telegram.CreateLink(userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, link)
}
func (h *SmartHandler) TelegramAccount(c *gin.Context) {
	userID, err := currentUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	account, err := h.telegram.Account(userID)
	if err != nil {
		response.OK(c, gin.H{"connected": false})
		return
	}
	response.OK(c, gin.H{"connected": true, "notifications_on": account.NotificationsOn})
}
func (h *SmartHandler) TelegramNotifications(c *gin.Context) {
	userID, err := currentUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	var input struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, err)
		return
	}
	if err := h.telegram.SetNotifications(userID, input.Enabled); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, gin.H{"notifications_on": input.Enabled})
}
func (h *SmartHandler) NotificationHistory(c *gin.Context) {
	userID, err := currentUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	items, err := h.telegram.History(userID, queryInt(c, "limit", 50))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, items)
}
