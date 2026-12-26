package model

import "strings"

// Note represents a journal note with metadata and content.
type Note struct {
	Document `yaml:",inline"`

	Date    string `validate:"required" yaml:"date"`
	Updated string `yaml:"updated"`
	Project string `yaml:"project"`
}

// Year returns the year in the note's date.
func (n *Note) Year() string {
	year, _, _ := strings.Cut(n.Date, "-")

	return year
}

// Validate checks that the Note has the required fields populated.
func (n *Note) Validate() error {
	return ValidateRequired(n)
}
