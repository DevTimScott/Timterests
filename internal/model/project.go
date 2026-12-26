package model

import "time"

// Project represents a personal software project.
type Project struct {
	Document `yaml:",inline"`

	Repository string `yaml:"repository"`
	Image      string `yaml:"imagePath"`
	StartDate  string `yaml:"startDate"`
	EndDate    string `yaml:"endDate"`
}

// Timespan returns a formatted date range for display.
func (p *Project) Timespan() string {
	if p.StartDate == "" {
		return ""
	}

	if p.EndDate == "" {
		return monthText(p.StartDate) + " — Present"
	}

	if p.EndDate == p.StartDate {
		return monthText(p.StartDate)
	}

	return monthText(p.StartDate) + " — " + monthText(p.EndDate)
}

// monthText shows a month such as "2025-01" as "Jan 2025", and anything else as it was typed.
func monthText(value string) string {
	month, err := time.Parse("2006-01", value)
	if err != nil {
		return value
	}

	return month.Format("Jan 2006")
}

// Validate checks that the Project has the required fields populated.
func (p *Project) Validate() error {
	return ValidateRequired(p)
}
