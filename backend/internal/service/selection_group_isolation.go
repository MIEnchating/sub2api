package service

import "context"

type selectionGroupScopeKey struct{}

func withSelectionGroupScope(ctx context.Context, groupID *int64) context.Context {
	var id *int64
	if groupID != nil {
		copy := *groupID
		id = &copy
	}
	return context.WithValue(ctx, selectionGroupScopeKey{}, id)
}
func selectionGroupScope(ctx context.Context) *int64 {
	id, _ := ctx.Value(selectionGroupScopeKey{}).(*int64)
	return id
}
