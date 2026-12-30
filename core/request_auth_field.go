package core

import (
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/tools/search"
)

// PocketOne: answerRequestAuthField is an @request.auth.* field as the list an OnRequestAuthField handler gave, or nil
// when none did.
func (r *RecordFieldResolver) answerRequestAuthField(fieldName string) (*search.ResolverResult, error) {
	h := r.app.OnRequestAuthField()
	if h.Length() == 0 {
		return nil, nil
	}

	event := &RequestAuthFieldEvent{
		App:   r.app,
		Auth:  r.requestInfo.Auth,
		Field: strings.TrimPrefix(fieldName, "@request.auth."),
	}
	if err := h.Trigger(event); err != nil || event.Values == nil {
		return nil, err
	}

	return &search.ResolverResult{Identifier: "NULL", OneOf: event.Values}, nil
}
