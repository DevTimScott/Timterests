package model

// NotesFolder is the bucket folder that holds notes, named before the site called them notes.
const NotesFolder = "articles"

// Note represents a journal note with metadata and content.
type Note struct {
	Document `yaml:",inline"`

	Date string `validate:"required" yaml:"date"`
}

// Validate checks that the Note has the required fields populated.
func (n *Note) Validate() error {
	return ValidateRequired(n)
}
