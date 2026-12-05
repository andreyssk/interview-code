package validation

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

var slugRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

const MaxSlugLength = 100

func Slug(what, s string) error {
	if len(s) == 0 || len(s) > MaxSlugLength || !slugRe.MatchString(s) {
		return fmt.Errorf("%s slug: lowercase letters, digits and dashes only (max %d)", what, MaxSlugLength)
	}
	return nil
}

func Text(what, s string, max int) error {
	s = strings.TrimSpace(s)
	if s == "" {
		return fmt.Errorf("%s is required", what)
	}
	if utf8.RuneCountInString(s) > max {
		return fmt.Errorf("%s is too long (max %d characters)", what, max)
	}
	return nil
}
