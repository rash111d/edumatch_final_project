package services

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
	"time"

	"edumatch/backend/internal/config"
	"edumatch/backend/internal/domain"
	"edumatch/backend/internal/entities"
	"edumatch/backend/internal/repositories"
)

type TeamBuilderService struct{ store *repositories.Store }

func NewTeamBuilderService(store *repositories.Store) *TeamBuilderService {
	return &TeamBuilderService{store: store}
}

type RoleInput struct {
	Name           string               `json:"name"`
	HoursPerWeek   int                  `json:"hours_per_week"`
	RequiredSkills []RequiredSkillInput `json:"required_skills"`
}
type RequiredSkillInput struct {
	Name     string  `json:"name"`
	MinLevel int     `json:"min_level"`
	Weight   float64 `json:"weight"`
}
type TeamBuilderResult struct {
	ProjectID  uint          `json:"project_id"`
	Candidates []BuilderRole `json:"roles"`
	Variants   []TeamOption  `json:"variants"`
}

func (s *TeamBuilderService) SetRoles(ownerID, projectID uint, inputs []RoleInput) ([]entities.ProjectRole, error) {
	project, err := s.store.FindBuilderProject(projectID)
	if err != nil {
		return nil, err
	}
	if project.OwnerID != ownerID {
		return nil, domain.ErrForbidden
	}
	if len(inputs) == 0 || len(inputs) > 12 {
		return nil, domain.ErrValidation
	}
	roles := make([]entities.ProjectRole, 0, len(inputs))
	seen := map[string]bool{}
	for _, input := range inputs {
		name := strings.TrimSpace(input.Name)
		if len(name) < 2 || len(name) > 120 || input.HoursPerWeek < 1 || input.HoursPerWeek > 80 || len(input.RequiredSkills) == 0 || len(input.RequiredSkills) > 20 {
			return nil, domain.ErrValidation
		}
		if seen[strings.ToLower(name)] {
			return nil, domain.ErrValidation
		}
		seen[strings.ToLower(name)] = true
		skillNames := make([]string, 0, len(input.RequiredSkills))
		for _, req := range input.RequiredSkills {
			skillNames = append(skillNames, req.Name)
		}
		skills, e := s.store.FindOrCreate(skillNames)
		if e != nil {
			return nil, e
		}
		byName := map[string]uint{}
		for _, skill := range skills {
			byName[strings.ToLower(skill.Name)] = skill.ID
		}
		role := entities.ProjectRole{Name: name, ProjectID: projectID, HoursPerWeek: input.HoursPerWeek}
		for _, req := range input.RequiredSkills {
			if strings.TrimSpace(req.Name) == "" || req.MinLevel < 1 || req.MinLevel > 5 || req.Weight <= 0 || req.Weight > 100 {
				return nil, domain.ErrValidation
			}
			role.RequiredSkills = append(role.RequiredSkills, entities.RequiredSkill{SkillID: byName[strings.ToLower(strings.TrimSpace(req.Name))], MinLevel: req.MinLevel, Weight: req.Weight})
		}
		roles = append(roles, role)
	}
	if err := s.store.ReplaceProjectRoles(projectID, roles); err != nil {
		return nil, err
	}
	return s.store.ProjectRoles(projectID)
}

func (s *TeamBuilderService) Build(ownerID, projectID uint) (*TeamBuilderResult, error) {
	project, err := s.store.FindBuilderProject(projectID)
	if err != nil {
		return nil, err
	}
	if project.OwnerID != ownerID {
		return nil, domain.ErrForbidden
	}
	if len(project.Roles) == 0 {
		return nil, domain.ErrValidation
	}
	users, activeCounts, err := s.store.BuilderCandidates(projectID)
	if err != nil {
		return nil, err
	}
	result := &TeamBuilderResult{ProjectID: projectID}
	for _, role := range project.Roles {
		builderRole := BuilderRole{ID: role.ID, Name: role.Name, HoursPerWeek: role.HoursPerWeek}
		for _, required := range role.RequiredSkills {
			builderRole.Requirements = append(builderRole.Requirements, SkillRequirement{Name: required.Skill.Name, MinLevel: required.MinLevel, Weight: required.Weight})
		}
		for _, user := range users {
			candidate := Candidate{ID: user.ID, Name: user.Name, HoursPerWeek: user.HoursPerWeek, Reliability: user.Reliability, ActiveProjects: activeCounts[user.ID], Skills: map[string]CandidateSkill{}}
			for _, skill := range user.Skills {
				candidate.Skills[strings.ToLower(skill.Name)] = CandidateSkill{Level: 1}
			}
			for _, detail := range user.SkillDetails {
				candidate.Skills[strings.ToLower(detail.Skill.Name)] = CandidateSkill{Level: detail.Level, Verified: detail.Verified, Source: string(detail.Source)}
			}
			builderRole.Candidates = append(builderRole.Candidates, ScoreCandidate(candidate, builderRole.Requirements, role.HoursPerWeek))
		}
		sortCandidateScores(builderRole.Candidates)
		result.Candidates = append(result.Candidates, builderRole)
	}
	result.Variants = GenerateTeamOptions(result.Candidates)
	return result, nil
}

type InvitationService struct{ store *repositories.Store }

func NewInvitationService(store *repositories.Store) *InvitationService {
	return &InvitationService{store: store}
}
func (s *InvitationService) Create(ownerID, projectID, studentID, roleID uint) (*entities.Invitation, error) {
	project, err := s.store.FindBuilderProject(projectID)
	if err != nil {
		return nil, err
	}
	if project.OwnerID != ownerID {
		return nil, domain.ErrForbidden
	}
	if studentID == ownerID {
		return nil, domain.ErrValidation
	}
	inv := entities.Invitation{ProjectID: projectID, InviteeID: studentID, ProjectRoleID: roleID, InviterID: ownerID, Status: entities.InvitationPending}
	if err := s.store.CreateInvitation(&inv); err != nil {
		return nil, err
	}
	fresh, err := s.store.Invitation(inv.ID)
	if err != nil {
		return nil, err
	}
	return fresh, nil
}
func (s *InvitationService) Respond(userID, invitationID uint, status entities.InvitationStatus) (*entities.Invitation, error) {
	return s.store.RespondInvitation(invitationID, userID, status)
}
func (s *InvitationService) Mine(userID uint) ([]entities.Invitation, error) {
	return s.store.UserInvitations(userID)
}
func (s *InvitationService) Outgoing(userID uint) ([]entities.Invitation, error) {
	return s.store.InvitationsForUser(userID, true)
}

type PeerReviewService struct{ store *repositories.Store }

func NewPeerReviewService(store *repositories.Store) *PeerReviewService {
	return &PeerReviewService{store: store}
}

type PeerReviewInput struct {
	RevieweeID  uint     `json:"reviewee_id"`
	Reliability int      `json:"reliability"`
	Skills      []string `json:"skills"`
	Comment     string   `json:"comment"`
}

func (s *PeerReviewService) Submit(projectID, reviewerID uint, input PeerReviewInput) error {
	if input.RevieweeID == 0 || input.RevieweeID == reviewerID || input.Reliability < 1 || input.Reliability > 5 || len(input.Skills) > 12 || len(input.Comment) > 1200 {
		return domain.ErrValidation
	}
	for _, skill := range input.Skills {
		if len(strings.TrimSpace(skill)) < 1 || len(skill) > 80 {
			return domain.ErrValidation
		}
	}
	return s.store.CreatePeerReview(&entities.PeerReview{ProjectID: projectID, ReviewerID: reviewerID, RevieweeID: input.RevieweeID, Reliability: input.Reliability, Skills: uniqueNames(input.Skills), Comment: strings.TrimSpace(input.Comment)})
}

type TelegramService struct {
	store *repositories.Store
	cfg   config.Config
}

func NewTelegramService(store *repositories.Store, cfg config.Config) *TelegramService {
	return &TelegramService{store: store, cfg: cfg}
}

type TelegramLink struct {
	DeepLink  string    `json:"deep_link"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (s *TelegramService) CreateLink(userID uint) (TelegramLink, error) {
	username := strings.TrimPrefix(strings.TrimSpace(s.cfg.TelegramBotUsername), "@")
	if username == "" || strings.TrimSpace(s.cfg.TelegramBotToken) == "" {
		return TelegramLink{}, domain.ErrTelegramNotConfigured
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return TelegramLink{}, err
	}
	token := hex.EncodeToString(raw)
	expires := time.Now().Add(10 * time.Minute)
	if err := s.store.CreateTelegramLinkToken(&entities.TelegramLinkToken{UserID: userID, TokenHash: hashLinkToken(token), ExpiresAt: expires}); err != nil {
		return TelegramLink{}, err
	}
	return TelegramLink{DeepLink: "https://t.me/" + username + "?start=" + token, ExpiresAt: expires}, nil
}
func (s *TelegramService) ConsumeLink(token string, telegramID, chatID int64) error {
	if token == "" || len(token) > 128 || telegramID <= 0 || chatID == 0 {
		return domain.ErrValidation
	}
	return s.store.ConsumeTelegramLinkToken(hashLinkToken(token), telegramID, chatID, time.Now())
}
func (s *TelegramService) SetNotifications(userID uint, enabled bool) error {
	return s.store.SetTelegramNotifications(userID, enabled)
}
func (s *TelegramService) History(userID uint, limit int) ([]entities.NotificationLog, error) {
	return s.store.NotificationHistory(userID, limit)
}
func (s *TelegramService) Account(userID uint) (*entities.TelegramAccount, error) {
	return s.store.TelegramAccountByUser(userID)
}
func hashLinkToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
func IsExpiredOrUsed(usedAt *time.Time, expiresAt, now time.Time) bool {
	return !domain.TelegramTokenUsable(usedAt, expiresAt, now)
}
func CanTransitionInvitation(current, next entities.InvitationStatus) bool {
	return domain.InvitationTransitionAllowed(current, next)
}
func CanAcceptInvitation(activeProjects, currentMembers, capacity, roleMembers int) bool {
	return domain.InvitationAcceptanceAllowed(activeProjects, currentMembers, capacity, roleMembers)
}
func CanSubmitPeerReview(projectStatus entities.ProjectStatus, reviewerID, revieweeID uint, reviewerMember, revieweeMember, alreadyReviewed bool) bool {
	return domain.PeerReviewAllowed(projectStatus, reviewerID, revieweeID, reviewerMember, revieweeMember, alreadyReviewed)
}
func sortCandidateScores(scores []CandidateScore) {
	sort.SliceStable(scores, func(i, j int) bool { return scores[i].Score > scores[j].Score })
}
func uniqueNames(values []string) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		clean := strings.TrimSpace(value)
		key := strings.ToLower(clean)
		if clean != "" && !seen[key] {
			seen[key] = true
			result = append(result, clean)
		}
	}
	return result
}
