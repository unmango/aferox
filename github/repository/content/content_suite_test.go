package content_test

import (
	"testing"

	"github.com/google/go-github/v94/github"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/unmango/aferox/github/internal"
)

var client *github.Client

func TestContent(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Content Suite")
}

var _ = BeforeSuite(func() {
	client = internal.DefaultClient()
})
