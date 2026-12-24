package purl

import (
	"strings"
)

const (
	ecosystemAlpine         = "alpine"
	ecosystemArch           = "arch"
	ecosystemComposer       = "composer"
	ecosystemFreeBSD        = "freebsd"
	ecosystemGit            = "git"
	ecosystemGitHubActions  = "github-actions"
	ecosystemGolang         = "golang"
	ecosystemMaven          = "maven"
	ecosystemNPM            = "npm"
	ecosystemPackagist      = "packagist"
	ecosystemRubyGems       = "rubygems"
	ecosystemSwift          = "swift"
	purlTypeAPK             = "apk"
	purlTypeDeb             = "deb"
	purlTypeGem             = "gem"
	purlTypeGitHubActions   = "githubactions"
	purlTypeVSCodeExtension = "vscode-extension"
	purlTypeBSD             = "bsd"
	purlTypeRPM             = "rpm"
	purlTypeTerraform       = "terraform"
)

// purlTypeForEcosystem maps ecosystem names to PURL types.
// Most ecosystems use their name as the PURL type, but some differ.
var purlTypeForEcosystem = map[string]string{
	ecosystemAlpine:        purlTypeAPK,
	ecosystemArch:          "alpm",
	ecosystemFreeBSD:       "bsd",
	ecosystemRubyGems:      purlTypeGem,
	ecosystemPackagist:     ecosystemComposer,
	ecosystemGitHubActions: purlTypeGitHubActions,
}

// ecosystemAliases maps alternate names to canonical ecosystem names.
var ecosystemAliases = map[string]string{
	"go":                  ecosystemGolang,
	purlTypeGem:           ecosystemRubyGems,
	ecosystemComposer:     ecosystemPackagist,
	purlTypeGitHubActions: ecosystemGitHubActions,
	// OSV names that do not lowercase to the ecosystem name.
	"crates.io":      "cargo",
	"conancenter":    "conan",
	"swifturl":       ecosystemSwift,
	"github actions": ecosystemGitHubActions,
}

// osvDistros maps the lowercased OSV names of Linux distributions to the PURL
// type and namespace of their packages. Alpine has the same name in both and is
// covered by purlTypeForEcosystem and defaultNamespaces.
var osvDistros = map[string]struct{ purlType, namespace string }{
	"debian":          {purlTypeDeb, "debian"},
	"raspberry pi os": {purlTypeDeb, "raspberry-pi-os"},
	"ubuntu":          {purlTypeDeb, "ubuntu"},

	"alpaquita":                    {purlTypeAPK, "alpaquita"},
	"bellsoft hardened containers": {purlTypeAPK, "bellsoft-hardened-containers"},
	"chainguard":                   {purlTypeAPK, "chainguard"},
	"cleanstart":                   {purlTypeAPK, "cleanstart"},
	"minimos":                      {purlTypeAPK, "minimos"},
	"wolfi":                        {purlTypeAPK, "wolfi"},

	"almalinux":   {purlTypeRPM, "almalinux"},
	"azure linux": {purlTypeRPM, "azure-linux"},
	"mageia":      {purlTypeRPM, "mageia"},
	"openeuler":   {purlTypeRPM, "openeuler"},
	"opensuse":    {purlTypeRPM, "opensuse"},
	"photon os":   {purlTypeRPM, "photon-os"},
	"red hat":     {purlTypeRPM, "redhat"},
	"rocky linux": {purlTypeRPM, "rocky-linux"},
	"suse":        {purlTypeRPM, "suse"},
}

// osvEcosystemNames maps PURL types to OSV ecosystem names.
var osvEcosystemNames = map[string]string{
	purlTypeGem:           "RubyGems",
	ecosystemNPM:          ecosystemNPM,
	"pypi":                "PyPI",
	"cargo":               "crates.io",
	"conan":               "ConanCenter",
	"cran":                "CRAN",
	ecosystemGolang:       "Go",
	"hackage":             "Hackage",
	ecosystemMaven:        "Maven",
	"julia":               "Julia",
	"nuget":               "NuGet",
	"opam":                "opam",
	ecosystemComposer:     "Packagist",
	"hex":                 "Hex",
	"pub":                 "Pub",
	"swift":               "SwiftURL",
	purlTypeGitHubActions: "GitHub Actions",
}

// depsdevSystemNames maps PURL types to deps.dev system names.
var depsdevSystemNames = map[string]string{
	ecosystemNPM:    "NPM",
	purlTypeGem:     "RUBYGEMS",
	"pypi":          "PYPI",
	"cargo":         "CARGO",
	ecosystemGolang: "GO",
	ecosystemMaven:  "MAVEN",
	"nuget":         "NUGET",
}

// defaultNamespaces defines default namespaces for certain ecosystems.
var defaultNamespaces = map[string]string{
	ecosystemAlpine:  ecosystemAlpine,
	ecosystemArch:    ecosystemArch,
	ecosystemFreeBSD: ecosystemFreeBSD,
}

// NormalizeEcosystem returns the canonical ecosystem name.
// Handles aliases like "go" -> "golang", "gem" -> "rubygems", and drops the
// suffix that OSV allows after a colon, as in "Debian:12" -> "debian".
func NormalizeEcosystem(ecosystem string) string {
	name, _, _ := strings.Cut(strings.ToLower(ecosystem), ":")
	if canonical, ok := ecosystemAliases[name]; ok {
		return canonical
	}
	return name
}

// EcosystemToPURLType converts an ecosystem name to the corresponding PURL type.
// OSV names of Linux distributions map to the type of their packages, as in
// "Ubuntu:24.04:LTS" -> "deb". Returns the normalized name if no mapping exists.
func EcosystemToPURLType(ecosystem string) string {
	normalized := NormalizeEcosystem(ecosystem)
	if t, ok := purlTypeForEcosystem[normalized]; ok {
		return t
	}
	if distro, ok := osvDistros[normalized]; ok {
		return distro.purlType
	}
	return normalized
}

// PURLTypeToEcosystem converts a PURL type back to an ecosystem name.
// This is the inverse of EcosystemToPURLType.
func PURLTypeToEcosystem(purlType string) string {
	// Reverse lookup
	for eco, pt := range purlTypeForEcosystem {
		if pt == purlType {
			return eco
		}
	}
	return purlType
}

// EcosystemToOSV converts an ecosystem name to the OSV ecosystem name.
// OSV uses specific capitalization and naming conventions. A suffix after a
// colon, such as a repository URL, is kept.
func EcosystemToOSV(ecosystem string) string {
	name, _, _ := strings.Cut(ecosystem, ":")
	if osv, ok := osvEcosystemNames[EcosystemToPURLType(name)]; ok {
		return osv + ecosystem[len(name):]
	}
	return ecosystem
}

// PURLTypeToOSV converts a PURL type to the OSV ecosystem name and reports
// whether the type is one OSV recognises. Unlike EcosystemToOSV, it takes the
// PURL type directly (skipping the ecosystem-name normalisation when the
// caller already has a parsed PURL) and returns ok=false on a miss rather
// than passing the input through, so callers that emit OSV records can fall
// back to a GIT range instead of writing an ecosystem the OSV schema will
// reject.
func PURLTypeToOSV(purlType string) (string, bool) {
	osv, ok := osvEcosystemNames[purlType]
	return osv, ok
}

// PURLTypeToDepsdev converts a PURL type to the deps.dev system name.
// Returns empty string if the type is not supported by deps.dev.
func PURLTypeToDepsdev(purlType string) string {
	if system, ok := depsdevSystemNames[purlType]; ok {
		return system
	}
	return ""
}

// MakePURL constructs a PURL from ecosystem-native package identifiers.
//
// It handles namespace extraction for ecosystems:
//   - npm: @scope/pkg -> namespace="@scope", name="pkg"
//   - maven: group:artifact -> namespace="group", name="artifact"
//   - golang: github.com/foo/bar -> namespace="github.com/foo", name="bar"
//   - git: codeberg.org/forgejo/forgejo -> namespace="codeberg.org", name="forgejo/forgejo"
//   - composer: vendor/package -> namespace="vendor", name="package"
//   - alpine: pkg -> namespace="alpine", name="pkg"
//   - arch: pkg -> namespace="arch", name="pkg"
//   - freebsd: pkg -> namespace="freebsd", name="pkg"
//   - debian and other OSV distributions: pkg -> namespace="debian", name="pkg"
//   - swift: host/owner/package -> namespace="host/owner", name="package"
//     or scope.package -> namespace="scope", name="package"
func MakePURL(ecosystem, name, version string) *PURL {
	purlType := EcosystemToPURLType(ecosystem)
	namespace, pkgName, ok := splitNamespace(ecosystem, name)
	if !ok {
		return nil
	}

	return New(purlType, namespace, pkgName, version, nil)
}

// MakePURLString is like MakePURL but returns the PURL as a string. It returns
// an empty string when the package identifier cannot be represented as a PURL.
func MakePURLString(ecosystem, name, version string) string {
	purlType := EcosystemToPURLType(ecosystem)
	namespace, pkgName, ok := splitNamespace(ecosystem, name)
	if !ok {
		return ""
	}
	namespace, pkgName, version = normalizeComponents(purlType, namespace, pkgName, version, "")
	return buildPURLString(purlType, namespace, pkgName, version, "")
}

// SupportedEcosystems returns a list of all supported ecosystem names.
// This includes both PURL types and common aliases.
func SupportedEcosystems() []string {
	seen := make(map[string]bool)
	var result []string

	// Add all known PURL types
	for _, t := range KnownTypes() {
		if !seen[t] {
			seen[t] = true
			result = append(result, t)
		}
	}

	// Add ecosystem aliases
	for alias := range ecosystemAliases {
		if !seen[alias] {
			seen[alias] = true
			result = append(result, alias)
		}
	}

	// Add ecosystems that map to different PURL types
	for eco := range purlTypeForEcosystem {
		if !seen[eco] {
			seen[eco] = true
			result = append(result, eco)
		}
	}

	for distro := range osvDistros {
		if !seen[distro] {
			seen[distro] = true
			result = append(result, distro)
		}
	}

	return result
}

// IsValidEcosystem returns true if the ecosystem is recognized.
func IsValidEcosystem(ecosystem string) bool {
	normalized := NormalizeEcosystem(ecosystem)
	purlType := EcosystemToPURLType(normalized)
	return IsKnownType(purlType)
}
