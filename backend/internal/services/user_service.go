package services

import (
	"net/url"
	"strings"

	"edumatch/backend/internal/domain"
	"edumatch/backend/internal/entities"
	"edumatch/backend/internal/repositories"
)

type UserService struct {
	store *repositories.Store
}

type UpdateProfileInput struct {
	Name         string   `json:"name"`
	Bio          string   `json:"bio"`
	University   string   `json:"university"`
	Course       int      `json:"course"`
	City         string   `json:"city"`
	AvatarURL    string   `json:"avatar_url"`
	GitHubURL    string   `json:"github_url"`
	PortfolioURL string   `json:"portfolio_url"`
	HoursPerWeek int      `json:"hours_per_week"`
	Certificates []string `json:"certificates"`
	Skills       []string `json:"skills"`
}

type UserSkillLevelInput struct {
	Name  string `json:"name"`
	Level int    `json:"level"`
}
type SkillVerificationInput struct {
	Name      string                      `json:"name"`
	Source    entities.VerificationSource `json:"source"`
	Reference string                      `json:"reference"`
}

func NewUserService(store *repositories.Store) *UserService {
	return &UserService{store: store}
}

func (s *UserService) Me(userID uint) (*entities.User, error) {
	return s.store.FindByID(userID)
}

func (s *UserService) UpdateProfile(userID uint, input UpdateProfileInput) (*entities.User, error) {
	if !required(input.Name, 2) || input.Course < 1 || input.Course > 6 || (input.HoursPerWeek != 0 && (input.HoursPerWeek < 1 || input.HoursPerWeek > 80)) || len(input.GitHubURL) > 500 || len(input.PortfolioURL) > 500 || len(input.Certificates) > 20 || !validHTTPURL(input.GitHubURL) || !validHTTPURL(input.PortfolioURL) {
		return nil, domain.ErrValidation
	}
	for _, certificate := range input.Certificates {
		if !validHTTPURL(certificate) {
			return nil, domain.ErrValidation
		}
	}
	user, err := s.store.FindByID(userID)
	if err != nil {
		return nil, err
	}
	user.Name = strings.TrimSpace(input.Name)
	user.Bio = strings.TrimSpace(input.Bio)
	user.University = strings.TrimSpace(input.University)
	user.Course = input.Course
	user.City = strings.TrimSpace(input.City)
	user.GitHubURL = strings.TrimSpace(input.GitHubURL)
	user.PortfolioURL = strings.TrimSpace(input.PortfolioURL)
	user.Certificates = uniqueNames(input.Certificates)
	if input.HoursPerWeek > 0 {
		user.HoursPerWeek = input.HoursPerWeek
	}
	if input.AvatarURL != "" {
		user.AvatarURL = input.AvatarURL
	}
	skills, err := s.store.FindOrCreate(input.Skills)
	if err != nil {
		return nil, err
	}
	if err := s.store.ReplaceUserSkills(user, skills); err != nil {
		return nil, err
	}
	return s.store.FindByID(userID)
}

func (s *UserService) UpdateSkillLevels(userID uint, items []UserSkillLevelInput) error {
	if len(items) > 30 {
		return domain.ErrValidation
	}
	user, err := s.store.FindByID(userID)
	if err != nil {
		return err
	}
	owned := map[string]bool{}
	for _, skill := range user.Skills {
		owned[strings.ToLower(skill.Name)] = true
	}
	seen := map[string]bool{}
	for _, item := range items {
		name := strings.TrimSpace(item.Name)
		key := strings.ToLower(name)
		if !owned[key] || item.Level < 1 || item.Level > 5 || seen[key] {
			return domain.ErrValidation
		}
		seen[key] = true
		if err := s.store.SetUserSkillLevel(userID, name, item.Level); err != nil {
			return err
		}
	}
	return nil
}

func (s *UserService) RequestSkillVerification(userID uint, input SkillVerificationInput) error {
	if len(input.Reference) > 500 {
		return domain.ErrValidation
	}
	source := input.Source
	if source != entities.VerificationGitHub && source != entities.VerificationPortfolio && source != entities.VerificationCertificate {
		return domain.ErrValidation
	}
	if source == entities.VerificationGitHub && input.Reference == "" {
		user, err := s.store.FindByID(userID)
		if err != nil {
			return err
		}
		input.Reference = user.GitHubURL
	}
	if source == entities.VerificationPortfolio && input.Reference == "" {
		user, err := s.store.FindByID(userID)
		if err != nil {
			return err
		}
		input.Reference = user.PortfolioURL
	}
	if !validHTTPURL(input.Reference) {
		return domain.ErrValidation
	}
	return s.store.SetUserSkillVerification(userID, input.Name, source, input.Reference)
}

func validHTTPURL(value string) bool {
	if strings.TrimSpace(value) == "" {
		return true
	}
	parsed, err := url.ParseRequestURI(strings.TrimSpace(value))
	return err == nil && (parsed.Scheme == "https" || parsed.Scheme == "http") && parsed.Host != ""
}

func (s *UserService) UpdateAvatar(userID uint, avatarURL string) (*entities.User, error) {
	user, err := s.store.FindByID(userID)
	if err != nil {
		return nil, err
	}
	user.AvatarURL = avatarURL
	if err := s.store.Update(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) Search(filters domain.UserFilters) ([]entities.User, int64, error) {
	return s.store.Search(filters)
}

func (s *UserService) PublicProfile(userID uint) (*entities.User, error) {
	return s.store.FindByID(userID)
}

func (s *UserService) VerifySkill(userID, skillID, reviewerID uint) error {
	return s.store.VerifyUserSkill(userID, skillID, reviewerID)
}
