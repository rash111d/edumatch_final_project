package repositories

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"edumatch/backend/internal/domain"
	"edumatch/backend/internal/entities"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (s *Store) FindBuilderProject(projectID uint) (*entities.Project, error) {
	var project entities.Project
	err := s.db.Preload("Roles.RequiredSkills.Skill").First(&project, projectID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	return &project, err
}

func (s *Store) ReplaceProjectRoles(projectID uint, roles []entities.ProjectRole) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var members, pending int64
		if err := tx.Model(&entities.ProjectMember{}).Where("project_id = ? AND project_role_id IS NOT NULL", projectID).Count(&members).Error; err != nil {
			return err
		}
		if err := tx.Model(&entities.Invitation{}).Where("project_id = ? AND status = ?", projectID, entities.InvitationPending).Count(&pending).Error; err != nil {
			return err
		}
		if members > 0 || pending > 0 {
			return domain.ErrConflict
		}
		if err := tx.Model(&entities.ProjectRole{}).Where("project_id = ?", projectID).Delete(&entities.ProjectRole{}).Error; err != nil {
			return err
		}
		for i := range roles {
			roles[i].ID = 0
			roles[i].ProjectID = projectID
			if err := tx.Create(&roles[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) ChangeApplicationStatusAtomic(ownerID, applicationID uint, status entities.ApplicationStatus) (*entities.Application, error) {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var app entities.Application
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Project").First(&app, applicationID).Error; err != nil {
			return domain.ErrNotFound
		}
		if app.Project.OwnerID != ownerID {
			return domain.ErrForbidden
		}
		if app.Status != entities.ApplicationStatusPending {
			return domain.ErrConflict
		}
		if status != entities.ApplicationStatusAccepted && status != entities.ApplicationStatusRejected {
			return domain.ErrValidation
		}
		if status == entities.ApplicationStatusAccepted {
			var project entities.Project
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&project, app.ProjectID).Error; err != nil {
				return domain.ErrNotFound
			}
			if project.Status == entities.ProjectStatusCompleted || project.Status == entities.ProjectStatusArchived {
				return domain.ErrConflict
			}
			var applicant entities.User
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&applicant, app.UserID).Error; err != nil {
				return domain.ErrNotFound
			}
			var members, active, alreadyMember int64
			if err := tx.Model(&entities.ProjectMember{}).Where("project_id = ?", app.ProjectID).Count(&members).Error; err != nil {
				return err
			}
			if int(members) >= project.Capacity {
				return domain.ErrConflict
			}
			if err := tx.Model(&entities.ProjectMember{}).Where("project_id = ? AND user_id = ?", project.ID, app.UserID).Count(&alreadyMember).Error; err != nil {
				return err
			}
			if alreadyMember > 0 {
				return domain.ErrConflict
			}
			if err := tx.Table("project_members pm").Joins("JOIN projects p ON p.id = pm.project_id").Where("pm.user_id = ? AND p.status = ?", app.UserID, entities.ProjectStatusInProgress).Count(&active).Error; err != nil {
				return err
			}
			if active >= 2 {
				return domain.ErrConflict
			}
			member := entities.ProjectMember{ProjectID: app.ProjectID, UserID: app.UserID, Role: entities.MemberRoleMember}
			if err := tx.Create(&member).Error; err != nil {
				return err
			}
			if err := tx.Model(&entities.Project{}).Where("id = ? AND status = ?", app.ProjectID, entities.ProjectStatusOpen).Update("status", entities.ProjectStatusInProgress).Error; err != nil {
				return err
			}
		}
		app.Status = status
		if err := tx.Save(&app).Error; err != nil {
			return err
		}
		title, body, typ := "Заявка отклонена", "Ваша заявка в проект «"+app.Project.Title+"» отклонена", "application_rejected"
		if status == entities.ApplicationStatusAccepted {
			title, body, typ = "Заявка принята", "Ваша заявка в проект «"+app.Project.Title+"» принята", "application_accepted"
		}
		notice := entities.Notification{UserID: app.UserID, Type: typ, Title: title, Body: body, Link: "/applications", DedupeKey: "application-response:" + formatUint(app.ID) + ":" + string(status)}
		return persistNotification(tx, &notice)
	})
	if err != nil {
		return nil, err
	}
	return s.FindApplicationByID(applicationID)
}

func (s *Store) CreateApplicationAtomic(app *entities.Application, applicantName string) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var project entities.Project
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&project, app.ProjectID).Error; err != nil {
			return domain.ErrNotFound
		}
		if project.OwnerID == app.UserID || project.Status == entities.ProjectStatusCompleted || project.Status == entities.ProjectStatusArchived {
			return domain.ErrConflict
		}
		var members int64
		if err := tx.Model(&entities.ProjectMember{}).Where("project_id = ?", project.ID).Count(&members).Error; err != nil {
			return err
		}
		if int(members) >= project.Capacity {
			return domain.ErrConflict
		}
		var existing int64
		if err := tx.Model(&entities.Application{}).Where("project_id = ? AND user_id = ?", project.ID, app.UserID).Count(&existing).Error; err != nil {
			return err
		}
		if existing > 0 {
			return domain.ErrConflict
		}
		var member int64
		if err := tx.Model(&entities.ProjectMember{}).Where("project_id = ? AND user_id = ?", project.ID, app.UserID).Count(&member).Error; err != nil {
			return err
		}
		if member > 0 {
			return domain.ErrConflict
		}
		if err := tx.Create(app).Error; err != nil {
			return err
		}
		notice := entities.Notification{UserID: project.OwnerID, Type: "application_created", Title: "Новая заявка", Body: applicantName + " отправил заявку в проект «" + project.Title + "»", Link: "/applications", DedupeKey: "application:" + formatUint(app.ID)}
		return persistNotification(tx, &notice)
	})
}

func (s *Store) ProjectRoles(projectID uint) ([]entities.ProjectRole, error) {
	var roles []entities.ProjectRole
	err := s.db.Preload("RequiredSkills.Skill").Where("project_id = ?", projectID).Order("id ASC").Find(&roles).Error
	return roles, err
}

func (s *Store) PromoteProjectAuthor(userID uint) error {
	return s.db.Model(&entities.User{}).Where("id = ? AND role = ?", userID, entities.UserRoleStudent).Update("role", entities.UserRoleProjectAuthor).Error
}

func (s *Store) SetUserSkillVerification(userID uint, name string, source entities.VerificationSource, reference string) error {
	var skill entities.Skill
	if err := s.db.Where("LOWER(name) = LOWER(?)", strings.TrimSpace(name)).First(&skill).Error; err != nil {
		return domain.ErrNotFound
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		var mapping entities.UserSkill
		if err := tx.Where("user_id = ? AND skill_id = ?", userID, skill.ID).First(&mapping).Error; err != nil {
			return domain.ErrValidation
		}
		mapping.Source = source
		mapping.Verified = false
		if err := tx.Save(&mapping).Error; err != nil {
			return err
		}
		verification := entities.SkillVerification{UserID: userID, SkillID: skill.ID, Source: source, Reference: reference}
		return tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}, {Name: "skill_id"}}, DoUpdates: clause.Assignments(map[string]any{"source": source, "reference": reference, "created_at": time.Now()})}).Create(&verification).Error
	})
}

func (s *Store) SetUserSkillLevel(userID uint, name string, level int) error {
	var skill entities.Skill
	if err := s.db.Where("LOWER(name) = LOWER(?)", strings.TrimSpace(name)).First(&skill).Error; err != nil {
		return domain.ErrNotFound
	}
	mapping := entities.UserSkill{UserID: userID, SkillID: skill.ID, Level: level}
	return s.db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}, {Name: "skill_id"}}, DoUpdates: clause.Assignments(map[string]any{"level": level, "updated_at": time.Now()})}).Create(&mapping).Error
}

func (s *Store) VerifyUserSkill(userID, skillID, reviewerID uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&entities.UserSkill{}).Where("user_id = ? AND skill_id = ?", userID, skillID).Updates(map[string]any{"verified": true, "updated_at": time.Now()})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return domain.ErrNotFound
		}
		var verification entities.SkillVerification
		if err := tx.Where("user_id = ? AND skill_id = ?", userID, skillID).First(&verification).Error; err != nil {
			return domain.ErrNotFound
		}
		verification.VerifiedBy = reviewerID
		return tx.Save(&verification).Error
	})
}

func (s *Store) BuilderCandidates(projectID uint) ([]entities.User, map[uint]int, error) {
	var users []entities.User
	err := s.db.Model(&entities.User{}).
		Where("users.id <> (SELECT owner_id FROM projects WHERE id = ?)", projectID).
		Where("NOT EXISTS (SELECT 1 FROM project_members pm WHERE pm.project_id = ? AND pm.user_id = users.id)", projectID).
		Preload("Skills").Preload("SkillDetails.Skill").Find(&users).Error
	if err != nil {
		return nil, nil, err
	}
	var rows []struct {
		UserID uint
		Count  int
	}
	err = s.db.Table("project_members pm").Select("pm.user_id, COUNT(*) AS count").
		Joins("JOIN projects p ON p.id = pm.project_id").
		Where("p.status = ? AND pm.user_id IN ?", entities.ProjectStatusInProgress, userIDs(users)).
		Group("pm.user_id").Scan(&rows).Error
	counts := make(map[uint]int, len(rows))
	for _, row := range rows {
		counts[row.UserID] = row.Count
	}
	return users, counts, err
}

func userIDs(users []entities.User) []uint {
	ids := make([]uint, 0, len(users))
	for _, user := range users {
		ids = append(ids, user.ID)
	}
	if len(ids) == 0 {
		return []uint{0}
	}
	return ids
}

func (s *Store) CreateInvitation(invitation *entities.Invitation) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var project entities.Project
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&project, invitation.ProjectID).Error; err != nil {
			return domain.ErrNotFound
		}
		if project.Status == entities.ProjectStatusCompleted || project.Status == entities.ProjectStatusArchived {
			return domain.ErrConflict
		}
		var role entities.ProjectRole
		if err := tx.Where("id = ? AND project_id = ?", invitation.ProjectRoleID, invitation.ProjectID).First(&role).Error; err != nil {
			return domain.ErrNotFound
		}
		var candidate entities.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&candidate, invitation.InviteeID).Error; err != nil {
			return domain.ErrNotFound
		}
		var active int64
		if err := tx.Table("project_members pm").Joins("JOIN projects p ON p.id = pm.project_id").Where("pm.user_id = ? AND p.status = ?", candidate.ID, entities.ProjectStatusInProgress).Count(&active).Error; err != nil {
			return err
		}
		if active >= 2 {
			return domain.ErrConflict
		}
		var memberCount, roleCount int64
		if err := tx.Model(&entities.ProjectMember{}).Where("project_id = ?", project.ID).Count(&memberCount).Error; err != nil {
			return err
		}
		if int(memberCount) >= project.Capacity {
			return domain.ErrConflict
		}
		if err := tx.Model(&entities.ProjectMember{}).Where("project_id = ? AND project_role_id = ?", project.ID, role.ID).Count(&roleCount).Error; err != nil {
			return err
		}
		if roleCount > 0 {
			return domain.ErrConflict
		}
		var alreadyMember int64
		if err := tx.Model(&entities.ProjectMember{}).Where("project_id = ? AND user_id = ?", project.ID, candidate.ID).Count(&alreadyMember).Error; err != nil {
			return err
		}
		if alreadyMember > 0 {
			return domain.ErrConflict
		}
		var existing entities.Invitation
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("project_id = ? AND invitee_id = ? AND project_role_id = ?", invitation.ProjectID, invitation.InviteeID, invitation.ProjectRoleID).First(&existing).Error
		if err == nil {
			if existing.Status == entities.InvitationPending {
				return domain.ErrConflict
			}
			existing.InviterID, existing.Status = invitation.InviterID, entities.InvitationPending
			if err := tx.Save(&existing).Error; err != nil {
				return err
			}
			invitation.ID = existing.ID
		} else {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			if err := tx.Create(invitation).Error; err != nil {
				return err
			}
		}
		notice := entities.Notification{UserID: candidate.ID, Type: "project_invitation", Title: "Приглашение в проект", Body: "Вас пригласили в проект «" + project.Title + "» на роль «" + role.Name + "»", Link: "/invitations", DedupeKey: "invitation:" + formatUint(invitation.ID) + ":" + strconv.FormatInt(time.Now().UnixNano(), 10), ActionKind: "invitation", ActionID: invitation.ID}
		return persistNotification(tx, &notice)
	})
}

func (s *Store) Invitation(id uint) (*entities.Invitation, error) {
	var invitation entities.Invitation
	err := s.db.Preload("Project").Preload("Invitee").Preload("ProjectRole").First(&invitation, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	return &invitation, err
}

func (s *Store) InvitationsForUser(userID uint, outgoing bool) ([]entities.Invitation, error) {
	var invitations []entities.Invitation
	query := s.db.Preload("Project").Preload("Invitee").Preload("ProjectRole")
	if outgoing {
		query = query.Where("inviter_id = ?", userID)
	} else {
		query = query.Where("invitee_id = ?", userID)
	}
	err := query.Order("created_at DESC").Find(&invitations).Error
	return invitations, err
}

func (s *Store) RespondInvitation(invitationID, actorID uint, next entities.InvitationStatus) (*entities.Invitation, error) {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var invitation entities.Invitation
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Project").Preload("Invitee").Preload("ProjectRole").First(&invitation, invitationID).Error; err != nil {
			return domain.ErrNotFound
		}
		if !domain.InvitationTransitionAllowed(invitation.Status, next) {
			return domain.ErrConflict
		}
		if next == entities.InvitationCancelled {
			if invitation.InviterID != actorID {
				return domain.ErrForbidden
			}
		} else if invitation.InviteeID != actorID {
			return domain.ErrForbidden
		}
		if next == entities.InvitationAccepted {
			var project entities.Project
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&project, invitation.ProjectID).Error; err != nil {
				return err
			}
			if project.Status == entities.ProjectStatusCompleted || project.Status == entities.ProjectStatusArchived {
				return domain.ErrConflict
			}
			var invitee entities.User
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&invitee, actorID).Error; err != nil {
				return domain.ErrNotFound
			}
			var active, members, roleMembers, alreadyMember int64
			if err := tx.Model(&entities.ProjectMember{}).Where("project_id = ? AND user_id = ?", project.ID, actorID).Count(&alreadyMember).Error; err != nil {
				return err
			}
			if alreadyMember > 0 {
				return domain.ErrConflict
			}
			if err := tx.Table("project_members pm").Joins("JOIN projects p ON p.id = pm.project_id").Where("pm.user_id = ? AND p.status = ?", actorID, entities.ProjectStatusInProgress).Count(&active).Error; err != nil {
				return err
			}
			if err := tx.Model(&entities.ProjectMember{}).Where("project_id = ?", invitation.ProjectID).Count(&members).Error; err != nil {
				return err
			}
			if err := tx.Model(&entities.ProjectMember{}).Where("project_id = ? AND project_role_id = ?", invitation.ProjectID, invitation.ProjectRoleID).Count(&roleMembers).Error; err != nil {
				return err
			}
			if !domain.InvitationAcceptanceAllowed(int(active), int(members), project.Capacity, int(roleMembers)) {
				return domain.ErrConflict
			}
			member := entities.ProjectMember{ProjectID: invitation.ProjectID, UserID: actorID, Role: entities.MemberRoleMember, ProjectRoleID: &invitation.ProjectRoleID}
			if err := tx.Create(&member).Error; err != nil {
				return err
			}
			invitation.Project.Status = entities.ProjectStatusInProgress
			if err := tx.Model(&entities.Project{}).Where("id = ? AND status = ?", project.ID, entities.ProjectStatusOpen).Update("status", entities.ProjectStatusInProgress).Error; err != nil {
				return err
			}
		} else if next != entities.InvitationRejected && next != entities.InvitationCancelled {
			return domain.ErrValidation
		}
		invitation.Status = next
		if err := tx.Save(&invitation).Error; err != nil {
			return err
		}
		if next == entities.InvitationAccepted || next == entities.InvitationRejected {
			body := "Приглашение принято"
			typ := "invitation_accepted"
			if next == entities.InvitationRejected {
				body, typ = "Приглашение отклонено", "invitation_rejected"
			}
			notice := entities.Notification{UserID: invitation.InviterID, Type: typ, Title: body, Body: invitation.Invitee.Name + " · проект «" + invitation.Project.Title + "», роль «" + invitation.ProjectRole.Name + "»", Link: "/projects/" + formatUint(invitation.ProjectID), DedupeKey: "invitation-response:" + formatUint(invitation.ID) + ":" + string(next)}
			if err := persistNotification(tx, &notice); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.Invitation(invitationID)
}

func (s *Store) CreatePeerReview(review *entities.PeerReview) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var project entities.Project
		if err := tx.First(&project, review.ProjectID).Error; err != nil {
			return domain.ErrNotFound
		}
		var members int64
		if err := tx.Model(&entities.ProjectMember{}).Where("project_id = ? AND user_id = ?", review.ProjectID, review.ReviewerID).Count(&members).Error; err != nil {
			return err
		}
		reviewerIsMember := members > 0
		if err := tx.Model(&entities.ProjectMember{}).Where("project_id = ? AND user_id = ?", review.ProjectID, review.RevieweeID).Count(&members).Error; err != nil {
			return err
		}
		revieweeIsMember := members > 0
		var duplicate int64
		if err := tx.Model(&entities.PeerReview{}).Where("project_id = ? AND reviewer_id = ? AND reviewee_id = ?", review.ProjectID, review.ReviewerID, review.RevieweeID).Count(&duplicate).Error; err != nil {
			return err
		}
		if !domain.PeerReviewAllowed(project.Status, review.ReviewerID, review.RevieweeID, reviewerIsMember, revieweeIsMember, duplicate > 0) {
			if review.ReviewerID == review.RevieweeID || !reviewerIsMember || !revieweeIsMember {
				return domain.ErrForbidden
			}
			return domain.ErrConflict
		}
		if err := tx.Create(review).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return domain.ErrConflict
			}
			return err
		}
		var avg float64
		if err := tx.Model(&entities.PeerReview{}).Where("reviewee_id = ?", review.RevieweeID).Select("COALESCE(AVG(reliability), 0)").Scan(&avg).Error; err != nil {
			return err
		}
		if err := tx.Model(&entities.User{}).Where("id = ?", review.RevieweeID).Updates(map[string]any{"rating": avg, "reliability": avg * 20}).Error; err != nil {
			return err
		}
		for _, name := range normalizeNames(review.Skills) {
			var skill entities.Skill
			if err := tx.Where("LOWER(name) = LOWER(?)", name).FirstOrCreate(&skill, entities.Skill{Name: name}).Error; err != nil {
				return err
			}
			var owned int64
			if err := tx.Model(&entities.UserSkill{}).Where("user_id = ? AND skill_id = ?", review.RevieweeID, skill.ID).Count(&owned).Error; err != nil {
				return err
			}
			if owned == 0 {
				return domain.ErrValidation
			}
			mapping := entities.UserSkill{UserID: review.RevieweeID, SkillID: skill.ID, Level: 1, Verified: true, Source: entities.VerificationPeerReview}
			if err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}, {Name: "skill_id"}}, DoUpdates: clause.Assignments(map[string]any{"verified": true, "source": entities.VerificationPeerReview, "updated_at": time.Now()})}).Create(&mapping).Error; err != nil {
				return err
			}
			verification := entities.SkillVerification{UserID: review.RevieweeID, SkillID: skill.ID, Source: entities.VerificationPeerReview, VerifiedBy: review.ReviewerID}
			if err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}, {Name: "skill_id"}}, DoNothing: true}).Create(&verification).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) CreateTelegramLinkToken(token *entities.TelegramLinkToken) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		if err := tx.Model(&entities.TelegramLinkToken{}).Where("user_id = ? AND used_at IS NULL", token.UserID).Update("used_at", now).Error; err != nil {
			return err
		}
		return tx.Create(token).Error
	})
}

func (s *Store) ConsumeTelegramLinkToken(hash string, telegramID, chatID int64, now time.Time) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var token entities.TelegramLinkToken
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("token_hash = ?", hash).First(&token).Error; err != nil {
			return domain.ErrNotFound
		}
		if !domain.TelegramTokenUsable(token.UsedAt, token.ExpiresAt, now) {
			return domain.ErrConflict
		}
		var existing entities.TelegramAccount
		if err := tx.Where("user_id = ? OR telegram_id = ?", token.UserID, telegramID).First(&existing).Error; err == nil {
			if existing.TelegramID != telegramID || existing.UserID != token.UserID {
				return domain.ErrConflict
			}
			existing.ChatID = chatID
			if err := tx.Save(&existing).Error; err != nil {
				return err
			}
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		} else if err := tx.Create(&entities.TelegramAccount{UserID: token.UserID, TelegramID: telegramID, ChatID: chatID, NotificationsOn: true}).Error; err != nil {
			return err
		}
		token.UsedAt = &now
		return tx.Save(&token).Error
	})
}

func (s *Store) TelegramAccountByUser(userID uint) (*entities.TelegramAccount, error) {
	var account entities.TelegramAccount
	err := s.db.Where("user_id = ?", userID).First(&account).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	return &account, err
}

func (s *Store) TelegramAccountByChat(chatID int64) (*entities.TelegramAccount, error) {
	var account entities.TelegramAccount
	err := s.db.Where("chat_id = ?", chatID).First(&account).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	return &account, err
}

func (s *Store) SetTelegramNotifications(userID uint, enabled bool) error {
	result := s.db.Model(&entities.TelegramAccount{}).Where("user_id = ?", userID).Update("notifications_on", enabled)
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return result.Error
}

func (s *Store) NotificationHistory(userID uint, limitValue int) ([]entities.NotificationLog, error) {
	var logs []entities.NotificationLog
	err := s.db.Where("user_id = ?", userID).Order("created_at DESC").Limit(limit(limitValue)).Find(&logs).Error
	return logs, err
}

func (s *Store) PendingTelegramLogs(limitValue int) ([]entities.NotificationLog, []int64, error) {
	var logs []entities.NotificationLog
	err := s.db.Table("notification_logs nl").Select("nl.*").Joins("JOIN telegram_accounts ta ON ta.user_id = nl.user_id").
		Where("nl.channel = ? AND ta.notifications_on = true AND nl.status IN ? AND nl.attempts < 3", "telegram", []string{"pending", "failed"}).
		Order("nl.created_at ASC").Limit(limit(limitValue)).Scan(&logs).Error
	if err != nil {
		return nil, nil, err
	}
	chatIDs := make([]int64, len(logs))
	for i := range logs {
		var account entities.TelegramAccount
		if err := s.db.Where("user_id = ?", logs[i].UserID).First(&account).Error; err != nil {
			return nil, nil, err
		}
		chatIDs[i] = account.ChatID
	}
	return logs, chatIDs, nil
}

func (s *Store) UpdateNotificationLog(id uint, status, message string, attempts int, deliveredAt *time.Time) error {
	return s.db.Model(&entities.NotificationLog{}).Where("id = ?", id).Updates(map[string]any{"status": status, "error": message, "attempts": attempts, "delivered_at": deliveredAt}).Error
}

func (s *Store) CreateReminderIfMissing(userID uint, kind, title, body, key string, link string) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		notice := entities.Notification{UserID: userID, Type: kind, Title: title, Body: body, DedupeKey: key, Link: link}
		result := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&notice)
		if result.Error != nil || result.RowsAffected == 0 {
			return result.Error
		}
		var account entities.TelegramAccount
		if err := tx.Where("user_id = ? AND notifications_on = true", userID).First(&account).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return err
		}
		return tx.Create(&entities.NotificationLog{NotificationID: notice.ID, UserID: userID, Type: kind, Text: body, Channel: "telegram", Status: "pending"}).Error
	})
}

func (s *Store) DeadlineProjects(from, until time.Time) ([]entities.Project, error) {
	var projects []entities.Project
	err := s.db.Where("status IN ? AND deadline > ? AND deadline <= ?", []entities.ProjectStatus{entities.ProjectStatusOpen, entities.ProjectStatusInProgress}, from, until).Preload("Members").Find(&projects).Error
	return projects, err
}

func (s *Store) OldPendingInvitations(before time.Time) ([]entities.Invitation, error) {
	var invitations []entities.Invitation
	err := s.db.Where("status = ? AND created_at <= ?", entities.InvitationPending, before).Preload("Project").Find(&invitations).Error
	return invitations, err
}

func (s *Store) CandidateProjects(userID uint) ([]entities.Project, error) {
	return s.ForUser(userID)
}

func (s *Store) UserInvitations(userID uint) ([]entities.Invitation, error) {
	return s.InvitationsForUser(userID, false)
}

func (s *Store) AddMemberRole(projectID, userID uint, roleID uint) error {
	member := entities.ProjectMember{ProjectID: projectID, UserID: userID, Role: entities.MemberRoleMember, ProjectRoleID: &roleID}
	return s.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&member).Error
}

func formatUint(value uint) string { return strconv.FormatUint(uint64(value), 10) }
