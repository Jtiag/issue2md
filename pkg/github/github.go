package github

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

type Issue struct {
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	Number    int        `json:"number"`
	URL       string     `json:"url"`
	Comments  int        `json:"comments"`
	User      User       `json:"user"`
	Reactions []Reaction `json:"-"`
}

func (i *Issue) ItemNumber() int {
	return i.Number
}

func (i *Issue) SetReactions(reactions []Reaction) {
	i.Reactions = reactions
}

type PullRequest struct {
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	Number    int        `json:"number"`
	URL       string     `json:"url"`
	Comments  int        `json:"comments"`
	User      User       `json:"user"`
	Reactions []Reaction `json:"-"`
}

func (pr *PullRequest) ItemNumber() int {
	return pr.Number
}

func (pr *PullRequest) SetReactions(reactions []Reaction) {
	pr.Reactions = reactions
}

type Discussion struct {
	Title    string `json:"title"`
	Body     string `json:"body"`
	Number   int    `json:"number"`
	URL      string `json:"url"`
	Comments int    `json:"comments_count"`
	User     User   `json:"user"`
}

type DiscussionComment struct {
	Body      string     `json:"body"`
	User      User       `json:"user"`
	ID        string     `json:"id"` // Changed from int to string (GraphQL returns string IDs)
	Reactions []Reaction `json:"-"`
}

type Comment struct {
	Body      string     `json:"body"`
	User      User       `json:"user"`
	ID        string     `json:"id"` // Changed from int to string (GraphQL returns string IDs)
	Reactions []Reaction `json:"-"`
}

type Reaction struct {
	Content string `json:"content"`
	User    User   `json:"user"`
}

type User struct {
	Login string `json:"login"`
}

type reactionable interface {
	ItemNumber() int
	SetReactions([]Reaction)
}

func ParseURL(issueURL string) (owner, repo string, number int, issueType string, err error) {
	parsedURL, err := url.Parse(issueURL)
	if err != nil {
		return
	}

	parts := strings.Split(strings.Trim(parsedURL.Path, "/"), "/")
	if len(parts) < 4 {
		err = fmt.Errorf("invalid GitHub URL format")
		return
	}

	if parts[2] == "issues" && len(parts) == 4 {
		issueType = "issue"
	} else if parts[2] == "discussions" && len(parts) == 4 {
		issueType = "discussion"
	} else if parts[2] == "pull" && len(parts) == 4 {
		issueType = "pull"
	} else {
		err = fmt.Errorf("invalid GitHub issue, discussion, or pull request URL format")
		return
	}
	owner = parts[0]
	repo = parts[1]
	issueNumber, err := strconv.Atoi(parts[3])
	if err != nil {
		return
	}

	return owner, repo, issueNumber, issueType, nil
}

func FetchIssue(owner, repo string, issueNumber int, token string, enableReactions bool) (*Issue, error) {
	req := GraphQLRequest{
		Query: graphqlQueryIssue,
		Variables: map[string]interface{}{
			"owner":  owner,
			"name":   repo,
			"number": issueNumber,
		},
	}

	resp, err := executeGraphQL(req, token)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch issue: %w", err)
	}

	var data struct {
		Repository struct {
			Issue struct {
				Title   string `json:"title"`
				Body    string `json:"body"`
				Number  int    `json:"number"`
				URL     string `json:"url"`
				Author  struct {
					Login string `json:"login"`
				} `json:"author"`
				Reactions struct {
					Edges []struct {
						Node struct {
							Content string `json:"content"`
							User    struct {
								Login string `json:"login"`
							} `json:"user"`
						} `json:"node"`
					} `json:"edges"`
				} `json:"reactions"`
			} `json:"issue"`
		} `json:"repository"`
	}

	if err := json.Unmarshal(resp.Data, &data); err != nil {
		return nil, fmt.Errorf("failed to parse issue response: %w", err)
	}

	issue := &Issue{
		Title: data.Repository.Issue.Title,
		Body:  data.Repository.Issue.Body,
		Number: data.Repository.Issue.Number,
		URL:   data.Repository.Issue.URL,
		User:  User{Login: data.Repository.Issue.Author.Login},
	}

	if enableReactions {
		for _, edge := range data.Repository.Issue.Reactions.Edges {
			issue.Reactions = append(issue.Reactions, Reaction{
				Content: edge.Node.Content,
				User:    User{Login: edge.Node.User.Login},
			})
		}
	}

	return issue, nil
}

func FetchPullRequest(owner, repo string, pullNumber int, token string, enableReactions bool) (*PullRequest, error) {
	req := GraphQLRequest{
		Query: graphqlQueryPullRequest,
		Variables: map[string]interface{}{
			"owner":  owner,
			"name":   repo,
			"number": pullNumber,
		},
	}

	resp, err := executeGraphQL(req, token)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch pull request: %w", err)
	}

	var data struct {
		Repository struct {
			PullRequest struct {
				Title   string `json:"title"`
				Body    string `json:"body"`
				Number  int    `json:"number"`
				URL     string `json:"url"`
				Author  struct {
					Login string `json:"login"`
				} `json:"author"`
				Reactions struct {
					Edges []struct {
						Node struct {
							Content string `json:"content"`
							User    struct {
								Login string `json:"login"`
							} `json:"user"`
						} `json:"node"`
					} `json:"edges"`
				} `json:"reactions"`
			} `json:"pullRequest"`
		} `json:"repository"`
	}

	if err := json.Unmarshal(resp.Data, &data); err != nil {
		return nil, fmt.Errorf("failed to parse pull request response: %w", err)
	}

	pr := &PullRequest{
		Title: data.Repository.PullRequest.Title,
		Body:  data.Repository.PullRequest.Body,
		Number: data.Repository.PullRequest.Number,
		URL:   data.Repository.PullRequest.URL,
		User:  User{Login: data.Repository.PullRequest.Author.Login},
	}

	if enableReactions {
		for _, edge := range data.Repository.PullRequest.Reactions.Edges {
			pr.Reactions = append(pr.Reactions, Reaction{
				Content: edge.Node.Content,
				User:    User{Login: edge.Node.User.Login},
			})
		}
	}

	return pr, nil
}

func FetchComments(owner, repo string, issueNumber int, token string, enableReactions bool, enableUserLinks bool) ([]Comment, error) {
	var allComments []Comment
	var after string

	for {
		req := GraphQLRequest{
			Query: graphqlQueryIssueComments,
			Variables: map[string]interface{}{
				"owner":  owner,
				"name":   repo,
				"number": issueNumber,
				"first":  100,
				"after":  after,
			},
		}

		resp, err := executeGraphQL(req, token)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch comments: %w", err)
		}

		var data struct {
			Repository struct {
				Issue struct {
					Comments struct {
						Edges []struct {
							Node struct {
								ID        string `json:"id"`
								Body      string `json:"body"`
								Author    struct {
									Login string `json:"login"`
								} `json:"author"`
								Reactions struct {
									Edges []struct {
										Node struct {
											Content string `json:"content"`
											User    struct {
												Login string `json:"login"`
											} `json:"user"`
										} `json:"node"`
									} `json:"edges"`
								} `json:"reactions"`
							} `json:"node"`
						} `json:"edges"`
						PageInfo PageInfo `json:"pageInfo"`
					} `json:"comments"`
				} `json:"issue"`
			} `json:"repository"`
		}

		if err := json.Unmarshal(resp.Data, &data); err != nil {
			return nil, fmt.Errorf("failed to parse comments response: %w", err)
		}

		// Process comments
		for _, edge := range data.Repository.Issue.Comments.Edges {
			comment := Comment{
				ID:   edge.Node.ID,
				Body: edge.Node.Body,
				User: User{Login: edge.Node.Author.Login},
			}

			if enableReactions {
				for _, rEdge := range edge.Node.Reactions.Edges {
					comment.Reactions = append(comment.Reactions, Reaction{
						Content: rEdge.Node.Content,
						User:    User{Login: rEdge.Node.User.Login},
					})
				}
			}

			allComments = append(allComments, comment)
		}

		// Check if more pages exist
		if !data.Repository.Issue.Comments.PageInfo.HasNextPage {
			break
		}
		after = data.Repository.Issue.Comments.PageInfo.EndCursor
	}

	return allComments, nil
}

func FetchDiscussion(owner, repo string, discussionNumber int, token string) (*Discussion, error) {
	req := GraphQLRequest{
		Query: graphqlQueryDiscussion,
		Variables: map[string]interface{}{
			"owner":  owner,
			"name":   repo,
			"number": discussionNumber,
		},
	}

	resp, err := executeGraphQL(req, token)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch discussion: %w", err)
	}

	var data struct {
		Repository struct {
			Discussion struct {
				Title  string `json:"title"`
				Body   string `json:"body"`
				Number int    `json:"number"`
				URL    string `json:"url"`
				Author struct {
					Login string `json:"login"`
				} `json:"author"`
			} `json:"discussion"`
		} `json:"repository"`
	}

	if err := json.Unmarshal(resp.Data, &data); err != nil {
		return nil, fmt.Errorf("failed to parse discussion response: %w", err)
	}

	return &Discussion{
		Title:  data.Repository.Discussion.Title,
		Body:   data.Repository.Discussion.Body,
		Number: data.Repository.Discussion.Number,
		URL:    data.Repository.Discussion.URL,
		User:   User{Login: data.Repository.Discussion.Author.Login},
	}, nil
}

func FetchDiscussionComments(owner, repo string, discussionNumber int, token string, enableReactions bool) ([]DiscussionComment, error) {
	var allComments []DiscussionComment
	var after string

	for {
		req := GraphQLRequest{
			Query: graphqlQueryDiscussionComments,
			Variables: map[string]interface{}{
				"owner":  owner,
				"name":   repo,
				"number": discussionNumber,
				"first":  100,
				"after":  after,
			},
		}

		resp, err := executeGraphQL(req, token)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch discussion comments: %w", err)
		}

		var data struct {
			Repository struct {
				Discussion struct {
					Comments struct {
						Edges []struct {
							Node struct {
								ID     string `json:"id"`
								Body   string `json:"body"`
								Author struct {
									Login string `json:"login"`
								} `json:"author"`
							} `json:"node"`
						} `json:"edges"`
						PageInfo PageInfo `json:"pageInfo"`
					} `json:"comments"`
				} `json:"discussion"`
			} `json:"repository"`
		}

		if err := json.Unmarshal(resp.Data, &data); err != nil {
			return nil, fmt.Errorf("failed to parse discussion comments response: %w", err)
		}

		// Process comments
		for _, edge := range data.Repository.Discussion.Comments.Edges {
			comment := DiscussionComment{
				ID:   edge.Node.ID,
				Body: edge.Node.Body,
				User: User{Login: edge.Node.Author.Login},
			}
			allComments = append(allComments, comment)
		}

		// Check if more pages exist
		if !data.Repository.Discussion.Comments.PageInfo.HasNextPage {
			break
		}
		after = data.Repository.Discussion.Comments.PageInfo.EndCursor
	}

	return allComments, nil
}
