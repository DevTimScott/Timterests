package model

// Note represents a journal note with metadata and content.
type Note struct {
	Document `yaml:",inline"`

	Date    string `validate:"required" yaml:"date"`
	Updated string `yaml:"updated"`
	Project string `yaml:"project"`
}

// Validate checks that the Note has the required fields populated.
func (n *Note) Validate() error {
	return ValidateRequired(n)
}
