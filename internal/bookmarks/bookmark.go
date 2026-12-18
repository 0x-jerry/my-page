package bookmarks

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrNotFound = errors.New("bookmark not found")
	ErrInvalid  = errors.New("invalid bookmark")
	ErrCorrupt  = errors.New("corrupt bookmarks file")
)

const (
	maxTitleLength       = 200
	maxURLLength         = 2048
	maxDescriptionLength = 1000
	maxGroupLength       = 100
)

type Bookmark struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	Description string `json:"description"`
	Group       string `json:"group"`
	Order       int    `json:"order"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type BookmarkInput struct {
	Title       string `json:"title"`
	URL         string `json:"url"`
	Description string `json:"description"`
	Group       string `json:"group"`
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

func (e *ValidationError) Unwrap() error {
	return ErrInvalid
}

func normalizeInput(in BookmarkInput) (BookmarkInput, error) {
	out := BookmarkInput{
		Title:       strings.TrimSpace(in.Title),
		URL:         strings.TrimSpace(in.URL),
		Description: strings.TrimSpace(in.Description),
		Group:       strings.TrimSpace(in.Group),
	}
	if out.Title == "" {
		return BookmarkInput{}, &ValidationError{Field: "title", Message: "is required"}
	}
	if utf8.RuneCountInString(out.Title) > maxTitleLength {
		return BookmarkInput{}, &ValidationError{Field: "title", Message: fmt.Sprintf("must be at most %d characters", maxTitleLength)}
	}
	if err := validateURL(out.URL); err != nil {
		return BookmarkInput{}, err
	}
	if utf8.RuneCountInString(out.Description) > maxDescriptionLength {
		return BookmarkInput{}, &ValidationError{Field: "description", Message: fmt.Sprintf("must be at most %d characters", maxDescriptionLength)}
	}
	if utf8.RuneCountInString(out.Group) > maxGroupLength {
		return BookmarkInput{}, &ValidationError{Field: "group", Message: fmt.Sprintf("must be at most %d characters", maxGroupLength)}
	}
	return out, nil
}

func validateURL(raw string) error {
	if raw == "" {
		return &ValidationError{Field: "url", Message: "is required"}
	}
	if len(raw) > maxURLLength {
		return &ValidationError{Field: "url", Message: fmt.Sprintf("must be at most %d characters", maxURLLength)}
	}
	for _, r := range raw {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return &ValidationError{Field: "url", Message: "must not contain whitespace or control characters"}
		}
	}
	u, err := url.Parse(raw)
	if err != nil {
		return &ValidationError{Field: "url", Message: "is not a valid URL"}
	}
	if !strings.EqualFold(u.Scheme, "http") && !strings.EqualFold(u.Scheme, "https") {
		return &ValidationError{Field: "url", Message: "must use http or https"}
	}
	if u.Host == "" || u.Hostname() == "" {
		return &ValidationError{Field: "url", Message: "must include a host"}
	}
	return nil
}
