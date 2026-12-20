package services

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

const MinimumCandidateScore = 40.0

type SkillRequirement struct {
	Name     string
	MinLevel int
	Weight   float64
}

type Candidate struct {
	ID             uint                      `json:"id"`
	Name           string                    `json:"name"`
	HoursPerWeek   int                       `json:"hours_per_week"`
	Reliability    float64                   `json:"reliability"`
	ActiveProjects int                       `json:"active_projects"`
	Skills         map[string]CandidateSkill `json:"-"`
}

type CandidateSkill struct {
	Level    int
	Verified bool
	Source   string
}

type CandidateScore struct {
	Candidate     Candidate `json:"candidate"`
	Score         float64   `json:"score"`
	SkillsScore   float64   `json:"skills_score"`
	TimeScore     float64   `json:"time_score"`
	Reliability   float64   `json:"reliability_score"`
	MatchedSkills []string  `json:"matched_skills"`
	MissingSkills []string  `json:"missing_skills"`
	Reasons       []string  `json:"reasons"`
	Eligible      bool      `json:"eligible"`
}

type BuilderRole struct {
	ID           uint
	Name         string
	HoursPerWeek int
	Requirements []SkillRequirement
	Candidates   []CandidateScore
}

type TeamOption struct {
	Number    int                       `json:"number"`
	Members   map[string]CandidateScore `json:"members"`
	Score     float64                   `json:"score"`
	OpenRoles []string                  `json:"open_roles"`
	Reasons   []string                  `json:"reasons"`
}

func ScoreCandidate(candidate Candidate, requirements []SkillRequirement, requiredHours int) CandidateScore {
	result := CandidateScore{Candidate: candidate}
	weightTotal, skillPoints := 0.0, 0.0
	for _, requirement := range requirements {
		weight := requirement.Weight
		if weight <= 0 {
			weight = 1
		}
		if requirement.MinLevel < 1 {
			requirement.MinLevel = 1
		}
		weightTotal += weight
		skill, ok := candidate.Skills[strings.ToLower(strings.TrimSpace(requirement.Name))]
		if !ok {
			result.MissingSkills = append(result.MissingSkills, requirement.Name)
			continue
		}
		levelFit := math.Min(float64(skill.Level)/float64(requirement.MinLevel), 1)
		verificationFactor := 0.6
		if skill.Verified {
			verificationFactor = 1
		}
		skillPoints += weight * levelFit * verificationFactor
		if skill.Level >= requirement.MinLevel {
			result.MatchedSkills = append(result.MatchedSkills, requirement.Name)
		}
		if skill.Level < requirement.MinLevel {
			result.MissingSkills = append(result.MissingSkills, fmt.Sprintf("%s (нужен уровень %d)", requirement.Name, requirement.MinLevel))
		}
	}
	if weightTotal > 0 {
		result.SkillsScore = skillPoints / weightTotal * 100
	}
	if requiredHours <= 0 {
		result.TimeScore = 100
	} else {
		result.TimeScore = math.Min(float64(candidate.HoursPerWeek)/float64(requiredHours), 1) * 100
	}
	result.Reliability = clampScore(candidate.Reliability)
	result.Score = roundScore(.6*result.SkillsScore + .2*result.TimeScore + .2*result.Reliability)
	result.Eligible = candidate.ID != 0 && candidate.ActiveProjects < 2 && result.Score >= MinimumCandidateScore
	if len(result.MatchedSkills) > 0 {
		result.Reasons = append(result.Reasons, "Подходят навыки: "+strings.Join(result.MatchedSkills, ", "))
	}
	if len(result.MissingSkills) > 0 {
		result.Reasons = append(result.Reasons, "Недостающие навыки: "+strings.Join(result.MissingSkills, ", "))
	}
	result.Reasons = append(result.Reasons,
		"Навыки: "+formatScore(result.SkillsScore)+"/100 (вес 60%)",
		"Время: "+formatScore(result.TimeScore)+"/100 (вес 20%)",
		"Надёжность по peer review: "+formatScore(result.Reliability)+"/100 (вес 20%)",
	)
	if candidate.ActiveProjects >= 2 {
		result.Reasons = append(result.Reasons, "Недоступен: уже два активных проекта")
	}
	if result.Score < MinimumCandidateScore {
		result.Reasons = append(result.Reasons, "Ниже проходного порога 40 баллов")
	}
	return result
}

func GenerateTeamOptions(roles []BuilderRole) []TeamOption {
	options := make([]TeamOption, 0, 3)
	for variant := 0; variant < 3; variant++ {
		option := TeamOption{Number: variant + 1, Members: map[string]CandidateScore{}}
		used := map[uint]bool{}
		total, filled := 0.0, 0
		for _, role := range roles {
			candidates := append([]CandidateScore(nil), role.Candidates...)
			sort.SliceStable(candidates, func(i, j int) bool { return candidates[i].Score > candidates[j].Score })
			chosen := -1
			eligible := make([]int, 0, len(candidates))
			for index, candidate := range candidates {
				if candidate.Eligible && !used[candidate.Candidate.ID] {
					eligible = append(eligible, index)
				}
			}
			if len(eligible) > 0 {
				chosen = eligible[variant%len(eligible)]
			}
			if chosen < 0 {
				option.OpenRoles = append(option.OpenRoles, role.Name)
				option.Reasons = append(option.Reasons, "Роль «"+role.Name+"» не закрыта: нет свободного кандидата с баллом от 40")
				continue
			}
			selected := candidates[chosen]
			used[selected.Candidate.ID] = true
			option.Members[role.Name] = selected
			total += selected.Score
			filled++
			option.Reasons = append(option.Reasons, "«"+role.Name+"»: "+selected.Candidate.Name+" — "+formatScore(selected.Score)+" баллов")
		}
		if filled > 0 {
			option.Score = roundScore(total / float64(filled))
		}
		if len(option.OpenRoles) > 0 {
			option.Reasons = append(option.Reasons, "Не все обязательные роли закрыты")
		}
		options = append(options, option)
	}
	return options
}

func clampScore(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 100 {
		return 100
	}
	return value
}

func roundScore(value float64) float64 { return math.Round(value*100) / 100 }
func formatScore(value float64) string { return strconv.FormatFloat(roundScore(value), 'f', -1, 64) }
