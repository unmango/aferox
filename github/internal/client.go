package internal

import (
	"os"

	"github.com/google/go-github/v94/github"
)

func DefaultClient() *github.Client {
	var opts []github.ClientOptionsFunc
	if token := os.Getenv("GITHUB_TOKEN"); token != "" {
		opts = append(opts, github.WithAuthToken(token))
	}

	client, err := github.NewClient(opts...)
	if err != nil {
		panic(err) // Unreachable: a non-empty token is the only option.
	}

	return client
}
