package service

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"slices"
	"strings"
	"timterests/internal/model"
	"timterests/internal/storage"

	"github.com/aws/aws-sdk-go-v2/aws"
)

// ListProjects retrieves all projects from storage, newest start date first and then by title,
// optionally filtering by tag.
// Pass tag="" or tag="all" to retrieve all projects.
func ListProjects(ctx context.Context, s storage.Storage, tag string) ([]model.Project, error) {
	var projects []model.Project

	prefix := "projects/"

	projectFiles, err := s.ListObjects(ctx, prefix)
	if err != nil {
		return nil, fmt.Errorf("failed to list objects: %w", err)
	}

	mdKeys := make(map[string]bool, len(projectFiles))
	for _, obj := range projectFiles {
		key := aws.ToString(obj.Key)
		if strings.HasSuffix(key, ".md") {
			mdKeys[key] = true
		}
	}

	docIdx := 0

	for _, obj := range projectFiles {
		key := aws.ToString(obj.Key)

		if key == prefix || !strings.HasSuffix(key, ".yaml") {
			continue
		}

		if !mdKeys[strings.TrimSuffix(key, ".yaml")+".md"] {
			log.Printf("ListProjects: skipping %s — no paired .md body file", key)

			continue
		}

		project, err := GetProject(ctx, s, key, docIdx)
		if err != nil {
			log.Printf("Failed to get project: %v", err)

			return nil, err
		}

		docIdx++

		if listed(ctx, project.Document) && (tag == "" || tag == "all" || slices.Contains(project.Tags, tag)) {
			projects = append(projects, *project)
		}
	}

	slices.SortFunc(projects, func(a, b model.Project) int {
		return cmp.Or(
			strings.Compare(b.StartDate, a.StartDate),
			strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title)),
		)
	})

	return projects, nil
}

// GetProject retrieves a single project by its storage key and numeric ID,
// including resolving its associated image.
func GetProject(ctx context.Context, s storage.Storage, key string, id int) (*model.Project, error) {
	project, err := getDoc[model.Project](ctx, s, key, id)
	if err != nil {
		return nil, err
	}

	if project.Image != "" {
		imagePath, err := s.GetImage(project.Image)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve image %q: %w", project.Image, err)
		}

		project.Image = imagePath
	}

	return project, nil
}
