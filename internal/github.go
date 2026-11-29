package internal

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

type EventObject struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"`
	Public    bool            `json:"public"`
	CreatedAt time.Time       `json:"created_at"`
	Repo      RepoObject      `json:"repo"`
	Actor     ActorObject     `json:"actor"`
	Org       OrgObject       `json:"org"`
	Payload   json.RawMessage `json:"payload"`
}

type ActorObject struct {
	ID           int    `json:"id"`
	Login        string `json:"login"`
	DisplayLogin string `json:"display_login"`
	GravatarId   string `json:"gravatar_id"`
	URL          string `json:"url"`
	AvatarURL    string `json:"avatar_url"`
}

type RepoObject struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

type OrgObject struct {
	ID         int    `json:"id"`
	Login      string `json:"login"`
	GravatarId string `json:"gravatar_id"`
	URL        string `json:"url"`
	AvatarURL  string `json:"avatar_url"`
}

//objetos nos payloads

type CommentObject struct {
	Body *string `json:"body"`
}

type DiscussionObject struct {
	Body *string `json:"body"`
}

type ForkeeObject struct {
	Name string `json:"name"`
}

type GollumPagesObject struct {
	PageName string `json:"page_name"`
	Action   string `json:"action"`
}

type IssueObject struct {
	Title string `json:"title"`
}

type MemberObject struct {
	Login string `json:"login"`
}

type PullRequestBranch struct {
	Ref string `json:"ref"`
}

type PullRequestObject struct {
	Number int               `json:"number"`
	URL    string            `json:"url"`
	Head   PullRequestBranch `json:"head"`
	Base   PullRequestBranch `json:"base"`
}

type ReviewObject struct {
	State string  `json:"state"`
	Body  *string `json:"body"`
}

type ReleaseObject struct {
	Body *string `json:"body"`
	Name *string `json:"name"`
}

//payloads

type CommitCommentEventPayload struct {
	Action  string        `json:"action"`
	Comment CommentObject `json:"comment"`
}

type CreateEventPayload struct {
	Ref          string `json:"ref"`
	RefType      string `json:"ref_type"`
	FullRef      string `json:"full_ref"`
	MasterBranch string `json:"master_branch"`
	Description  string `json:"description"`
	PusherType   string `json:"pusher_type"`
}

type DeleteEventPayload struct {
	Ref        string `json:"ref"`
	RefType    string `json:"ref_type"`
	FullRef    string `json:"full_ref"`
	PusherType string `json:"pusher_type"`
}

type DiscussionEventPayload struct {
	Action     string           `json:"action"`
	Discussion DiscussionObject `json:"discussion"`
}

type ForkEventPayload struct {
	Action string       `json:"action"`
	Forkee ForkeeObject `json:"forkee"`
}

type GollumEventPayload struct {
	Pages []GollumPagesObject `json:"pages"`
}

type IssueCommentEventPayload struct {
	Action  string        `json:"action"`
	Issue   IssueObject   `json:"issue"`
	Comment CommentObject `json:"comment"`
}

type IssueEventPayload struct {
	Action string      `json:"action"`
	Issue  IssueObject `json:"issue"`
}

type MemberEventPayload struct {
	Action string       `json:"action"`
	Member MemberObject `json:"member"`
}

type PullRequestEventPayload struct {
	Action      string            `json:"action"`
	PullRequest PullRequestObject `json:"pull_request"`
}

type PullRequestReviewPayload struct {
	Action      string            `json:"action"`
	PullRequest PullRequestObject `json:"pull_request"`
	Review      ReviewObject      `json:"review"`
}

type PullRequestReviewCommentEventPayload struct {
	Action      string            `json:"action"`
	PullRequest PullRequestObject `json:"pull_request"`
	Comment     CommentObject     `json:"comment"`
}

type PushEventPayload struct {
	Action  string `json:"action"`
	RefType string `json:"ref_type"`
	Commits []struct {
		Message string `json:"message"`
	} `json:"commits"`
	RepositoryId int    `json:"repository_id"`
	Ref          string `json:"ref"`
	Head         string `json:"head"`
	Before       string `json:"before"`
}

type ReleaseEventPayload struct {
	Action  string        `json:"action"`
	Release ReleaseObject `json:"release"`
}

type WatchEventPayload struct {
	Action string `json:"action"`
}

func FetchGithubActivity(user string) ([]EventObject, error) {
	resp, err := http.Get("https://api.github.com/users/" + user + "/events")

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	switch resp.StatusCode {
	case 200:

		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}

		var ev []EventObject
		if err = json.Unmarshal(data, &ev); err != nil {
			return nil, err
		}

		return ev, nil
	case 403:
		return nil, fmt.Errorf("Forbidden!")
	case 429:
		return nil, fmt.Errorf("Too many requests!")
	default:
		return nil, fmt.Errorf("Invalid status code returned! %d", resp.StatusCode)
	}
}

func FetchCommitsPushed(ev EventObject, p PushEventPayload) (*int, error) {
	//https://github.com/OWNER/REPOSITORY/compare/OLDER_COMMIT..NEWER_COMMIT
	resp, err := http.Get("https://api.github.com/repos/" + ev.Repo.Name + "/compare/" + p.Before + "..." + p.Head)

	if err != nil {
		return nil, err
	}

	var body struct {
		TotalCommits int `json:"total_commits"`
	}

	defer resp.Body.Close()

	switch resp.StatusCode {
	case 200:
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}

		if err = json.Unmarshal(data, &body); err != nil {
			return nil, err
		}

		return &body.TotalCommits, nil
	case 403, 429:
		return nil, fmt.Errorf("Invalid status from API: %s", resp.Status)
	default:
		return nil, fmt.Errorf("Invalid status code fetching commits! %d", resp.StatusCode)
	}
}

func FormatActivityPhrase(ev EventObject) (*string, error) {
	switch ev.Type {
	case "CommitCommentEvent": //ok
		var p CommitCommentEventPayload

		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return nil, err
		}

		if p.Comment.Body == nil {
			return nil, fmt.Errorf("Invalid body!")
		}

		var phrase string

		phrase = ev.Actor.Login + " " + p.Action + " a comment (" + *p.Comment.Body + ")" + " in a commit"

		return &phrase, nil
	case "CreateEvent": //ok
		var p CreateEventPayload

		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return nil, err
		}

		var phrase string

		if p.RefType == "repository" {
			phrase = ev.Actor.Login + " created a repository named " + ev.Repo.Name
		} else {
			phrase = ev.Actor.Login + " created a " + p.RefType + " named " + p.FullRef + " for " + ev.Repo.Name
		}

		return &phrase, nil
	case "DeleteEvent": //ok
		var p DeleteEventPayload

		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return nil, err
		}

		var phrase string

		phrase = ev.Actor.Login + " deleted a " + p.RefType + " from " + ev.Repo.Name

		return &phrase, nil
	case "DiscussionEvent": //ok
		var p DiscussionEventPayload

		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return nil, err
		}

		if p.Discussion.Body == nil {
			return nil, fmt.Errorf("Invalid body!")
		}

		var phrase string

		phrase = ev.Actor.Login + " " + p.Action + " a discussion(" + *p.Discussion.Body + ")"

		return &phrase, nil
	case "ForkEvent": //ok
		var p ForkEventPayload

		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return nil, err
		}

		var phrase string

		phrase = ev.Actor.Login + " " + p.Action + " a repository(" + ev.Repo.Name + ")"

		return &phrase, nil
	case "GollumEvent":
		var p GollumEventPayload

		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return nil, err
		}

		var phrase string

		phrase = ""

		for i, page := range p.Pages {
			if i > 0 {
				phrase += "\n"
			}
			phrase = phrase + ev.Actor.Login + " " + page.Action + " a page(" + page.PageName + ")"
		}

		return &phrase, nil
	case "IssueCommentEvent":
		var p IssueCommentEventPayload

		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return nil, err
		}

		if p.Comment.Body == nil {
			return nil, fmt.Errorf("Invalid body!")
		}

		var phrase string

		phrase = ev.Actor.Login + " " + p.Action + " a comment(" + *p.Comment.Body + ") in issue(" + p.Issue.Title + ")"

		return &phrase, nil
	case "IssuesEvent":
		var p IssueEventPayload

		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return nil, err
		}

		var phrase string

		phrase = ev.Actor.Login + " " + p.Action + " " + p.Issue.Title + " in " + ev.Repo.Name

		return &phrase, nil
	case "MemberEvent":
		var p MemberEventPayload

		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return nil, err
		}

		var phrase string

		phrase = ev.Actor.Login + " " + p.Action + " " + p.Member.Login + " to " + ev.Repo.Name

		return &phrase, nil
	case "PublicEvent":
		var phrase string

		phrase = ev.Actor.Login + " made " + ev.Repo.Name + " public "

		return &phrase, nil
	case "PullRequestEvent":
		var p PullRequestEventPayload

		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return nil, err
		}

		var phrase string

		numStr := strconv.Itoa(p.PullRequest.Number)

		phrase = ev.Actor.Login + " " + p.Action + " pull request #" + numStr + "(" + p.PullRequest.Head.Ref + " -> " + p.PullRequest.Base.Ref + ")" + " in " + ev.Repo.Name

		return &phrase, nil
	case "PullRequestReviewEvent":
		var p PullRequestReviewPayload

		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return nil, err
		}

		var phrase string

		numStr := strconv.Itoa(p.PullRequest.Number)

		phrase = ev.Actor.Login + " " + p.Action + " a review in #" + numStr

		return &phrase, nil
	case "PullRequestReviewCommentEvent":
		var p PullRequestReviewCommentEventPayload

		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return nil, err
		}

		if p.Comment.Body == nil {
			return nil, fmt.Errorf("Invalid body!")
		}

		var phrase string

		numStr := strconv.Itoa(p.PullRequest.Number)

		phrase = ev.Actor.Login + " " + p.Action + " commented " + *p.Comment.Body + " in #" + numStr

		return &phrase, nil

	case "PushEvent":
		var p PushEventPayload

		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return nil, err
		}

		totalCommits, err := FetchCommitsPushed(ev, p)

		if err != nil {
			return nil, err
		}

		var phrase string

		phrase = ev.Actor.Login + " pushed " + strconv.Itoa(*totalCommits) + " commits to " + ev.Repo.Name

		return &phrase, nil
	case "ReleaseEvent":
		var p ReleaseEventPayload
		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return nil, err
		}

		var phrase string

		if p.Release.Name == nil || p.Release.Body == nil {
			return nil, fmt.Errorf("Invalid name and body!")
		}

		phrase = ev.Actor.Login + " " + p.Action + " " + *p.Release.Name + " with body " + *p.Release.Body

		return &phrase, nil

	case "WatchEvent":
		var p WatchEventPayload
		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return nil, err
		}

		var phrase string

		phrase = ev.Actor.Login + " " + "starred" + " " + ev.Repo.Name

		return &phrase, nil
	default:
		return nil, fmt.Errorf("Invalid Type!")
	}
}
