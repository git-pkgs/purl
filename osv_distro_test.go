package purl

import (
	"slices"
	"strings"
	"testing"
)

func TestOSVDistroNames(t *testing.T) {
	tests := []struct {
		ecosystem string
		normal    string
		want      string
	}{
		{"AlmaLinux:9", "almalinux", "pkg:rpm/almalinux/curl@1.0"},
		{"Alpaquita:23", "alpaquita", "pkg:apk/alpaquita/curl@1.0"},
		{"Alpine:v3.16", "alpine", "pkg:apk/alpine/curl@1.0"},
		{"Azure Linux:3", "azure linux", "pkg:rpm/azure-linux/curl@1.0"},
		{"BellSoft Hardened Containers:23", "bellsoft hardened containers", "pkg:apk/bellsoft-hardened-containers/curl@1.0"},
		{"Chainguard", "chainguard", "pkg:apk/chainguard/curl@1.0"},
		{"CleanStart", "cleanstart", "pkg:apk/cleanstart/curl@1.0"},
		{"Debian", "debian", "pkg:deb/debian/curl@1.0"},
		{"Debian:12", "debian", "pkg:deb/debian/curl@1.0"},
		{"Mageia:9", "mageia", "pkg:rpm/mageia/curl@1.0"},
		{"MinimOS", "minimos", "pkg:apk/minimos/curl@1.0"},
		{"Photon OS:3.0", "photon os", "pkg:rpm/photon-os/curl@1.0"},
		{"Raspberry Pi OS:12", "raspberry pi os", "pkg:deb/raspberry-pi-os/curl@1.0"},
		{"Red Hat:enterprise_linux:9::baseos", "red hat", "pkg:rpm/redhat/curl@1.0"},
		{"Rocky Linux:9", "rocky linux", "pkg:rpm/rocky-linux/curl@1.0"},
		{"SUSE:Linux Enterprise Server 15 SP6", "suse", "pkg:rpm/suse/curl@1.0"},
		{"Ubuntu:24.04:LTS", "ubuntu", "pkg:deb/ubuntu/curl@1.0"},
		{"Wolfi", "wolfi", "pkg:apk/wolfi/curl@1.0"},
		{"openEuler:24.03-LTS", "openeuler", "pkg:rpm/openeuler/curl@1.0"},
		{"openSUSE:Leap 15.6", "opensuse", "pkg:rpm/opensuse/curl@1.0"},
	}

	supported := SupportedEcosystems()
	for _, tt := range tests {
		t.Run(tt.ecosystem, func(t *testing.T) {
			if got := NormalizeEcosystem(tt.ecosystem); got != tt.normal {
				t.Errorf("NormalizeEcosystem = %q, want %q", got, tt.normal)
			}
			for name, got := range map[string]string{
				"MakePURL":        MakePURL(tt.ecosystem, "curl", "1.0").String(),
				"MakePURLString":  MakePURLString(tt.ecosystem, "curl", "1.0"),
				"BuildPURLString": BuildPURLString(tt.ecosystem, "curl", "1.0", ""),
			} {
				if got != tt.want {
					t.Errorf("%s = %q, want %q", name, got, tt.want)
				}
			}
			p, err := Parse(tt.want)
			if err != nil {
				t.Fatal(err)
			}
			if got := EcosystemToPURLType(tt.ecosystem); got != p.Type {
				t.Errorf("EcosystemToPURLType = %q, want %q", got, p.Type)
			}
			osvName, suffix, hasSuffix := strings.Cut(tt.ecosystem, ":")
			for _, ecosystem := range []string{osvName, strings.ToLower(osvName), strings.ToUpper(osvName)} {
				if hasSuffix {
					ecosystem += ":" + suffix
				}
				if got := EcosystemToOSV(ecosystem); got != tt.ecosystem {
					t.Errorf("EcosystemToOSV(%q) = %q, want %q", ecosystem, got, tt.ecosystem)
				}
			}
			if !IsValidEcosystem(tt.ecosystem) {
				t.Error("IsValidEcosystem = false")
			}
			if !slices.Contains(supported, tt.normal) {
				t.Errorf("SupportedEcosystems has no %q", tt.normal)
			}
		})
	}
}

func TestOSVDistrosDoNotChangeReverseLookup(t *testing.T) {
	for purlType, want := range map[string]string{"apk": "alpine", "deb": "deb", "rpm": "rpm"} {
		if got := PURLTypeToEcosystem(purlType); got != want {
			t.Errorf("PURLTypeToEcosystem(%q) = %q, want %q", purlType, got, want)
		}
	}
}

func TestSplitEcosystem(t *testing.T) {
	for _, tt := range []struct{ ecosystem, name, suffix string }{
		{"Debian:12", "debian", "12"},
		{"Ubuntu:24.04:LTS", "ubuntu", "24.04:LTS"},
		{"Maven:https://repo.example/m2", "maven", "https://repo.example/m2"},
		{"Go:x", "golang", "x"},
		{"crates.io", "cargo", ""},
		{"Debian:", "debian", ""},
		{"", "", ""},
	} {
		name, suffix := SplitEcosystem(tt.ecosystem)
		if name != tt.name || suffix != tt.suffix {
			t.Errorf("SplitEcosystem(%q) = %q, %q, want %q, %q", tt.ecosystem, name, suffix, tt.name, tt.suffix)
		}
		if got := NormalizeEcosystem(tt.ecosystem); got != tt.name {
			t.Errorf("NormalizeEcosystem(%q) = %q, want %q", tt.ecosystem, got, tt.name)
		}
	}
}

func TestEcosystemSuffix(t *testing.T) {
	const repo = "https://repo.example/m2"
	if got := EcosystemToPURLType("Maven:" + repo); got != "maven" {
		t.Errorf("EcosystemToPURLType = %q, want maven", got)
	}
	if got, want := EcosystemToOSV("maven:"+repo), "Maven:"+repo; got != want {
		t.Errorf("EcosystemToOSV = %q, want %q", got, want)
	}
	if got := EcosystemToOSV("notarealecosystem:1"); got != "notarealecosystem:1" {
		t.Errorf("EcosystemToOSV = %q, want an unknown name unchanged", got)
	}
	if got, want := MakePURLString("Maven:"+repo, "org.example:lib", "1.0"), "pkg:maven/org.example/lib@1.0"; got != want {
		t.Errorf("MakePURLString = %q, want %q", got, want)
	}
	if IsValidEcosystem("notarealecosystem:1") {
		t.Error("IsValidEcosystem accepts an unknown name with a suffix")
	}
}
