package service

import (
	"context"
	"timterests/internal/model"
)

type draftsKey struct{}

// Values WithDrafts takes, which are also the choices in the lists' Show filter.
const (
	AllDocuments  = "all"
	PublishedOnly = "published"
	DraftsOnly    = "drafts"
)

// WithDrafts sets which documents the lists include: one of the values above, or the key of a single draft
// to include with the published ones. Use it for an admin only; without it the lists leave out every draft.
func WithDrafts(ctx context.Context, show string) context.Context {
	return context.WithValue(ctx, draftsKey{}, show)
}

// DraftsShown returns what WithDrafts set, or nothing on a public page.
func DraftsShown(ctx context.Context) string {
	show, _ := ctx.Value(draftsKey{}).(string)

	return show
}

// listed reports whether doc belongs in a list.
func listed(ctx context.Context, doc model.Document) bool {
	switch show := DraftsShown(ctx); show {
	case AllDocuments:
		return true
	case DraftsOnly:
		return doc.Draft
	default:
		return !doc.Draft || show == doc.S3Key
	}
}
