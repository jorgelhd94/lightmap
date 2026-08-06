package project

import (
	"regexp"
	"strings"
)

var scheme = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*://`)

// Identity collapses the ways one repository is spelled so it resolves to a single project.
func Identity(location string) string {
	value := strings.TrimSpace(location)
	if value == "" {
		return ""
	}

	value = strings.ReplaceAll(value, "\\", "/")
	value = scheme.ReplaceAllString(value, "")
	value = stripCredentials(value)
	value = hostSeparatorToSlash(value)
	value = strings.TrimSuffix(strings.TrimRight(value, "/"), ".git")

	return strings.ToLower(value)
}

// scp syntax is host:path, but a single letter before the colon is a Windows drive.
func hostSeparatorToSlash(value string) string {
	colon := strings.Index(value, ":")
	if colon < 2 || strings.Contains(value[:colon], "/") {
		return value
	}
	return value[:colon] + "/" + value[colon+1:]
}

func stripCredentials(value string) string {
	at := strings.Index(value, "@")
	slash := strings.Index(value, "/")
	if at < 0 || (slash >= 0 && slash < at) {
		return value
	}
	return value[at+1:]
}

// SameRepository reports whether two locations name the same checkout or clone.
func SameRepository(a, b string) bool {
	left, right := Identity(a), Identity(b)
	return left != "" && left == right
}
