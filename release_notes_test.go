package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const notesScript = "scripts/release-notes.sh"

// runNotes runs the script the release job uses for the text of the release page.
func runNotes(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	// Reading the script makes it an input of the test cache; otherwise a
	// changed script would still report the old, cached result.
	if _, err := os.ReadFile(notesScript); err != nil {
		t.Fatal(err)
	}
	var out, errOut strings.Builder
	cmd := exec.Command("sh", append([]string{notesScript}, args...)...) // #nosec G204 -- fixed script, test arguments
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err = cmd.Run()
	return out.String(), errOut.String(), err
}

const notesFixture = `# Release Notes

## Deutsche Release Notes

### v1.2.0 (2026-01-02)

Deutscher Text.

### v1.1.0 (2026-01-01)

- Nur deutsch.

---

## English Release Notes

### v1.2.0 (2026-01-02)

An intro that is
wrapped.

#### Logs

- **First** item,
  wrapped twice
  over.
- Second item.
  - Nested item,
    wrapped.

1. Numbered
   item.

` + "```sh\n### keep these\n  lines apart\n```" + `

- Item with code:
  ` + "```\n  ## a\n  b\n  ```" + `

| a | b |
|---|---|
| 1 | 2 |

### v1.2.0-rc1 (2026-01-01)

- Candidate.

### v1.0.0 (2025-12-31)

### v0.9.1 (2025-12-31)

#### Fixed

### v0.9.0 (2025-12-30)

- Last one.
`

func TestReleaseNotesScript(t *testing.T) {
	file := filepath.Join(t.TempDir(), "notes.md")
	if err := os.WriteFile(file, []byte(notesFixture), 0o600); err != nil {
		t.Fatal(err)
	}

	// GitHub renders every newline of a release text as a line break, so
	// wrapped lines have to be joined.
	v120 := `An intro that is wrapped.

### Logs

- **First** item, wrapped twice over.
- Second item.
  - Nested item, wrapped.

1. Numbered item.

` + "```sh\n### keep these\n  lines apart\n```" + `

- Item with code:
  ` + "```\n  ## a\n  b\n  ```" + `

| a | b |
|---|---|
| 1 | 2 |
`

	for _, tt := range []struct{ name, tag, want string }{
		{"section joined, headings raised", "v1.2.0", v120},
		{"pre-release", "v1.2.0-rc1", "- Candidate.\n"},
		{"last section of the file", "v0.9.0", "- Last one.\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, stderr, err := runNotes(t, tt.tag, file)
			if err != nil {
				t.Fatalf("%v: %s", err, stderr)
			}
			if got != tt.want {
				t.Errorf("got:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}

	for _, tt := range []struct{ name, tag, file string }{
		{"unknown version", "v9.9.9", file},
		{"part of a version", "v0.9", file},
		{"dots are not wildcards", "v0.9..", file},
		{"entry only in German", "v1.1.0", file},
		{"entry without text", "v1.0.0", file},
		{"entry with nothing but a heading", "v0.9.1", file},
		{"no version", "", file},
		{"missing file", "v1.2.0", file + ".missing"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, stderr, err := runNotes(t, tt.tag, tt.file)
			if err == nil {
				t.Error("want a failure, got success")
			}
			if got != "" {
				t.Errorf("want no output, got %q", got)
			}
			if stderr == "" {
				t.Error("want a reason on stderr")
			}
		})
	}
}

// A missing entry has to surface on main: once a tag is pushed, it is too late.
func TestReleaseNotesCoverCurrentVersion(t *testing.T) {
	version, err := os.ReadFile("VERSION")
	if err != nil {
		t.Fatal(err)
	}
	tag := "v" + strings.TrimSpace(string(version))

	if _, stderr, err := runNotes(t, tag); err != nil {
		t.Errorf("English entry for %s: %v: %s", tag, err, stderr)
	}

	notes, err := os.ReadFile("RELEASE_NOTES.md")
	if err != nil {
		t.Fatal(err)
	}
	german, _, found := strings.Cut(string(notes), "\n## English Release Notes\n")
	if !found {
		t.Fatal("RELEASE_NOTES.md has no English half")
	}
	if !strings.Contains(german, "\n### "+tag+" (") {
		t.Errorf("RELEASE_NOTES.md has no German entry for %s", tag)
	}
}
