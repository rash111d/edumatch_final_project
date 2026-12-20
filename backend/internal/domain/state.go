package domain

import (
	"edumatch/backend/internal/entities"
	"time"
)

func InvitationTransitionAllowed(current, next entities.InvitationStatus) bool {
	return current == entities.InvitationPending && (next == entities.InvitationAccepted || next == entities.InvitationRejected || next == entities.InvitationCancelled)
}

func InvitationAcceptanceAllowed(activeProjects, currentMembers, capacity, filledRoleMembers int) bool {
	return activeProjects < 2 && currentMembers < capacity && filledRoleMembers == 0
}

func PeerReviewAllowed(status entities.ProjectStatus, reviewerID, revieweeID uint, reviewerIsMember, revieweeIsMember, alreadyReviewed bool) bool {
	return status == entities.ProjectStatusCompleted && reviewerIsMember && revieweeIsMember && reviewerID > 0 && revieweeID > 0 && reviewerID != revieweeID && !alreadyReviewed
}

func TelegramTokenUsable(usedAt *time.Time, expiresAt, now time.Time) bool {
	return usedAt == nil && expiresAt.After(now)
}
