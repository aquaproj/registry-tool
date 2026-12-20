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
		// want is the expected content. Empty means the content doesn't change.
		want string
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
			name: "keeps .exe of src if aqua judges src without .exe to have an extension",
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
            src: bar.{{.OS}}-{{.Arch}}.exe
`,
		},
		{
			name: "keeps .exe of src including the version without the version prefix",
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
        src: bar_{{.SemVer}}_{{.OS}}_{{.Arch}}.exe
`,
		},
		{
			name: "fixes src in version_overrides and keeps .exe of src not used on Windows",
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
            src: bar.v0.exe
        overrides:
          - goos: windows
            files:
              - name: bar
                src: bar_{{.OS}}
`,
		},
		{
			name: "keeps .exe of src but removes .exe of name",
			source: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar_{{.OS}}_{{.Arch}}.tar.gz
    files:
      - name: bar.exe
        src: bar.{{.OS}}.exe
`,
			want: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar_{{.OS}}_{{.Arch}}.tar.gz
    files:
      - name: bar
        src: bar.{{.OS}}.exe
`,
		},
		{
			name: "keeps .exe of src using a function",
			source: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar_{{.OS}}_{{.Arch}}.tar.gz
    files:
      - name: bar
        src: bar_{{trimV .Version}}_{{.OS}}.exe
`,
		},
		{
			name: "keeps .exe of src using .Asset",
			source: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar_{{.OS}}_{{.Arch}}.tar.gz
    files:
      - name: bar
        src: "{{.AssetWithoutExt}}/bar.exe"
`,
		},
		{
			name: "keeps .exe of src if literal text includes a dummy version",
			source: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar_{{.OS}}_{{.Arch}}.tar.gz
    files:
      - name: bar
        src: bar_1.2.3_{{.OS}}.exe
`,
		},
		{
			name: "keeps .exe of src if the Windows extension isn't .exe",
			source: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar_{{.OS}}_{{.Arch}}.tar.gz
    windows_ext: .bat
    files:
      - name: bar
        src: bar.exe
`,
		},
		{
			name: "keeps .exe of src of github_content",
			source: `packages:
  - type: github_content
    repo_owner: foo
    repo_name: bar
    path: bar.exe
    files:
      - name: bar
        src: bar.exe
`,
		},
		{
			name: "keeps .exe of src if an override changes the Windows extension only for some arch",
			source: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar_{{.OS}}_{{.Arch}}.tar.gz
    windows_ext: .bat
    overrides:
      - goos: windows
        goarch: amd64
        windows_ext: .exe
    files:
      - name: bar
        src: bar.exe
`,
		},
		{
			name: "keeps .exe of src if a replacement adds a dot",
			source: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar_{{.OS}}_{{.Arch}}.tar.gz
    replacements:
      windows: windows-6.2
    files:
      - name: bar
        src: bar_{{.OS}}.exe
`,
		},
		{
			name: "keeps .exe of src if Windows isn't supported",
			source: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar_{{.OS}}_{{.Arch}}.tar.gz
    supported_envs:
      - linux
      - darwin
    files:
      - name: bar
        src: bar_{{.OS}}.exe
`,
		},
		{
			name: "removes .exe of src if Windows isn't supported but the package is built on Windows",
			source: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar_{{.OS}}_{{.Arch}}.tar.gz
    supported_envs:
      - linux
      - darwin
    build:
      type: go_install
      path: github.com/foo/bar/cmd/bar
    files:
      - name: bar
        src: bar_{{.OS}}.exe
`,
			want: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar_{{.OS}}_{{.Arch}}.tar.gz
    supported_envs:
      - linux
      - darwin
    build:
      type: go_install
      path: github.com/foo/bar/cmd/bar
    files:
      - name: bar
        src: bar_{{.OS}}
`,
		},
		{
			name: "uses the version prefix of each version_overrides",
			source: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar_{{.OS}}_{{.Arch}}.tar.gz
    version_prefix: bar-
    version_constraint: semver(">= 2.0.0")
    files:
      - name: bar
        src: bar_{{.SemVer}}_{{.OS}}.exe
    version_overrides:
      - version_constraint: "true"
        version_prefix: ""
        files:
          - name: bar
            src: bar_{{.SemVer}}_{{.OS}}.exe
`,
			want: `packages:
  - type: github_release
    repo_owner: foo
    repo_name: bar
    asset: bar_{{.OS}}_{{.Arch}}.tar.gz
    version_prefix: bar-
    version_constraint: semver(">= 2.0.0")
    files:
      - name: bar
        src: bar_{{.SemVer}}_{{.OS}}.exe
    version_overrides:
      - version_constraint: "true"
        version_prefix: ""
        files:
          - name: bar
            src: bar_{{.SemVer}}_{{.OS}}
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
			want := test.want
			if want == "" {
				want = test.source
			}
			if string(got) != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}
