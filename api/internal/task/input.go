package task

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Limits shared with the CHECK constraints in db/migrations and the Nuxt form.
const (
	TitleMaxLength       = 200
	DescriptionMaxLength = 2000
)

// ErrMalformedJSON reports a request body that is not valid JSON.
var ErrMalformedJSON = errors.New("malformed JSON in request body")

// Issue is a field-level validation error. Path is the field name, or empty
// for the whole body.
type Issue struct {
	Path    string
	Message string
}

// ValidationError lists every invalid field of a request body.
type ValidationError struct {
	Issues []Issue
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("request validation failed: %d issue(s)", len(e.Issues))
}

// CreateInput is a validated createTask body.
type CreateInput struct {
	Title       string
	Description *string
}

// UpdateInput is a validated updateTask body. Nil fields are left unchanged;
// SetDescription with a nil Description clears the description.
type UpdateInput struct {
	Title          *string
	SetDescription bool
	Description    *string
	Status         *Status
}

// IsEmpty reports whether the update changes nothing.
func (in UpdateInput) IsEmpty() bool {
	return in.Title == nil && !in.SetDescription && in.Status == nil
}

// ParseCreate parses and validates a createTask body. Unknown keys (such as
// status or priority) are ignored. It returns ErrMalformedJSON or a
// *ValidationError that lists every invalid field.
func ParseCreate(body []byte) (CreateInput, error) {
	fields, err := parseObject(body)
	if err != nil {
		return CreateInput{}, err
	}

	var in CreateInput
	var issues []Issue
	if raw, ok := fields["title"]; ok {
		if title, ok := parseTitle(raw, &issues); ok {
			in.Title = title
		}
	} else {
		issues = append(issues, Issue{"title", "Title is required"})
	}
	if raw, ok := fields["description"]; ok {
		// null is not accepted on create (as in the Hono contract).
		if description, ok := parseDescription(raw, false, &issues); ok {
			in.Description = description
		}
	}

	if len(issues) > 0 {
		return CreateInput{}, &ValidationError{Issues: issues}
	}
	return in, nil
}

// ParseUpdate parses and validates an updateTask body. Only the keys that are
// present are validated and applied; unknown keys are ignored.
func ParseUpdate(body []byte) (UpdateInput, error) {
	fields, err := parseObject(body)
	if err != nil {
		return UpdateInput{}, err
	}

	var in UpdateInput
	var issues []Issue
	if raw, ok := fields["title"]; ok {
		if title, ok := parseTitle(raw, &issues); ok {
			in.Title = &title
		}
	}
	if raw, ok := fields["description"]; ok {
		if description, ok := parseDescription(raw, true, &issues); ok {
			in.SetDescription = true
			in.Description = description
		}
	}
	if raw, ok := fields["status"]; ok {
		if status, ok := parseStatus(raw, &issues); ok {
			in.Status = &status
		}
	}

	if len(issues) > 0 {
		return UpdateInput{}, &ValidationError{Issues: issues}
	}
	return in, nil
}

// parseObject decodes the body into its top-level keys. Invalid JSON is
// ErrMalformedJSON; valid JSON that is not an object is a validation error.
func parseObject(body []byte) (map[string]json.RawMessage, error) {
	if !json.Valid(body) {
		return nil, ErrMalformedJSON
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil || fields == nil {
		return nil, &ValidationError{Issues: []Issue{{"", "Expected an object"}}}
	}
	return fields, nil
}

// stringValue decodes raw as a JSON string. ok is false for any other JSON
// type, including null.
func stringValue(raw json.RawMessage) (value string, ok bool) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '"' {
		return "", false
	}
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", false
	}
	return value, true
}

func isNull(raw json.RawMessage) bool {
	return bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}

// parseTitle trims surrounding whitespace, then requires 1–200 characters
// (counted in Unicode code points, like PostgreSQL's char_length).
func parseTitle(raw json.RawMessage, issues *[]Issue) (string, bool) {
	value, ok := stringValue(raw)
	if !ok {
		*issues = append(*issues, Issue{"title", "Title must be a string"})
		return "", false
	}
	title := strings.TrimSpace(value)
	switch {
	case title == "":
		*issues = append(*issues, Issue{"title", "Title is required"})
		return "", false
	case utf8.RuneCountInString(title) > TitleMaxLength:
		*issues = append(*issues, Issue{"title", fmt.Sprintf("Title must be %d characters or fewer", TitleMaxLength)})
		return "", false
	}
	return title, true
}

// parseDescription keeps the text as sent (not trimmed, as in the Hono
// contract). null is accepted only when nullable, and yields a nil pointer.
func parseDescription(raw json.RawMessage, nullable bool, issues *[]Issue) (*string, bool) {
	if nullable && isNull(raw) {
		return nil, true
	}
	value, ok := stringValue(raw)
	if !ok {
		*issues = append(*issues, Issue{"description", "Description must be a string"})
		return nil, false
	}
	if utf8.RuneCountInString(value) > DescriptionMaxLength {
		*issues = append(*issues, Issue{"description", fmt.Sprintf("Description must be %d characters or fewer", DescriptionMaxLength)})
		return nil, false
	}
	return &value, true
}

func parseStatus(raw json.RawMessage, issues *[]Issue) (Status, bool) {
	value, ok := stringValue(raw)
	if status := Status(value); ok && status.Valid() {
		return status, true
	}
	*issues = append(*issues, Issue{"status", "Status must be one of TODO, IN_PROGRESS, DONE"})
	return "", false
}
