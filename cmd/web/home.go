package web

import (
	"net/http"
	"slices"

	apperrors "timterests/internal/errors"
	"timterests/internal/model"
	"timterests/internal/sections"
	"timterests/internal/service"
	"timterests/internal/storage"
)

// HomeHandler renders the home page, loading only the cards for public sections.
func HomeHandler(w http.ResponseWriter, r *http.Request, s storage.Storage) {
	visible := sections.FromContext(r.Context())

	var (
		articles  []model.Article
		noteCount int
		projects  []model.Project
		err       error
	)

	if visible.IsPublic("articles") {
		articles, err = service.ListArticles(r.Context(), s, "all")
		if err != nil {
			HandleError(w, r, apperrors.StorageFailed(err), "HomeHandler", "listArticles")

			return
		}

		noteCount = len(articles)
		articles = articles[:min(len(articles), homeArticleCount)]
	}

	if visible.IsPublic("projects") {
		projects, err = service.ListProjects(r.Context(), s, "all")
		if err != nil {
			HandleError(w, r, apperrors.StorageFailed(err), "HomeHandler", "listProjects")

			return
		}

		projects = featuredFirst(projects, "Timterests")[:min(len(projects), homeProjectCount)]
	}

	component := HomeForm(articles, noteCount, projects)

	err = renderHTML(w, r, http.StatusOK, component)
	if err != nil {
		HandleError(w, r, apperrors.RenderFailed(err), "HomeHandler", "render")
	}
}

const (
	homeArticleCount = 9
	homeCoverCount   = 3
	homeProjectCount = 3
)

// featuredFirst moves the project with the given title to the front, keeping the rest in order.
func featuredFirst(projects []model.Project, title string) []model.Project {
	i := slices.IndexFunc(projects, func(p model.Project) bool { return p.Title == title })
	if i <= 0 {
		return projects
	}

	return slices.Concat([]model.Project{projects[i]}, projects[:i], projects[i+1:])
}
