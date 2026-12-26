package purl

import (
	"regexp"
	"strings"

	"github.com/git-pkgs/vers"
	packageurl "github.com/package-url/packageurl-go"
)

var swiftRegistryIdentity = regexp.MustCompile(`^[A-Za-z0-9]+(-[A-Za-z0-9]+)*\.[A-Za-z0-9]+([-_][A-Za-z0-9]+)*$`)

// CleanVersion returns plain versions unchanged. For version constraints, it
// uses the vers library to extract the lowest included version. If no included
// minimum can be identified, it returns the original string.
func CleanVersion(version, scheme string) string {
	if version == "" {
		return ""
	}
	if !hasConstraintSyntax(version, scheme) && vers.ValidWithScheme(version, scheme) {
		return version
	}

	r, err := vers.ParseNative(version, scheme)
	if err != nil {
		return version
	}

	if minimum, ok := r.MinimumVersion(); ok {
		return minimum
	}

	return version
}

func hasConstraintSyntax(version, scheme string) bool {
	constraint := strings.TrimSpace(version)
	if constraint == "" {
		return false
	}

	switch constraint[0] {
	case '<', '>', '=', '!', '^', '~':
		return true
	}

	switch scheme {
	case ecosystemMaven:
		return constraint[0] == '[' || constraint[0] == '('
	case "conan":
		return constraint == "*" || constraint == "*-" ||
			strings.HasSuffix(constraint, "-") || strings.Contains(constraint, "||") ||
			strings.Contains(constraint, ",")
	}

	return false
}

// BuildPURLString builds a PURL string from ecosystem-native identifiers. It
// returns an empty string when the identifier cannot be represented as a PURL.
func BuildPURLString(ecosystem, name, version, registryURL string) string {
	purlType := EcosystemToPURLType(ecosystem)
	namespace, pkgName, ok := splitNamespace(ecosystem, name)
	if !ok {
		return ""
	}
	cleanVersion := CleanVersion(version, purlType)

	if suppressRepositoryURL(purlType) {
		registryURL = ""
	}
	if registryURL != "" && !IsNonDefaultRegistry(purlType, registryURL) {
		registryURL = ""
	}

	namespace, pkgName, cleanVersion = normalizeComponents(purlType, namespace, pkgName, cleanVersion, registryURL)
	return buildPURLString(purlType, namespace, pkgName, cleanVersion, registryURL)
}

// normalizeComponents applies packageurl-go's per-type canonicalization
// (lowercasing composer names, PyPI underscore-to-dash, etc) so the fast-path
// string builders agree with Parse. The registryURL is passed as a
// repository_url qualifier because some types (mlflow) vary name casing by
// registry. Normalize's error is ignored so the result matches New, which also
// discards it; whatever fields Normalize wrote before erroring are kept.
func normalizeComponents(purlType, namespace, name, version, registryURL string) (string, string, string) {
	var q packageurl.Qualifiers
	if registryURL != "" {
		q = packageurl.Qualifiers{{Key: "repository_url", Value: registryURL}}
	}
	p := packageurl.PackageURL{
		Type:       purlType,
		Namespace:  namespace,
		Name:       name,
		Version:    version,
		Qualifiers: q,
	}
	_ = p.Normalize()
	preserveGolangCase(&p, namespace, name)
	lowercaseCaseInsensitive(&p)
	return p.Namespace, p.Name, p.Version
}

// suppressRepositoryURL reports whether BuildPURLString should drop the
// caller's registryURL instead of emitting a repository_url qualifier. Helm
// Chart.yaml repository values include machine-local aliases and relative
// file paths that do not identify a package outside the author's environment,
// and the pkg:helm type has no accepted repository_url qualifier definition.
func suppressRepositoryURL(purlType string) bool {
	return purlType == "helm"
}

func buildPURLString(purlType, namespace, name, version, registryURL string) string {
	if purlType == ecosystemGit {
		p := PURL{packageurl.PackageURL{Type: purlType, Namespace: namespace, Name: name, Version: version}}
		if registryURL != "" {
			p.Qualifiers = packageurl.Qualifiers{{Key: "repository_url", Value: registryURL}}
		}
		return p.String()
	}
	n := len("pkg:") + len(purlType) + escapedNamespaceLength(namespace) + 1 + escapedComponentLength(name)
	if version != "" {
		n += 1 + escapedComponentLength(version)
	}
	if registryURL != "" {
		n += len("?repository_url=") + escapedQualifierLength(registryURL)
	}

	var b strings.Builder
	b.Grow(n)

	b.WriteString("pkg:")
	b.WriteString(purlType)
	start := 0
	for i := 0; i <= len(namespace); i++ {
		if i == len(namespace) || namespace[i] == '/' {
			if i > start {
				b.WriteByte('/')
				writeComponentEscaped(&b, namespace[start:i])
			}
			start = i + 1
		}
	}
	b.WriteByte('/')
	writeComponentEscaped(&b, name)
	if version != "" {
		b.WriteByte('@')
		writeComponentEscaped(&b, version)
	}
	if registryURL != "" {
		b.WriteString("?repository_url=")
		writeQualifierEscaped(&b, registryURL)
	}

	return b.String()
}

func escapedNamespaceLength(namespace string) int {
	n := 0
	start := 0
	for i := 0; i <= len(namespace); i++ {
		if i == len(namespace) || namespace[i] == '/' {
			if i > start {
				n += 1 + escapedComponentLength(namespace[start:i])
			}
			start = i + 1
		}
	}
	return n
}

func escapedComponentLength(s string) int {
	n := len(s)
	for i := 0; i < len(s); i++ {
		if !isComponentSafe(s[i]) {
			n += 2 //nolint:mnd
		}
	}
	return n
}

func escapedQualifierLength(s string) int {
	n := len(s)
	for i := 0; i < len(s); i++ {
		if !isQualifierValueSafe(s[i]) {
			n += 2 //nolint:mnd
		}
	}
	return n
}

// splitNamespace extracts namespace and package name from an ecosystem-native
// package identifier. It reports false when the identifier cannot be represented
// by its ecosystem's PURL type.
func splitNamespace(ecosystem, name string) (namespace, pkgName string, ok bool) {
	pkgName = name
	ok = true
	normalized := NormalizeEcosystem(ecosystem)

	if ns, found := defaultNamespaces[normalized]; found {
		namespace = ns
	} else if distro, found := osvDistros[normalized]; found {
		namespace = distro.namespace
	}

	switch normalized {
	case ecosystemGit:
		namespace, pkgName, ok = strings.Cut(name, "/")
		if !ok || namespace == "" || pkgName == "" || strings.HasSuffix(pkgName, "/") || strings.Contains(name, "//") {
			return "", "", false
		}
	case ecosystemNPM:
		if strings.HasPrefix(name, "@") {
			if i := strings.IndexByte(name, '/'); i >= 0 {
				namespace = name[:i]
				pkgName = name[i+1:]
			}
		}
	case ecosystemGolang, "docker", "huggingface":
		if i := strings.LastIndex(name, "/"); i > 0 {
			namespace = name[:i]
			pkgName = name[i+1:]
			if pkgName == "" {
				return "", "", false
			}
		}
	case ecosystemMaven:
		if i := strings.IndexByte(name, ':'); i >= 0 {
			namespace = name[:i]
			pkgName = name[i+1:]
		}
	case ecosystemPackagist, ecosystemComposer:
		if i := strings.IndexByte(name, '/'); i >= 0 {
			namespace = name[:i]
			pkgName = name[i+1:]
		}
	case ecosystemGitHubActions:
		if i := strings.IndexByte(name, '/'); i >= 0 {
			namespace = name[:i]
			rest := name[i+1:]
			if j := strings.IndexByte(rest, '/'); j >= 0 {
				pkgName = rest[:j]
			} else {
				pkgName = rest
			}
		}
	case purlTypeVSCodeExtension:
		return splitVSCodeExtension(name)
	case purlTypeTerraform:
		return splitTerraform(name)
	case ecosystemSwift:
		return splitSwift(name)
	}
	return
}

func splitSwift(name string) (namespace, pkgName string, ok bool) {
	const maxScopeLength, maxNameLength = 39, 100
	i := strings.LastIndexByte(name, '/')
	if i < 0 {
		namespace, pkgName, ok = strings.Cut(name, ".")
		if !ok || len(namespace) > maxScopeLength || len(pkgName) > maxNameLength || !swiftRegistryIdentity.MatchString(name) {
			return "", "", false
		}
		return namespace, pkgName, true
	}
	if i == 0 || i == len(name)-1 {
		return "", "", false
	}
	namespace = name[:i]
	ownerSeparator := strings.IndexByte(namespace, '/')
	if ownerSeparator <= 0 || ownerSeparator == len(namespace)-1 || strings.Contains(namespace, "//") {
		return "", "", false
	}
	return namespace, name[i+1:], true
}

// splitVSCodeExtension splits VS Code's publisher.name extension identifier.
func splitVSCodeExtension(name string) (publisher, extension string, ok bool) {
	publisher, extension, ok = strings.Cut(name, ".")
	if !ok || publisher == "" || extension == "" {
		return "", "", false
	}
	return publisher, extension, true
}

// splitTerraform splits a Terraform address without its registry hostname:
// namespace/type for a provider, namespace/name/system for a module, whose
// namespace is then namespace/name.
func splitTerraform(name string) (namespace, pkgName string, ok bool) {
	const providerSegments, moduleSegments = 2, 3
	segments := strings.Split(name, "/")
	if len(segments) < providerSegments || len(segments) > moduleSegments {
		return "", "", false
	}
	for _, segment := range segments {
		if segment == "" {
			return "", "", false
		}
	}
	// Terraform allows no dot in a namespace, so one marks a hostname.
	if strings.Contains(segments[0], ".") {
		return "", "", false
	}
	i := strings.LastIndexByte(name, '/')
	return name[:i], name[i+1:], true
}

// writeComponentEscaped writes s to b, percent-encoding characters that are not safe
// in PURL path components (namespace, name, version).
func writeComponentEscaped(b *strings.Builder, s string) {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isComponentSafe(c) {
			b.WriteByte(c)
		} else {
			b.WriteByte('%')
			b.WriteByte(hexDigit(c >> 4))   //nolint:mnd
			b.WriteByte(hexDigit(c & 0x0f)) //nolint:mnd
		}
	}
}

// isComponentSafe returns true for characters that can appear unencoded in
// PURL namespace/name/version segments. Matches the fork's isPurlSafe.
func isComponentSafe(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') ||
		c == '-' || c == '.' || c == '_' || c == '~' ||
		c == '!' || c == '$' || c == '&' || c == '\'' ||
		c == '(' || c == ')' || c == '*' ||
		c == ',' || c == ';' || c == '=' || c == ':'
}

// writeQualifierEscaped writes s to b, percent-encoding characters that are not safe
// in PURL qualifier values.
func writeQualifierEscaped(b *strings.Builder, s string) {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isQualifierValueSafe(c) {
			b.WriteByte(c)
		} else {
			b.WriteByte('%')
			b.WriteByte(hexDigit(c >> 4))   //nolint:mnd
			b.WriteByte(hexDigit(c & 0x0f)) //nolint:mnd
		}
	}
}

func isQualifierValueSafe(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') ||
		c == '-' || c == '.' || c == '_' || c == '~' || c == ':'
}

func hexDigit(b byte) byte {
	if b < 10 { //nolint:mnd
		return '0' + b
	}
	return 'A' + b - 10 //nolint:mnd
}
