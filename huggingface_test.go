package purl_test

import (
	"testing"

	"github.com/git-pkgs/purl"
)

func TestHuggingfaceModelPURLs(t *testing.T) {
	const native = "distilbert/distilbert-base-uncased"
	const version = "043235d6088ecd3dd5fb5ca3592b6913fd516027"
	const want = "pkg:huggingface/distilbert/distilbert-base-uncased@" + version
	for _, got := range []string{
		purl.New("huggingface", "distilbert", "distilbert-base-uncased", version, nil).String(),
		purl.MakePURL("huggingface", native, version).String(),
		purl.MakePURLString("huggingface", native, version),
		purl.BuildPURLString("huggingface", native, version, ""),
	} {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestTrailingSlashNameBuildsNoPURL(t *testing.T) {
	for _, ecosystem := range []string{"huggingface", "golang", "docker"} {
		if got := purl.MakePURL(ecosystem, "owner/", "1.0.0"); got != nil {
			t.Errorf("MakePURL(%q) = %q, want nil", ecosystem, got.String())
		}
		if got := purl.MakePURLString(ecosystem, "owner/", "1.0.0"); got != "" {
			t.Errorf("MakePURLString(%q) = %q, want empty", ecosystem, got)
		}
		if got := purl.BuildPURLString(ecosystem, "owner/", "1.0.0", ""); got != "" {
			t.Errorf("BuildPURLString(%q) = %q, want empty", ecosystem, got)
		}
	}
}
