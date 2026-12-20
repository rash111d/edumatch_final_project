package services

import (
	"testing"
	"time"

	"edumatch/backend/internal/entities"
)

func TestScoreCandidateUsesSixtyTwentyTwentyWeights(t *testing.T) {
	candidate := Candidate{ID: 1, Name: "A", HoursPerWeek: 10, Reliability: 100, Skills: map[string]CandidateSkill{"go": {Level: 3, Verified: true}}}
	got := ScoreCandidate(candidate, []SkillRequirement{{Name: "Go", MinLevel: 3, Weight: 1}}, 10)
	if got.Score != 100 || got.SkillsScore != 100 || got.TimeScore != 100 || got.Reliability != 100 {
		t.Fatalf("unexpected scores: %+v", got)
	}
}

func TestConfirmedSkillScoresHigherThanUnconfirmed(t *testing.T) {
	base := Candidate{ID: 1, HoursPerWeek: 10, Reliability: 50, Skills: map[string]CandidateSkill{"react": {Level: 4}}}
	unconfirmed := ScoreCandidate(base, []SkillRequirement{{Name: "React", MinLevel: 4, Weight: 1}}, 10)
	base.Skills["react"] = CandidateSkill{Level: 4, Verified: true, Source: "peer_review"}
	confirmed := ScoreCandidate(base, []SkillRequirement{{Name: "React", MinLevel: 4, Weight: 1}}, 10)
	if confirmed.Score <= unconfirmed.Score {
		t.Fatalf("verified skill should score higher: %v <= %v", confirmed.Score, unconfirmed.Score)
	}
}

func TestSkillLevelChangesSkillScore(t *testing.T) {
	candidate := Candidate{ID: 1, HoursPerWeek: 10, Reliability: 50, Skills: map[string]CandidateSkill{"go": {Level: 2, Verified: true}}}
	low := ScoreCandidate(candidate, []SkillRequirement{{Name: "Go", MinLevel: 4, Weight: 1}}, 10)
	candidate.Skills["go"] = CandidateSkill{Level: 4, Verified: true}
	high := ScoreCandidate(candidate, []SkillRequirement{{Name: "Go", MinLevel: 4, Weight: 1}}, 10)
	if high.Score <= low.Score || len(low.MissingSkills) == 0 {
		t.Fatalf("level was not reflected: low=%+v high=%+v", low, high)
	}
}

func TestAvailabilityScoreUsesRequestedHours(t *testing.T) {
	candidate := Candidate{ID: 1, HoursPerWeek: 4, Reliability: 50, Skills: map[string]CandidateSkill{}}
	got := ScoreCandidate(candidate, nil, 8)
	if got.TimeScore != 50 {
		t.Fatalf("expected 50 time points, got %v", got.TimeScore)
	}
}

func TestReliabilityScoreComesFromPeerReviewValue(t *testing.T) {
	candidate := Candidate{ID: 1, HoursPerWeek: 10, Reliability: 35, Skills: map[string]CandidateSkill{}}
	got := ScoreCandidate(candidate, nil, 10)
	if got.Reliability != 35 {
		t.Fatalf("expected stored reliability 35, got %v", got.Reliability)
	}
}

func TestCandidateBelowFortyIsNotEligible(t *testing.T) {
	candidate := Candidate{ID: 1, HoursPerWeek: 0, Reliability: 0, Skills: map[string]CandidateSkill{}}
	got := ScoreCandidate(candidate, []SkillRequirement{{Name: "Go", MinLevel: 5, Weight: 1}}, 8)
	if got.Eligible || got.Score >= MinimumCandidateScore {
		t.Fatalf("candidate must fail cutoff: %+v", got)
	}
}

func TestTeamBuilderReturnsThreeVariants(t *testing.T) {
	role := BuilderRole{Name: "Frontend", Candidates: []CandidateScore{
		{Candidate: Candidate{ID: 1, Name: "One"}, Score: 90, Eligible: true},
		{Candidate: Candidate{ID: 2, Name: "Two"}, Score: 80, Eligible: true},
		{Candidate: Candidate{ID: 3, Name: "Three"}, Score: 70, Eligible: true},
	}}
	options := GenerateTeamOptions([]BuilderRole{role})
	if len(options) != 3 {
		t.Fatalf("expected three variants, got %d", len(options))
	}
	if options[0].Members["Frontend"].Candidate.ID == options[1].Members["Frontend"].Candidate.ID {
		t.Fatal("variants should offer different candidates")
	}
}

func TestTeamOptionDoesNotRepeatStudentAcrossRoles(t *testing.T) {
	one := CandidateScore{Candidate: Candidate{ID: 1, Name: "One"}, Score: 90, Eligible: true}
	two := CandidateScore{Candidate: Candidate{ID: 2, Name: "Two"}, Score: 80, Eligible: true}
	options := GenerateTeamOptions([]BuilderRole{{Name: "Frontend", Candidates: []CandidateScore{one, two}}, {Name: "Backend", Candidates: []CandidateScore{one, two}}})
	for _, option := range options {
		seen := map[uint]bool{}
		for _, member := range option.Members {
			if seen[member.Candidate.ID] {
				t.Fatalf("variant %d repeats candidate %d", option.Number, member.Candidate.ID)
			}
			seen[member.Candidate.ID] = true
		}
	}
}

func TestTwoActiveProjectsDisqualifyCandidate(t *testing.T) {
	candidate := Candidate{ID: 1, HoursPerWeek: 40, Reliability: 100, ActiveProjects: 2, Skills: map[string]CandidateSkill{"go": {Level: 5, Verified: true}}}
	got := ScoreCandidate(candidate, []SkillRequirement{{Name: "Go", MinLevel: 1, Weight: 1}}, 1)
	if got.Eligible {
		t.Fatal("candidate with two active projects must be ineligible")
	}
}

func TestUnfilledRoleIsReported(t *testing.T) {
	options := GenerateTeamOptions([]BuilderRole{{Name: "QA", Candidates: nil}})
	if len(options) != 3 || len(options[0].OpenRoles) != 1 || options[0].OpenRoles[0] != "QA" {
		t.Fatalf("missing-role message not returned: %+v", options)
	}
}

func TestPendingInvitationCanBeAccepted(t *testing.T) {
	if !CanTransitionInvitation(entities.InvitationPending, entities.InvitationAccepted) {
		t.Fatal("pending invitation should accept")
	}
}

func TestPendingInvitationCanBeRejected(t *testing.T) {
	if !CanTransitionInvitation(entities.InvitationPending, entities.InvitationRejected) {
		t.Fatal("pending invitation should reject")
	}
}

func TestInvitationCannotBeAnsweredTwice(t *testing.T) {
	if CanTransitionInvitation(entities.InvitationAccepted, entities.InvitationRejected) || CanTransitionInvitation(entities.InvitationRejected, entities.InvitationAccepted) {
		t.Fatal("terminal invitation must not transition")
	}
}

func TestInvitationAcceptanceHonorsTwoProjectLimit(t *testing.T) {
	if CanAcceptInvitation(2, 1, 5, 0) {
		t.Fatal("two active projects should block acceptance")
	}
	if !CanAcceptInvitation(1, 1, 5, 0) {
		t.Fatal("one active project should allow acceptance")
	}
}

func TestInvitationAcceptanceHonorsCapacity(t *testing.T) {
	if CanAcceptInvitation(0, 5, 5, 0) {
		t.Fatal("full project should block acceptance")
	}
}

func TestInvitationAcceptanceHonorsRoleSlot(t *testing.T) {
	if CanAcceptInvitation(0, 2, 5, 1) {
		t.Fatal("filled role must block acceptance")
	}
}

func TestPeerReviewRejectsSelfReview(t *testing.T) {
	if CanSubmitPeerReview(entities.ProjectStatusCompleted, 7, 7, true, true, false) {
		t.Fatal("self review must be forbidden")
	}
}

func TestPeerReviewRequiresCompletedProject(t *testing.T) {
	if CanSubmitPeerReview(entities.ProjectStatusInProgress, 7, 8, true, true, false) {
		t.Fatal("review before completion must be forbidden")
	}
}

func TestPeerReviewRequiresSameTeam(t *testing.T) {
	if CanSubmitPeerReview(entities.ProjectStatusCompleted, 7, 8, true, false, false) {
		t.Fatal("review of outsider must be forbidden")
	}
}

func TestPeerReviewRejectsDuplicate(t *testing.T) {
	if CanSubmitPeerReview(entities.ProjectStatusCompleted, 7, 8, true, true, true) {
		t.Fatal("duplicate peer review must be forbidden")
	}
}

func TestTelegramTokenIsSingleUse(t *testing.T) {
	now := time.Now()
	used := now
	if !IsExpiredOrUsed(&used, now.Add(time.Minute), now) {
		t.Fatal("used Telegram token must be rejected")
	}
	if IsExpiredOrUsed(nil, now.Add(time.Minute), now) {
		t.Fatal("valid fresh Telegram token should remain usable")
	}
}

func TestTelegramTokenExpires(t *testing.T) {
	now := time.Now()
	if !IsExpiredOrUsed(nil, now, now) {
		t.Fatal("expired Telegram token must be rejected")
	}
}
