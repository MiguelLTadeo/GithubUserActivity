https://github.com/MiguelLTadeo/GithubUserActivity

# GithubUserActivity

A simple command line interface (CLI) written in Go that fetches the recent public activity of a GitHub user and prints it in the terminal.

It uses only the Go standard library (`net/http`, `encoding/json`) to talk to the [GitHub REST API](https://docs.github.com/en/rest/activity/events) — no external dependencies.

## Requirements

- [Go](https://go.dev/dl/) 1.27.1 or newer (see `go.mod`)
- An internet connection (the app calls `https://api.github.com`)

Check your Go installation:

```bash
go version
```

## Getting the code

```bash
git clone https://github.com/MiguelLTadeo/GithubUserActivity.git
cd GithubUserActivity
```

## Running

### Option 1: run directly with `go run`

```bash
go run . <username>
```

Example:

```bash
go run . kamranahmedse
```

### Option 2: build a binary

Build an executable named `github-activity`:

```bash
go build -o github-activity .
```

Then run it:

```bash
./github-activity <username>
```

### Option 3: install it globally

```bash
go install .
```

This puts the binary (named `GithubUserActivity`) in `$(go env GOPATH)/bin`. Make sure that directory is in your `PATH`:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
GithubUserActivity <username>
```

If you prefer the `github-activity` command name, build it into a folder already on your `PATH` instead:

```bash
go build -o "$(go env GOPATH)/bin/github-activity" .
github-activity <username>
```

## Example output

```
kamranahmedse pushed 3 commits to kamranahmedse/developer-roadmap
kamranahmedse opened Add new roadmap in kamranahmedse/developer-roadmap
kamranahmedse starred kamranahmedse/developer-roadmap
kamranahmedse created a branch named refs/heads/feature for kamranahmedse/developer-roadmap
```

## Supported event types

| GitHub event                    | What is shown                                  |
| ------------------------------- | ---------------------------------------------- |
| `PushEvent`                     | Number of commits pushed to a repository       |
| `CreateEvent`                   | Repository, branch or tag created              |
| `DeleteEvent`                   | Branch or tag deleted                          |
| `IssuesEvent`                   | Issue opened, closed, reopened, etc.           |
| `IssueCommentEvent`             | Comment on an issue                            |
| `PullRequestEvent`              | Pull request opened, closed, merged, etc.      |
| `PullRequestReviewEvent`        | Review on a pull request                       |
| `PullRequestReviewCommentEvent` | Comment on a pull request review               |
| `CommitCommentEvent`            | Comment on a commit                            |
| `ForkEvent`                     | Repository forked                              |
| `WatchEvent`                    | Repository starred                             |
| `ReleaseEvent`                  | Release published                              |
| `MemberEvent`                   | Collaborator added to a repository             |
| `PublicEvent`                   | Repository made public                         |
| `DiscussionEvent`               | Discussion created                             |
| `GollumEvent`                   | Wiki page created or edited                    |

## Error handling

The app prints a message instead of crashing when something goes wrong:

- **Invalid username** — the API returns `404`, shown as `Invalid status code returned! 404`.
- **Rate limit / forbidden** — `Forbidden!` (403) or `Too many requests!` (429).
- **Network failure** — the underlying Go error is printed.
- **Unsupported or malformed event** — an error is printed for that event and the remaining events are still shown.

> **Note on rate limits:** unauthenticated requests to the GitHub API are limited to 60 per hour per IP. Each `PushEvent` makes one extra request to count its commits, so checking a very active user can use up the limit quickly. If you see `Forbidden!` or `Too many requests!`, wait a while and try again.

## Project structure

```
.
├── main.go              # CLI entry point: reads the username argument and prints the activity
├── internal/
│   └── github.go        # GitHub API calls, event types and output formatting
├── go.mod
└── README.md
```

## About

This project is a solution to the [GitHub User Activity](https://roadmap.sh/projects/github-user-activity) project from roadmap.sh.
