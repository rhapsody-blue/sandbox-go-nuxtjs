package task

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func issuesOf(t *testing.T, err error) []Issue {
	t.Helper()
	validation, ok := errors.AsType[*ValidationError](err)
	if !ok {
		t.Fatalf("err = %v, want *ValidationError", err)
	}
	return validation.Issues
}

func assertIssues(t *testing.T, err error, want ...Issue) {
	t.Helper()
	if got := issuesOf(t, err); !reflect.DeepEqual(got, want) {
		t.Errorf("issues = %v, want %v", got, want)
	}
}

func TestParseCreateTrimsTheTitleAndKeepsTheDescription(t *testing.T) {
	in, err := ParseCreate([]byte(`{"title":"  Write docs ","description":" as is "}`))
	if err != nil {
		t.Fatal(err)
	}
	if in.Title != "Write docs" {
		t.Errorf("Title = %q", in.Title)
	}
	if in.Description == nil || *in.Description != " as is " {
		t.Errorf("Description = %v", in.Description)
	}
}

func TestParseCreateIgnoresUnknownKeys(t *testing.T) {
	in, err := ParseCreate([]byte(`{"title":"A","status":"DONE","priority":"HIGH"}`))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(in, CreateInput{Title: "A"}) {
		t.Errorf("in = %+v", in)
	}
}

func TestParseCreateRequiresANonBlankStringTitle(t *testing.T) {
	_, err := ParseCreate([]byte(`{}`))
	assertIssues(t, err, Issue{"title", "Title is required"})

	_, err = ParseCreate([]byte(`{"title":"  \t "}`))
	assertIssues(t, err, Issue{"title", "Title is required"})

	_, err = ParseCreate([]byte(`{"title":1}`))
	assertIssues(t, err, Issue{"title", "Title must be a string"})

	_, err = ParseCreate([]byte(`{"title":null}`))
	assertIssues(t, err, Issue{"title", "Title must be a string"})
}

func TestTitleLengthIsCountedInCharactersAfterTrimming(t *testing.T) {
	title := " " + strings.Repeat("あ", TitleMaxLength) + " "
	if _, err := ParseCreate([]byte(`{"title":"` + title + `"}`)); err != nil {
		t.Errorf("200 multibyte characters: %v", err)
	}

	_, err := ParseCreate([]byte(`{"title":"` + strings.Repeat("a", TitleMaxLength+1) + `"}`))
	assertIssues(t, err, Issue{"title", "Title must be 200 characters or fewer"})
}

func TestParseCreateRejectsNullAndLongDescriptionsAndReportsEveryIssue(t *testing.T) {
	_, err := ParseCreate([]byte(`{"description":null}`))
	assertIssues(t, err,
		Issue{"title", "Title is required"},
		Issue{"description", "Description must be a string"},
	)

	if _, err := ParseCreate([]byte(`{"title":"A","description":"` + strings.Repeat("あ", DescriptionMaxLength) + `"}`)); err != nil {
		t.Errorf("2000 characters: %v", err)
	}
	_, err = ParseCreate([]byte(`{"title":"A","description":"` + strings.Repeat("a", DescriptionMaxLength+1) + `"}`))
	assertIssues(t, err, Issue{"description", "Description must be 2000 characters or fewer"})
}

func TestBodiesMustBeJSONObjects(t *testing.T) {
	for _, body := range []string{`[]`, `"x"`, `null`, `1`} {
		_, err := ParseCreate([]byte(body))
		assertIssues(t, err, Issue{"", "Expected an object"})
		_, err = ParseUpdate([]byte(body))
		assertIssues(t, err, Issue{"", "Expected an object"})
	}

	for _, body := range []string{``, `{"title":`, `{"title":"A"} trailing`} {
		if _, err := ParseCreate([]byte(body)); !errors.Is(err, ErrMalformedJSON) {
			t.Errorf("ParseCreate(%q) err = %v, want ErrMalformedJSON", body, err)
		}
		if _, err := ParseUpdate([]byte(body)); !errors.Is(err, ErrMalformedJSON) {
			t.Errorf("ParseUpdate(%q) err = %v, want ErrMalformedJSON", body, err)
		}
	}
}

func TestParseUpdateDistinguishesAbsentNullAndPresentFields(t *testing.T) {
	in, err := ParseUpdate([]byte(`{}`))
	if err != nil || !in.IsEmpty() {
		t.Errorf("empty body: in = %+v, err = %v", in, err)
	}

	in, err = ParseUpdate([]byte(`{"description":null}`))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(in, UpdateInput{SetDescription: true}) {
		t.Errorf("null description: in = %+v", in)
	}

	in, err = ParseUpdate([]byte(`{"title":" B ","description":"d","status":"IN_PROGRESS"}`))
	if err != nil {
		t.Fatal(err)
	}
	if *in.Title != "B" || !in.SetDescription || *in.Description != "d" || *in.Status != StatusInProgress {
		t.Errorf("in = %+v", in)
	}
}

func TestParseUpdateValidatesPresentFields(t *testing.T) {
	_, err := ParseUpdate([]byte(`{"title":null,"description":1,"status":"todo"}`))
	assertIssues(t, err,
		Issue{"title", "Title must be a string"},
		Issue{"description", "Description must be a string"},
		Issue{"status", "Status must be one of TODO, IN_PROGRESS, DONE"},
	)

	_, err = ParseUpdate([]byte(`{"title":"","status":null}`))
	assertIssues(t, err,
		Issue{"title", "Title is required"},
		Issue{"status", "Status must be one of TODO, IN_PROGRESS, DONE"},
	)
}
