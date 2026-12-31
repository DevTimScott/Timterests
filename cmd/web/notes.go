package web

import (
	"cmp"
	"context"
	"log"
	"net/http"
	"slices"

	"timterests/cmd/web/components"
	apperrors "timterests/internal/errors"

	"timterests/internal/model"
	"timterests/internal/sections"
	"timterests/internal/service"
	"timterests/internal/storage"
)

// NotesYear holds the notes from one year.
type NotesYear struct {
	Year  string
	Notes []model.Note
}

// notesByYear groups notes, which are sorted by date, under the year of each one's date.
func notesByYear(notes []model.Note) []NotesYear {
	var years []NotesYear

	for _, note := range notes {
		if len(years) == 0 || years[len(years)-1].Year != note.Year() {
			years = append(years, NotesYear{Year: note.Year()})
		}

		last := &years[len(years)-1]
		last.Notes = append(last.Notes, note)
	}

	return years
}

// NoteFilters holds the notes page's dropdowns and what is picked in each.
type NoteFilters struct {
	Tag      string
	Tags     []components.FilterOption
	Project  string
	Projects []components.FilterOption
}

// noteTags returns the tags of every note, once for each note that has them.
func noteTags(notes []model.Note) []string {
	var tags []string

	for _, note := range notes {
		tags = append(tags, note.Tags...)
	}

	return tags
}

// tagOptions counts how often each tag is used, most used first, and always includes current.
func tagOptions(tags []string, current string) []components.FilterOption {
	var options []components.FilterOption

	if current != "" {
		options = append(options, components.FilterOption{Value: current, Label: current})
	}

	for _, tag := range tags {
		options = countOption(options, tag, tag)
	}

	return sortOptions(options)
}

// countOption adds one to the option for value, creating it when it isn't listed yet.
func countOption(options []components.FilterOption, value, label string) []components.FilterOption {
	i := slices.IndexFunc(options, func(option components.FilterOption) bool { return option.Value == value })
	if i < 0 {
		return append(options, components.FilterOption{Value: value, Label: label, Count: 1})
	}

	options[i].Count++

	return options
}

// sortOptions orders options by most used, then by name.
func sortOptions(options []components.FilterOption) []components.FilterOption {
	slices.SortFunc(options, func(a, b components.FilterOption) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Label, b.Label))
	})

	return options
}

// projectOptions counts the notes from each project, most used first, and always includes current.
func projectOptions(notes []model.Note, projects []model.Project, current string) []components.FilterOption {
	var options []components.FilterOption

	for _, project := range projects {
		slug := project.Slug()

		count := len(filterNotes(notes, "", slug))
		if count > 0 || slug == current {
			options = append(options, components.FilterOption{Value: slug, Label: project.Title, Count: count})
		}
	}

	return sortOptions(options)
}

// filterNotes returns the notes that have tag and came from project, skipping whichever is empty.
func filterNotes(notes []model.Note, tag, project string) []model.Note {
	var matches []model.Note

	for _, note := range notes {
		if (tag == "" || slices.Contains(note.Tags, tag)) && (project == "" || note.Project == project) {
			matches = append(matches, note)
		}
	}

	return matches
}

// NotesPageHandler renders the notes page, listing only notes that match currentTag and currentProject when set.
// Each filter counts the notes that match the other one, and a project that isn't public is ignored.
func NotesPageHandler(w http.ResponseWriter, r *http.Request, s storage.Storage, currentTag, currentProject string) {
	notes, err := service.ListNotes(r.Context(), s, "all")
	if err != nil {
		HandleError(w, r, apperrors.StorageFailed(err), "NotesPageHandler", "listNotes")

		return
	}

	projects := noteProjects(r.Context(), s, notes)
	if !hasProject(projects, currentProject) {
		currentProject = ""
	}

	filters := NoteFilters{
		Tag:      currentTag,
		Tags:     tagOptions(noteTags(filterNotes(notes, "", currentProject)), currentTag),
		Project:  currentProject,
		Projects: projectOptions(filterNotes(notes, currentTag, ""), projects, currentProject),
	}

	years := notesByYear(filterNotes(notes, currentTag, currentProject))

	err = renderHTML(w, r, http.StatusOK, NotesListPage(years, filters))
	if err != nil {
		HandleError(w, r, apperrors.RenderFailed(err), "NotesPageHandler", "render")
	}
}

func GetNoteHandler(w http.ResponseWriter, r *http.Request, s storage.Storage, slug string) {
	notes, err := service.ListNotes(r.Context(), s, "all")
	if err != nil {
		HandleError(w, r, apperrors.StorageFailed(err), "GetNoteHandler", "listNotes")

		return
	}

	for i, note := range notes {
		if note.Slug() == slug {
			body, err := s.GetDocumentBody(r.Context(), note.S3Key)
			if err != nil {
				HandleError(w, r, apperrors.NotFound(err), "GetNoteHandler", "getBody")

				return
			}

			dc := model.DisplayContent{
				ID:    note.ID,
				S3Key: note.S3Key,
				Draft: note.Draft,
				Body:  body,
			}

			older, newer := noteNeighbours(notes, i)

			err = renderHTML(w, r, http.StatusOK, NotePage(note, dc, noteProject(r.Context(), s, note), older, newer))
			if err != nil {
				HandleError(w, r, apperrors.RenderFailed(err), "GetNoteHandler", "render")

				return
			}

			return
		}
	}

	HandleError(w, r, apperrors.NotFound(nil), "GetNoteHandler", "findNote")
}

// noteNeighbours returns the notes written just before and after the one at i, empty where there isn't one.
func noteNeighbours(notes []model.Note, i int) (model.Note, model.Note) {
	var older, newer model.Note

	if i+1 < len(notes) {
		older = notes[i+1]
	}

	if i > 0 {
		newer = notes[i-1]
	}

	return older, newer
}

// noteProjects returns the projects that notes came from, or none when projects aren't public.
func noteProjects(ctx context.Context, s storage.Storage, notes []model.Note) []model.Project {
	linked := slices.ContainsFunc(notes, func(note model.Note) bool { return note.Project != "" })
	if !linked || !sections.FromContext(ctx).IsPublic("projects") {
		return nil
	}

	projects, err := service.ListProjects(service.WithDrafts(ctx, service.PublishedOnly), s, "all")
	if err != nil {
		log.Printf("noteProjects: failed to list projects: %v", err)
	}

	return slices.DeleteFunc(projects, func(project model.Project) bool {
		return len(filterNotes(notes, "", project.Slug())) == 0
	})
}

// hasProject reports whether projects includes the one named slug.
func hasProject(projects []model.Project, slug string) bool {
	return slices.ContainsFunc(projects, func(project model.Project) bool { return project.Slug() == slug })
}

// noteProject returns the project note came from, or an empty one when it has none or it isn't public.
func noteProject(ctx context.Context, s storage.Storage, note model.Note) model.Project {
	projects := noteProjects(ctx, s, []model.Note{note})
	if len(projects) == 0 {
		return model.Project{}
	}

	return projects[0]
}
