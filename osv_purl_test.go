package purl

import "testing"

func TestPURLToOSV(t *testing.T) {
	tests := []struct {
		purlType, namespace string
		want                string
		ok                  bool
	}{
		// A distribution package is named by type and namespace together.
		{"deb", "debian", "Debian", true},
		{"deb", "ubuntu", "Ubuntu", true},
		{"deb", "raspberry-pi-os", "Raspberry Pi OS", true},
		{"rpm", "redhat", "Red Hat", true},
		{"rpm", "opensuse", "openSUSE", true},
		{"rpm", "rocky-linux", "Rocky Linux", true},
		{"apk", "alpine", "Alpine", true},
		{"apk", "wolfi", "Wolfi", true},
		{"apk", "bellsoft-hardened-containers", "BellSoft Hardened Containers", true},
		// The namespace is compared the way Parse normalizes it.
		{"deb", "Debian", "Debian", true},
		// A distribution OSV does not know has no ecosystem, and neither does
		// a bare type.
		{"deb", "", "", false},
		{"deb", "gentoo", "", false},
		{"rpm", "fedora", "", false},
		{"apk", "postmarketos", "", false},
		// Types outside the distributions fall back to PURLTypeToOSV and
		// ignore the namespace.
		{"npm", "@angular", "npm", true},
		{"pypi", "", "PyPI", true},
		{"maven", "org.apache", "Maven", true},
		{"cocoapods", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.purlType+"/"+tt.namespace, func(t *testing.T) {
			got, ok := PURLToOSV(tt.purlType, tt.namespace)
			if got != tt.want || ok != tt.ok {
				t.Errorf("PURLToOSV(%q, %q) = %q, %v; want %q, %v", tt.purlType, tt.namespace, got, ok, tt.want, tt.ok)
			}
		})
	}
}

// Every distribution that OSV names must be reachable from the PURL that
// MakePURLString builds for it, so the two tables cannot drift apart.
func TestPURLToOSVCoversEveryDistro(t *testing.T) {
	for key, distro := range osvDistros {
		got, ok := PURLToOSV(distro.purlType, distro.namespace)
		if !ok || got != distro.osvName {
			t.Errorf("%s: PURLToOSV(%q, %q) = %q, %v; want %q", key, distro.purlType, distro.namespace, got, ok, distro.osvName)
		}
	}
}
