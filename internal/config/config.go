// Package config reads and writes touchgrass.yml and companies.yml.
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/Rajarshi44/touchgrass/internal/cv"
	"gopkg.in/yaml.v3"
)

// Settings is touchgrass.yml.
type Settings struct {
	Candidate    Candidate    `yaml:"candidate" json:"candidate"`
	Search       Search       `yaml:"search" json:"search"`
	Compensation Compensation `yaml:"compensation" json:"compensation"`
	Wellbeing    Wellbeing    `yaml:"wellbeing" json:"wellbeing"`
	AI           AI           `yaml:"ai" json:"ai"`
	// Sources are job sites searched with your roles, besides the company boards in companies.yml.
	// Missing = every free source; [] = none. See `touchgrass sources`.
	Sources []string `yaml:"sources" json:"sources"`
	Apply   Apply    `yaml:"apply" json:"apply"`
	// CV is how CVs and letters look: theme, accent colour, paper.
	CV cv.Look `yaml:"cv" json:"cv"`
	// Writing is how letters and messages should sound, and the stories they may tell.
	Writing Writing `yaml:"writing,omitempty" json:"writing"`
}

// Writing holds the user's wishes for everything written in their name.
type Writing struct {
	Letters  string  `yaml:"letters,omitempty" json:"letters"`   // tone, length, order, in plain words
	Messages string  `yaml:"messages,omitempty" json:"messages"` // the same for messages to people
	Avoid    string  `yaml:"avoid,omitempty" json:"avoid"`       // words never to use
	Stories  []Story `yaml:"stories,omitempty" json:"stories"`
	Reword   bool    `yaml:"reword,omitempty" json:"reword"` // the AI may choose the words; then the user confirms each text
}

// Story is a piece of work told by the user. Its facts count like those in the CV.
type Story struct {
	Did    string `yaml:"did" json:"did"`
	Hard   string `yaml:"hard,omitempty" json:"hard"`
	Result string `yaml:"result,omitempty" json:"result"`
}

// StoryText is the stories as lines of text; empty when there are none.
func (w Writing) StoryText() string {
	var b strings.Builder
	for _, s := range w.Stories {
		if strings.TrimSpace(s.Did) == "" {
			continue
		}
		b.WriteString("- " + s.Did)
		if s.Hard != "" {
			b.WriteString(" What was hard: " + s.Hard)
		}
		if s.Result != "" {
			b.WriteString(" What changed: " + s.Result)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// Apply controls applying through touchgrass, and the answers it may give for you.
type Apply struct {
	// Mode: approve (you check each application before it is sent), batch (you pick
	// several, then it sends them), or auto (it applies to good matches after each scan).
	Mode     string  `yaml:"mode" json:"mode"`
	MinScore float64 `yaml:"min_score" json:"min_score"` // auto mode: only jobs scored at least this
	DailyCap int     `yaml:"daily_cap" json:"daily_cap"` // at most this many applications a day sent by touchgrass
	// AutoScore is how many of the best new jobs auto mode scores after each scan, with the
	// connected AI. 0 = 10, -1 = none (it then applies only to jobs the user scored).
	AutoScore int `yaml:"auto_score" json:"auto_score"`
	// AutoSameCV makes auto mode send the user's general CV instead of writing one for each job.
	AutoSameCV bool `yaml:"auto_same_cv" json:"auto_same_cv"`
	// AuthorizedCountries are where you may already work without a visa.
	AuthorizedCountries []string `yaml:"authorized_countries" json:"authorized_countries"`
	SalaryExpectation   string   `yaml:"salary_expectation" json:"salary_expectation"`
	AvailableFrom       string   `yaml:"available_from" json:"available_from"`
	WillingToRelocate   bool     `yaml:"willing_to_relocate" json:"willing_to_relocate"`
	RelocateChosen      bool     `yaml:"relocate_to_chosen_places,omitempty" json:"relocate_to_chosen_places"` // yes, for jobs in the places of the search
	HowDidYouHear       string   `yaml:"how_did_you_hear" json:"how_did_you_hear"`
	Pronouns            string   `yaml:"pronouns" json:"pronouns"`
	School              string   `yaml:"school" json:"school"`
	Degree              string   `yaml:"degree" json:"degree"`
	// AcceptNotices lets touchgrass tick privacy-notice and consent boxes for you.
	AcceptNotices bool `yaml:"accept_privacy_notices" json:"accept_privacy_notices"`
	// Answers are your own answers to questions forms ask, keyed by words in the question.
	Answers map[string]string `yaml:"answers" json:"answers"`
	// Facts are the answers to the questions most forms ask (apply.Topics), by key.
	Facts map[string]string `yaml:"facts" json:"facts"`
}

type Candidate struct {
	Name     string   `yaml:"name" json:"name"`
	Email    string   `yaml:"email" json:"email"`
	Phone    string   `yaml:"phone" json:"phone"`
	Location string   `yaml:"location" json:"location"`
	Links    []string `yaml:"links" json:"links"`
	// Headline is a one-line pitch used in outreach and cover letters.
	Headline string `yaml:"headline" json:"headline"`
	// GraduationDate (YYYY-MM) marks a student; internships and new-grad roles key off it.
	GraduationDate string `yaml:"graduation_date" json:"graduation_date"`
	// YearsExperience counts professional experience, internships included.
	YearsExperience  float64 `yaml:"years_experience" json:"years_experience"`
	NeedsSponsorship bool    `yaml:"needs_visa_sponsorship_abroad" json:"needs_visa_sponsorship_abroad"`
}

type Search struct {
	// Roles are the job families being targeted, in priority order.
	Roles []string `yaml:"roles" json:"roles"`
	// IncludeKeywords: a title must contain at least one (case-insensitive). Empty = the usual
	// words for the roles, "*" = any title.
	IncludeKeywords []string `yaml:"include_keywords" json:"include_keywords"`
	// ExcludeKeywords: a title containing any of these is dropped.
	ExcludeKeywords []string `yaml:"exclude_keywords" json:"exclude_keywords"`
	// Levels accepted: intern, entry, mid, senior, staff, principal, manager, director.
	Levels []string `yaml:"levels" json:"levels"`
	// MaxYearsRequired drops postings that ask for more years than this. 0 = no limit.
	MaxYearsRequired int `yaml:"max_years_required" json:"max_years_required"`
	// Locations: a posting must match one (country, city or "remote"). Empty = anywhere.
	Locations []string `yaml:"locations" json:"locations"`
	// MaxPostingAgeDays drops older postings. 0 = no limit.
	MaxPostingAgeDays int `yaml:"max_posting_age_days" json:"max_posting_age_days"`
	// AutoScanHours: opening the dashboard scans when the last scan is older than this. 0 = 12, -1 = never.
	AutoScanHours int `yaml:"auto_scan_hours" json:"auto_scan_hours"`
	// NoPeopleSearch stops "Find people" from asking a web search who works at a company.
	NoPeopleSearch bool `yaml:"no_people_search" json:"no_people_search"`
	// Wishes are what the user wants and won't accept, in their own words. Scoring weighs them.
	Wishes string `yaml:"wishes,omitempty" json:"wishes"`
}

type Compensation struct {
	Currency string  `yaml:"currency" json:"currency"`
	Floors   []Floor `yaml:"floors" json:"floors"`
	Notes    string  `yaml:"notes" json:"notes"`
}

// Floor is the minimum acceptable pay for postings in a place.
type Floor struct {
	Where          string  `yaml:"where" json:"where"`
	InternMonthly  float64 `yaml:"intern_monthly" json:"intern_monthly"`
	FullTimeYearly float64 `yaml:"fulltime_yearly" json:"fulltime_yearly"`
	Currency       string  `yaml:"currency" json:"currency"`
}

type Wellbeing struct {
	WeeklyApplicationCap int      `yaml:"weekly_application_cap" json:"weekly_application_cap"`
	RejectionStreakBreak int      `yaml:"rejection_streak_break" json:"rejection_streak_break"`
	DailyMinutesLimit    int      `yaml:"daily_minutes_limit" json:"daily_minutes_limit"`
	RestDays             []string `yaml:"rest_days" json:"rest_days"`
}

type AI struct {
	// Provider: harness (the AI tool you are in), anthropic, openai, gemini, openrouter,
	// groq, deepseek, mistral, xai, together, fireworks, ollama, lmstudio, custom.
	Provider string `yaml:"provider" json:"provider"`
	Model    string `yaml:"model" json:"model"`
	BaseURL  string `yaml:"base_url" json:"base_url"`
	// Language for reports and generated documents.
	Language string `yaml:"language" json:"language"`
	// TriageModel is a cheaper model of the same provider. When set, it takes a quick first
	// look at each job and only jobs that pass get the full scoring.
	TriageModel string `yaml:"triage_model,omitempty" json:"triage_model"`
	// PriceIn and PriceOut are what your model costs per million tokens (input, output), in
	// US dollars. Set them and touchgrass shows what each job cost; leave them out and it shows tokens.
	PriceIn  float64 `yaml:"price_in_per_million,omitempty" json:"price_in_per_million"`
	PriceOut float64 `yaml:"price_out_per_million,omitempty" json:"price_out_per_million"`
}

// Company is one employer board in companies.yml.
type Company struct {
	Name    string `yaml:"name" json:"name"`
	ATS     string `yaml:"ats" json:"ats"`
	Board   string `yaml:"board" json:"board"`
	URL     string `yaml:"url,omitempty" json:"url,omitempty"`
	Enabled *bool  `yaml:"enabled,omitempty" json:"enabled,omitempty"`
	Notes   string `yaml:"notes,omitempty" json:"notes,omitempty"`
}

func (c Company) IsEnabled() bool { return c.Enabled == nil || *c.Enabled }

type companiesFile struct {
	Companies []Company `yaml:"companies" json:"companies"`
}

// LoadSettings reads touchgrass.yml.
func LoadSettings(path string) (Settings, error) {
	var s Settings
	b, err := os.ReadFile(path)
	if err != nil {
		return s, err
	}
	if err := yaml.Unmarshal(b, &s); err != nil {
		return s, fmt.Errorf("%s: %w", path, err)
	}
	s.normalize()
	return s, nil
}

func (s *Settings) normalize() {
	for i, l := range s.Search.Levels {
		s.Search.Levels[i] = strings.ToLower(strings.TrimSpace(l))
	}
	if s.Search.AutoScanHours == 0 {
		s.Search.AutoScanHours = 12
	}
	if s.AI.Provider == "" {
		s.AI.Provider = "auto"
	}
	if s.AI.Language == "" {
		s.AI.Language = "en"
	}
	if s.Compensation.Currency == "" {
		s.Compensation.Currency = "USD"
	}
	switch s.Apply.Mode {
	case "approve", "batch", "auto":
	default:
		s.Apply.Mode = "approve"
	}
	if s.Apply.MinScore == 0 {
		s.Apply.MinScore = 4
	}
	if s.Apply.DailyCap == 0 {
		s.Apply.DailyCap = 5
	}
	if s.Apply.AutoScore == 0 {
		s.Apply.AutoScore = 10
	}
	if s.Apply.HowDidYouHear == "" {
		s.Apply.HowDidYouHear = "Company website"
	}
}

// SaveSettings writes touchgrass.yml.
func SaveSettings(path string, s Settings) error {
	b, err := yaml.Marshal(s)
	if err != nil {
		return err
	}
	return WriteWhole(path, b, 0o644)
}

// Check reports a value that cannot be meant.
func (s Settings) Check() error {
	if len(s.Search.Roles) == 0 {
		return errors.New("name at least one job you want")
	}
	if s.Candidate.YearsExperience < 0 || s.Candidate.YearsExperience > 60 {
		return errors.New("years of experience must be between 0 and 60")
	}
	return nil
}

// LoadCompanies reads companies.yml. A missing file is an empty list.
func LoadCompanies(path string) ([]Company, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var f companiesFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for i := range f.Companies {
		f.Companies[i].ATS = strings.ToLower(strings.TrimSpace(f.Companies[i].ATS))
	}
	return f.Companies, nil
}

// SaveCompanies writes companies.yml.
func SaveCompanies(path string, cs []Company) error {
	b, err := yaml.Marshal(companiesFile{Companies: cs})
	if err != nil {
		return err
	}
	return WriteWhole(path, b, 0o644)
}
