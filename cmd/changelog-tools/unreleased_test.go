package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestAppendUnreleased(t *testing.T) {
	t.Parallel()

	r := strings.NewReader(`# Changelog
## [Unreleased]

### Added
- new feature

### Fixed
- bug fix
`)

	var bs bytes.Buffer

	absPath, err := filepath.Abs("./testdata/test.sh")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err = appendSection(r, &bs, "### Fixed", []string{"sh", absPath})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `# Changelog
## [Unreleased]

### Added
- new feature

### Fixed
- Fix typo in go.mod parsing
- bug fix
`
	if diff := cmp.Diff(bs.String(), expected); diff != "" {
		t.Fatalf("unexpected result (-got +want):\n%s", diff)
	}
}

func TestAppendUnreleased_SectionIsNotFound(t *testing.T) {
	t.Parallel()

	r := strings.NewReader(`# Changelog
## [Unreleased]

### Added
- new feature
`)

	var bs bytes.Buffer

	absPath, err := filepath.Abs("./testdata/test.sh")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err = appendSection(r, &bs, "### Fixed", []string{"sh", absPath})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `# Changelog
## [Unreleased]

### Added
- new feature

### Fixed
- Fix typo in go.mod parsing
`
	if diff := cmp.Diff(bs.String(), expected); diff != "" {
		t.Fatalf("unexpected result (-got +want):\n%s", diff)
	}
}
