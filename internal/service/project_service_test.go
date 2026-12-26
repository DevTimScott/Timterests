package service_test

import (
	"context"
	"slices"
	"testing"
	"timterests/internal/service"
	"timterests/internal/storage/storagetest"
)

func TestListProjects(t *testing.T) {
	ctx := context.Background()
	s := testSetup(t, ctx)

	t.Run("returns all projects when tag is empty", func(t *testing.T) {
		projects, err := service.ListProjects(ctx, *s, "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(projects) < 1 {
			t.Errorf("expected at least one project, got %d", len(projects))
		}
	})

	t.Run("returns all projects when tag is 'all'", func(t *testing.T) {
		projects, err := service.ListProjects(ctx, *s, "all")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(projects) < 1 {
			t.Errorf("expected at least one project, got %d", len(projects))
		}
	})

	t.Run("filters projects by tag", func(t *testing.T) {
		projects, err := service.ListProjects(ctx, *s, "Golang")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(projects) < 1 {
			t.Errorf("expected at least one project with tag 'Golang', got %d", len(projects))
		}

		for _, p := range projects {
			if !slices.Contains(p.Tags, "Golang") {
				t.Errorf("project %q does not have tag 'Golang'", p.Title)
			}
		}
	})

	t.Run("returns empty slice for non-existent tag", func(t *testing.T) {
		projects, err := service.ListProjects(ctx, *s, "does-not-exist")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(projects) != 0 {
			t.Errorf("expected zero projects for non-existent tag, got %d", len(projects))
		}
	})
}

func TestProjectsNewestStartFirstThenTitle(t *testing.T) {
	s := storagetest.New(t, t.TempDir())

	for name, meta := range map[string]string{
		"a": "title: Oldest\nstartDate: 2023-05\n",
		"b": "title: Undated\n",
		"c": "title: Same month B\nstartDate: 2025-01\n",
		"d": "title: same month a\nstartDate: 2025-01\n",
		"e": "title: Newest\nstartDate: 2025-11\n",
	} {
		for ext, content := range map[string]string{".yaml": meta, ".md": "Body"} {
			err := s.WriteFile(t.Context(), "projects/"+name+ext, []byte(content))
			if err != nil {
				t.Fatalf("failed to write project: %v", err)
			}
		}
	}

	projects, err := service.ListProjects(t.Context(), *s, "all")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	titles := make([]string, len(projects))
	for i, project := range projects {
		titles[i] = project.Title
	}

	want := []string{"Newest", "same month a", "Same month B", "Oldest", "Undated"}
	if !slices.Equal(titles, want) {
		t.Errorf("projects = %v, want %v", titles, want)
	}
}

func TestGetProject(t *testing.T) {
	ctx := context.Background()
	s := testSetup(t, ctx)

	t.Run("retrieves project by key and id", func(t *testing.T) {
		project, err := service.GetProject(ctx, *s, "projects/test-project.yaml", 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if project.ID != "0" {
			t.Errorf("expected ID '0', got %q", project.ID)
		}

		if project.Title != "Test Project" {
			t.Errorf("expected title 'Test Project', got %q", project.Title)
		}
	})

	t.Run("returns error for non-existent key", func(t *testing.T) {
		_, err := service.GetProject(ctx, *s, "projects/does-not-exist.yaml", 0)
		if err == nil {
			t.Error("expected error for non-existent file, got nil")
		}
	})

	t.Run("succeeds when project has no image path", func(t *testing.T) {
		project, err := service.GetProject(ctx, *s, "projects/no-image-project.yaml", 0)
		if err != nil {
			t.Fatalf("expected no error for project without image, got: %v", err)
		}

		if project.Image != "" {
			t.Errorf("expected empty image, got %q", project.Image)
		}

		if project.Title != "No Image Project" {
			t.Errorf("expected title 'No Image Project', got %q", project.Title)
		}
	})
}
