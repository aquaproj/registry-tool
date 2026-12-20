package fix

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFixRegistryYAML(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			name: "removes src when name and src are the same after removing .exe",
			source: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar_{{.OS}}_{{.Arch}}.tar.gz
    files:
      - name: bar.exe
        src: bar.exe
`,
			want: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar_{{.OS}}_{{.Arch}}.tar.gz
    files:
      - name: bar
`,
		},
		{
			name: "removes the redundant package name",
			source: `packages:
  - type: github_release
    name: foo/bar
    repo_owner: foo
    repo_name: bar
    asset: bar_{{.OS}}_{{.Arch}}.tar.gz
`,
			want: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar_{{.OS}}_{{.Arch}}.tar.gz
`,
		},
		{
			name: "removes .exe from src that aqua completes",
			source: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar_{{.OS}}_{{.Arch}}.tar.gz
    files:
      - name: bar
        src: bar_{{.OS}}_{{.Arch}}.exe
`,
			want: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar_{{.OS}}_{{.Arch}}.tar.gz
    files:
      - name: bar
        src: bar_{{.OS}}_{{.Arch}}
`,
		},
		{
			name: "src with a dot in a Windows override",
			source: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar.{{.OS}}-{{.Arch}}.tar.gz
    files:
      - name: bar
        src: bar.{{.OS}}-{{.Arch}}
    overrides:
      - goos: windows
        files:
          - name: bar
            src: bar.{{.OS}}-{{.Arch}}.exe
`,
			want: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar.{{.OS}}-{{.Arch}}.tar.gz
    files:
      - name: bar
        src: bar.{{.OS}}-{{.Arch}}
    overrides:
      - goos: windows
        files:
          - name: bar
            src: bar.{{.OS}}-{{.Arch}}
`,
		},
		{
			name: "src with the version without the version prefix",
			source: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    version_prefix: bar-
    asset: bar_{{.SemVer}}_{{.OS}}_{{.Arch}}.tar.gz
    files:
      - name: bar
        src: bar_{{.SemVer}}_{{.OS}}_{{.Arch}}.exe
`,
			want: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    version_prefix: bar-
    asset: bar_{{.SemVer}}_{{.OS}}_{{.Arch}}.tar.gz
    files:
      - name: bar
        src: bar_{{.SemVer}}_{{.OS}}_{{.Arch}}
`,
		},
		{
			name: "src in version_overrides",
			source: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar_{{.OS}}_{{.Arch}}.tar.gz
    version_constraint: semver(">= 1.0.0")
    version_overrides:
      - version_constraint: "true"
        files:
          - name: bar
            src: bar.v0.exe
        overrides:
          - goos: windows
            files:
              - name: bar
                src: bar_{{.OS}}.exe
`,
			want: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar_{{.OS}}_{{.Arch}}.tar.gz
    version_constraint: semver(">= 1.0.0")
    version_overrides:
      - version_constraint: "true"
        files:
          - name: bar
            src: bar.v0
        overrides:
          - goos: windows
            files:
              - name: bar
                src: bar_{{.OS}}
`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "registry.yaml")
			if err := os.WriteFile(path, []byte(test.source), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := fixRegistryYAML("foo/bar", path); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != test.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, test.want)
			}
		})
	}
}
