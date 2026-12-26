package model

// Draft holds what a list shows of an unpublished document of any type.
type Draft struct {
	Document `yaml:",inline"`

	Date string `yaml:"date"`
}
