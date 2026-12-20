package fix_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/aquaproj/registry-tool/pkg/fix"
)

// TestFixRegistryYAML runs argd fix on testdata/registry/<test case>/registry.yaml,
// and compares the result with want.yaml in the same directory.
func TestFixRegistryYAML(t *testing.T) {
	t.Parallel()

	dirs, err := filepath.Glob(filepath.Join("testdata", "registry", "*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) == 0 {
		t.Fatal("no test case is found")
	}
	for _, dir := range dirs {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			t.Parallel()

			source := readFile(t, filepath.Join(dir, "registry.yaml"))
			want := readFile(t, filepath.Join(dir, "want.yaml"))
			path := filepath.Join(t.TempDir(), "registry.yaml")
			if err := os.WriteFile(path, source, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := fix.FixRegistryYAML("foo/bar", path); err != nil {
				t.Fatal(err)
			}
			got := readFile(t, path)
			if string(got) != string(want) {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}

			if err := fix.FixRegistryYAML("foo/bar", path); err != nil {
				t.Fatal(err)
			}
			second := readFile(t, path)
			if string(second) != string(got) {
				t.Errorf("second run changed the file:\nfirst:\n%s\nsecond:\n%s", got, second)
			}
		})
	}
}
