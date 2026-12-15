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
