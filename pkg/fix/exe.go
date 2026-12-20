package fix

import (
	"log/slog"
	"path"
	"slices"
	"strings"
	texttemplate "text/template"
	"text/template/parse"

	"github.com/aquaproj/aqua/v2/pkg/config/registry"
	"github.com/aquaproj/aqua/v2/pkg/runtime"
	"github.com/aquaproj/aqua/v2/pkg/template"
)

// dummyVersions are the versions used to render templates.
// The version prefix of the package is prepended to them.
// Two versions are used because aqua removes the version from file.src before checking the extension:
// if the literal text of file.src happens to include one of them, the other still catches it.
var dummyVersions = []string{"v1.2.3", "v4.5.6"} //nolint:gochecknoglobals

// srcFields are the template fields whose values argd fix can predict well enough.
// The values of other fields such as .Asset and .Vars can include "." in ways the dummy values don't.
var srcFields = map[string]struct{}{ //nolint:gochecknoglobals
	"Version": {},
	"SemVer":  {},
	"OS":      {},
	"Arch":    {},
	"GOOS":    {},
	"GOARCH":  {},
}

// canRemoveExe reports whether removing the suffix ".exe" from file.src doesn't change the path aqua uses on Windows.
// aqua appends the Windows extension to file.src on Windows only if it judges file.src to have no extension.
// It returns false if it can't confirm it.
func canRemoveExe(pkgInfo *registry.PackageInfo, file *registry.File) bool {
	src, ok := strings.CutSuffix(file.Src, ".exe")
	if !ok {
		return false
	}
	tpl, ok := compileSimpleTemplate(src)
	if !ok {
		return false
	}
	rts, err := runtime.GetRuntimes("windows")
	if err != nil {
		return false
	}
	logger := slog.New(slog.DiscardHandler)
	used := false
	for _, ctx := range versionContexts(pkgInfo) {
		for _, rt := range rts {
			switch checkWindowsSrc(logger, ctx, rt, file, tpl) {
			case srcUnused:
			case srcCompleted:
				used = true
			case srcNotCompleted:
				return false
			}
		}
	}
	return used
}

type srcResult int

const (
	// srcUnused means aqua doesn't use the file.
	srcUnused srcResult = iota
	// srcCompleted means aqua appends ".exe" to file.src without ".exe".
	srcCompleted
	// srcNotCompleted means aqua may not append ".exe" to file.src without ".exe", or argd can't confirm it.
	srcNotCompleted
)

// checkWindowsSrc checks file.src for a version and a Windows runtime.
func checkWindowsSrc(logger *slog.Logger, ctx *versionContext, rt *runtime.Runtime, file *registry.File, tpl *texttemplate.Template) srcResult {
	// Override and CheckSupported may modify the receiver, so copy it every time.
	pi, err := ctx.pkgInfo.Copy().Override(logger, ctx.version, rt)
	if err != nil {
		return srcNotCompleted
	}
	supported, err := pi.CheckSupported(rt, rt.Env())
	if err != nil {
		return srcNotCompleted
	}
	if !supported || !slices.Contains(pi.Files, file) {
		return srcUnused
	}
	if windowsExt(pi) != ".exe" {
		return srcNotCompleted
	}
	s, err := template.ExecuteTemplate(tpl, templateInput(pi, ctx.version, rt))
	if err != nil {
		return srcNotCompleted
	}
	if windowsFileExt(s, ctx.version) != "" {
		return srcNotCompleted
	}
	return srcCompleted
}

// windowsFileExt returns the extension aqua judges file.src to have on Windows.
// On Windows, aqua converts slashes in file.src to backslashes with filepath.FromSlash before osfile.Ext,
// so a version including a slash isn't removed from file.src.
// filepath.Ext on Windows treats both slashes and backslashes as path separators.
func windowsFileExt(src, version string) string {
	s := strings.ReplaceAll(src, "/", `\`)
	s = strings.ReplaceAll(s, strings.TrimPrefix(version, "v"), "")
	return path.Ext(strings.ReplaceAll(s, `\`, "/"))
}

// windowsExt returns the extension aqua appends to file.src on Windows.
func windowsExt(pi *registry.PackageInfo) string {
	if pi.WindowsExt != "" {
		return pi.WindowsExt
	}
	if pi.Type == registry.PkgInfoTypeGitHubContent || pi.Type == registry.PkgInfoTypeGitHubArchive {
		return ".sh"
	}
	return ".exe"
}

// templateInput returns the values of srcFields aqua uses to render file.src.
func templateInput(pi *registry.PackageInfo, version string, rt *runtime.Runtime) map[string]any {
	arch := rt.GOARCH
	if pi.WindowsARMEmulation && rt.GOARCH == "arm64" {
		arch = "amd64"
	}
	return map[string]any{
		"Version": version,
		"SemVer":  strings.TrimPrefix(version, pi.VersionPrefix),
		"GOOS":    rt.GOOS,
		"GOARCH":  rt.GOARCH,
		"OS":      replace(rt.GOOS, pi.Replacements),
		"Arch":    replace(arch, pi.Replacements),
	}
}

func replace(key string, replacements registry.Replacements) string {
	if v := replacements[key]; v != "" {
		return v
	}
	return key
}

type versionContext struct {
	pkgInfo *registry.PackageInfo
	version string
}

// versionContexts returns a package for each of the top level and version_overrides.
// Each package's version_constraint is rewritten so that aqua selects the corresponding one with the version.
func versionContexts(pkgInfo *registry.PackageInfo) []*versionContext {
	var ctxs []*versionContext
	if pkgInfo.VersionConstraints == "" {
		for _, v := range dummyVersions {
			ctxs = append(ctxs, &versionContext{pkgInfo: pkgInfo, version: pkgInfo.VersionPrefix + v})
		}
		return ctxs
	}
	top := pkgInfo.Copy()
	top.VersionConstraints = "true"
	for _, v := range dummyVersions {
		ctxs = append(ctxs, &versionContext{pkgInfo: top, version: pkgInfo.VersionPrefix + v})
	}
	for i, vo := range pkgInfo.VersionOverrides {
		p := pkgInfo.Copy()
		p.VersionConstraints = "false"
		vos := make([]*registry.VersionOverride, len(pkgInfo.VersionOverrides))
		for j, v := range pkgInfo.VersionOverrides {
			c := *v
			c.VersionConstraints = "false"
			if i == j {
				c.VersionConstraints = "true"
			}
			vos[j] = &c
		}
		p.VersionOverrides = vos
		prefix := pkgInfo.VersionPrefix
		if vo.VersionPrefix != nil {
			prefix = *vo.VersionPrefix
		}
		for _, v := range dummyVersions {
			ctxs = append(ctxs, &versionContext{pkgInfo: p, version: prefix + v})
		}
	}
	return ctxs
}

// compileSimpleTemplate compiles the template s.
// It returns false if s includes anything other than texts and actions which output one of srcFields as is.
func compileSimpleTemplate(s string) (*texttemplate.Template, bool) {
	tpl, err := template.Compile(s)
	if err != nil {
		return nil, false
	}
	if tpl.Tree == nil || tpl.Root == nil {
		return tpl, true
	}
	for _, node := range tpl.Root.Nodes {
		switch n := node.(type) {
		case *parse.TextNode:
			continue
		case *parse.ActionNode:
			if !isSimpleField(n) {
				return nil, false
			}
		default:
			return nil, false
		}
	}
	return tpl, true
}

func isSimpleField(n *parse.ActionNode) bool {
	if n.Pipe == nil || len(n.Pipe.Decl) != 0 || len(n.Pipe.Cmds) != 1 {
		return false
	}
	args := n.Pipe.Cmds[0].Args
	if len(args) != 1 {
		return false
	}
	field, ok := args[0].(*parse.FieldNode)
	if !ok || len(field.Ident) != 1 {
		return false
	}
	_, ok = srcFields[field.Ident[0]]
	return ok
}
