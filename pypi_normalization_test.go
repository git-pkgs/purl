package purl

import "testing"

func TestPyPINamesFoldSeparators(t *testing.T) {
	for name, tc := range map[string]struct{ input, want string }{
		"a dot":                    {"pkg:pypi/zope.interface@6.0", "pkg:pypi/zope-interface@6.0"},
		"an underscore":            {"pkg:pypi/zope_interface@6.0", "pkg:pypi/zope-interface@6.0"},
		"already folded":           {"pkg:pypi/zope-interface@6.0", "pkg:pypi/zope-interface@6.0"},
		"upper case":               {"pkg:pypi/Zope.Interface@6.0", "pkg:pypi/zope-interface@6.0"},
		"runs of separators":       {"pkg:pypi/Foo._-Bar", "pkg:pypi/foo-bar"},
		"the spec test suite case": {"pkg:pypi/My.PyPI_.--._Package@1.11.1.dev1", "pkg:pypi/my-pypi-package@1.11.1.dev1"},
		"a dot in the version":     {"pkg:pypi/requests@2.31.0.post1", "pkg:pypi/requests@2.31.0.post1"},
	} {
		t.Run(name, func(t *testing.T) {
			p, err := Parse(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if got := p.String(); got != tc.want {
				t.Errorf("Parse(%q).String() = %q, want %q", tc.input, got, tc.want)
			}
			if got := p.ComparisonForm().String(); got != tc.want {
				t.Errorf("ComparisonForm = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPyPIConstructorsAgreeWithParse(t *testing.T) {
	const want = "pkg:pypi/zope-interface@6.0"

	if got := New("pypi", "", "zope.interface", "6.0", nil).String(); got != want {
		t.Errorf("New = %q, want %q", got, want)
	}
	if got := MakePURLString("pypi", "zope.interface", "6.0"); got != want {
		t.Errorf("MakePURLString = %q, want %q", got, want)
	}
	if got := BuildPURLString("pypi", "zope.interface", "6.0", ""); got != want {
		t.Errorf("BuildPURLString = %q, want %q", got, want)
	}
}
