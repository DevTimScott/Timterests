package web

import (
	"timterests/cmd/web/components"
	"timterests/internal/model"
)

// NoteCard converts a model.Note to a Card component for display in lists.
func NoteCard(note model.Note) components.Card {
	return components.Card{
		Title:     note.Title,
		Subtitle:  note.Subtitle,
		Date:      note.Date,
		Preview:   note.Preview,
		ImagePath: "",
		Get:       "/notes/" + note.Slug(),
		Tags:      note.Tags,
	}
}

// ProjectCard converts a model.Project to a Card component for display in lists.
func ProjectCard(p model.Project) components.Card {
	return components.Card{
		Title:     p.Title,
		Subtitle:  p.Subtitle,
		Date:      p.Timespan(),
		Preview:   p.Preview,
		ImagePath: p.Image,
		Get:       "/projects/" + p.Slug(),
		Tags:      p.Tags,
	}
}

// LetterCard converts a model.Letter to a Card component for display in lists.
func LetterCard(l model.Letter) components.Card {
	return components.Card{
		Title:     l.Title,
		Subtitle:  l.Subtitle,
		Date:      l.Date,
		Preview:   l.Preview,
		ImagePath: "",
		Get:       "/letters/" + l.Slug(),
		Tags:      l.Tags,
	}
}

// DraftCard converts a draft of any type to a Card component for display in lists.
func DraftCard(d model.Draft) components.Card {
	return components.Card{
		Title:   d.Title,
		Date:    d.Date,
		Preview: d.Preview,
		Get:     documentPath(d.S3Key),
		Tags:    d.Tags,
	}
}

// BookCard converts a model.ReadingList to a Card component for display in lists.
func BookCard(r model.ReadingList) components.Card {
	return components.Card{
		Title:     r.Title,
		Subtitle:  r.Subtitle,
		Date:      "",
		Preview:   r.Preview,
		ImagePath: r.Image,
		Get:       "/reading-list/" + r.Slug(),
		Tags:      r.Tags,
	}
}
