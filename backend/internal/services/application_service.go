package services

import (
	"edumatch/backend/internal/domain"
	"edumatch/backend/internal/entities"
	"edumatch/backend/internal/repositories"
)

type ApplicationService struct {
	store *repositories.Store
}

func NewApplicationService(store *repositories.Store) *ApplicationService {
	return &ApplicationService{store: store}
}

func (s *ApplicationService) Mine(userID uint) ([]entities.Application, error) {
	return s.store.ApplicationsForUser(userID)
}

func (s *ApplicationService) Incoming(userID uint) ([]entities.Application, error) {
	return s.store.Incoming(userID)
}

func (s *ApplicationService) ChangeStatus(ownerID, applicationID uint, status entities.ApplicationStatus) (*entities.Application, error) {
	if status != entities.ApplicationStatusAccepted && status != entities.ApplicationStatusRejected {
		return nil, domain.ErrValidation
	}
	return s.store.ChangeApplicationStatusAtomic(ownerID, applicationID, status)
}
