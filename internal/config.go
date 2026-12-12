package internal

import (
	"errors"
	"simplerick/internal/env"
	"strings"
)

type SentryWebhookConfig struct {
	Secret           []byte
	IssuesWebhookUrl string
}

type GithubWebhookConfig struct {
	Secret              []byte
	ChangelogWebhookUrl string
	ReleasesWebhookUrl  string
	// IgnoredRepositories holds lowercased repository names ("infrastructure")
	// or full names ("bf3rm/infrastructure") whose events are dropped.
	IgnoredRepositories map[string]struct{}
}

// IsRepositoryIgnored reports whether events for the repository should be dropped.
func (c GithubWebhookConfig) IsRepositoryIgnored(name, fullName string) bool {
	_, byName := c.IgnoredRepositories[strings.ToLower(name)]
	_, byFullName := c.IgnoredRepositories[strings.ToLower(fullName)]
	return byName || byFullName
}

func ProvideSentryWebhookConfig() (SentryWebhookConfig, error) {
	secret := env.GetBytes("SENTRY_WEBHOOK_SECRET", nil)
	issuesWebhookUrl := env.GetString("SENTRY_ISSUES_WEBHOOK_URL", "")

	if len(issuesWebhookUrl) == 0 {
		return SentryWebhookConfig{}, errors.New("environment variable SENTRY_ISSUES_WEBHOOK_URL is not set")
	}

	return SentryWebhookConfig{secret, issuesWebhookUrl}, nil
}

func ProvideGithubWebhookConfig() (GithubWebhookConfig, error) {
	secret := env.GetBytes("GITHUB_WEBHOOK_SECRET", nil)
	changelogWebhookUrl := env.GetString("GITHUB_CHANGES_WEBHOOK_URL", "")
	releasesWebhookUrl := env.GetString("GITHUB_RELEASES_WEBHOOK_URL", "")

	if len(changelogWebhookUrl) == 0 {
		return GithubWebhookConfig{}, errors.New("environment variable GITHUB_CHANGES_WEBHOOK_URL is not set")
	}

	if len(releasesWebhookUrl) == 0 {
		return GithubWebhookConfig{}, errors.New("environment variable GITHUB_RELEASES_WEBHOOK_URL is not set")
	}

	ignoredRepositories := map[string]struct{}{}
	for _, repo := range strings.Split(env.GetString("GITHUB_IGNORED_REPOSITORIES", "Infrastructure"), ",") {
		if repo = strings.ToLower(strings.TrimSpace(repo)); repo != "" {
			ignoredRepositories[repo] = struct{}{}
		}
	}

	return GithubWebhookConfig{secret, changelogWebhookUrl, releasesWebhookUrl, ignoredRepositories}, nil
}
