package convert

import "context"

type automaticKey struct{}

// ForAutomaticPreview bounds optional work without changing explicit render jobs.
func ForAutomaticPreview(ctx context.Context) context.Context {
	return context.WithValue(ctx, automaticKey{}, true)
}

const automaticMaxPages = 8
