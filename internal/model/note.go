package model

import "strings"

// Note represents a journal note with metadata and content.
type Note struct {
	Document `yaml:",inline"`

	Date    string `validate:"required" yaml:"date"`
	Updated string `yaml:"updated"`
	Project string `yaml:"project"`
	Year    string `yaml:"year"`
}

// CreatedYear returns the year the note was written.
func (n *Note) CreatedYear() string {
	year, _, _ := strings.Cut(n.Date, "-")

	return year
}

// WorkYear returns the year the work was done, or the year the note was written when none is set.
func (n *Note) WorkYear() string {
	if n.Year != "" {
		return n.Year
	}

	return n.CreatedYear()
}

// Validate checks that the Note has the required fields populated.
func (n *Note) Validate() error {
	return ValidateRequired(n)
}
