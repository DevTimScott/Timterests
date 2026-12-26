package service

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"timterests/internal/model"
	"timterests/internal/storage"

	"github.com/aws/aws-sdk-go-v2/aws"
)

type draftKey struct{}

// WithDraft lets the lists include the document at key even if it is a draft. Use it for an admin only.
func WithDraft(ctx context.Context, key string) context.Context {
	return context.WithValue(ctx, draftKey{}, key)
}

// listed reports whether doc belongs in a list: any published document, or the draft allowed by WithDraft.
func listed(ctx context.Context, doc model.Document) bool {
	return !doc.Draft || ctx.Value(draftKey{}) == doc.S3Key
}

// ListDrafts retrieves the unpublished documents in docType's directory, newest first.
func ListDrafts(ctx context.Context, s storage.Storage, docType string) ([]model.Draft, error) {
	files, err := s.ListObjects(ctx, docType+"/")
	if err != nil {
		return nil, fmt.Errorf("failed to list objects: %w", err)
	}

	var drafts []model.Draft

	for i, obj := range files {
		key := aws.ToString(obj.Key)
		if !strings.HasSuffix(key, ".yaml") {
			continue
		}

		draft, err := getDoc[model.Draft](ctx, s, key, i)
		if err != nil {
			return nil, err
		}

		if draft.Draft {
			drafts = append(drafts, *draft)
		}
	}

	slices.SortStableFunc(drafts, func(a, b model.Draft) int { return strings.Compare(b.Date, a.Date) })

	return drafts, nil
}
