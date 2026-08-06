package project

import "testing"

func TestIdentityCollapsesTheWaysAcloneURLIsWritten(t *testing.T) {
	same := []string{
		"git@github.com:acme/payments.git",
		"https://github.com/acme/payments.git",
		"https://github.com/acme/payments",
		"ssh://git@github.com/acme/payments.git",
		"https://token:x-oauth-basic@github.com/acme/payments",
		"github.com/ACME/Payments/",
	}

	want := Identity(same[0])
	if want != "github.com/acme/payments" {
		t.Fatalf("unexpected identity %q", want)
	}
	for _, location := range same[1:] {
		if got := Identity(location); got != want {
			t.Fatalf("%q resolved to %q, want %q", location, got, want)
		}
	}
}

func TestIdentityNormalisesLocalPaths(t *testing.T) {
	if got := Identity(`C:\Users\jorge\Projects\lightmap\`); got != "c:/users/jorge/projects/lightmap" {
		t.Fatalf("windows path resolved to %q", got)
	}
	if !SameRepository(`C:\Users\jorge\Projects\lightmap`, "c:/Users/jorge/Projects/lightmap/") {
		t.Fatal("the same path spelled two ways must match")
	}
}

func TestDifferentRepositoriesDoNotMatch(t *testing.T) {
	if SameRepository("git@github.com:acme/payments.git", "git@github.com:acme/orders.git") {
		t.Fatal("two repositories must not collapse into one source")
	}
	if SameRepository("", "") {
		t.Fatal("an unknown location must never match another unknown one")
	}
}
