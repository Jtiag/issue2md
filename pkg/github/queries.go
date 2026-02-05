package github

const (
	// graphqlQueryIssue fetches an issue by number with reactions
	graphqlQueryIssue = `
query GetIssue($owner: String!, $name: String!, $number: Int!) {
    repository(owner: $owner, name: $name) {
        issue(number: $number) {
            title
            body
            number
            url
            author { login }
            reactions(first: 100) {
                edges {
                    node {
                        content
                        user { login }
                    }
                }
            }
        }
    }
}`

	// graphqlQueryPullRequest fetches a pull request by number with reactions
	graphqlQueryPullRequest = `
query GetPullRequest($owner: String!, $name: String!, $number: Int!) {
    repository(owner: $owner, name: $name) {
        pullRequest(number: $number) {
            title
            body
            number
            url
            author { login }
            reactions(first: 100) {
                edges {
                    node {
                        content
                        user { login }
                    }
                }
            }
        }
    }
}`

	// graphqlQueryIssueComments fetches comments for an issue with pagination and reactions
	graphqlQueryIssueComments = `
query GetIssueComments($owner: String!, $name: String!, $number: Int!, $first: Int!, $after: String) {
    repository(owner: $owner, name: $name) {
        issue(number: $number) {
            comments(first: $first, after: $after) {
                edges {
                    node {
                        id
                        body
                        author { login }
                        reactions(first: 100) {
                            edges {
                                node {
                                    content
                                    user { login }
                                }
                            }
                        }
                    }
                }
                pageInfo {
                    endCursor
                    hasNextPage
                }
            }
        }
    }
}`

	// graphqlQueryPullRequestComments fetches comments for a pull request with pagination and reactions
	graphqlQueryPullRequestComments = `
query GetPullRequestComments($owner: String!, $name: String!, $number: Int!, $first: Int!, $after: String) {
    repository(owner: $owner, name: $name) {
        pullRequest(number: $number) {
            comments(first: $first, after: $after) {
                edges {
                    node {
                        id
                        body
                        author { login }
                        reactions(first: 100) {
                            edges {
                                node {
                                    content
                                    user { login }
                                }
                            }
                        }
                    }
                }
                pageInfo {
                    endCursor
                    hasNextPage
                }
            }
        }
    }
}`

	// graphqlQueryDiscussion fetches a discussion by number
	graphqlQueryDiscussion = `
query GetDiscussion($owner: String!, $name: String!, $number: Int!) {
    repository(owner: $owner, name: $name) {
        discussion(number: $number) {
            title
            body
            number
            url
            author { login }
        }
    }
}`

	// graphqlQueryDiscussionComments fetches comments for a discussion with pagination
	graphqlQueryDiscussionComments = `
query GetDiscussionComments($owner: String!, $name: String!, $number: Int!, $first: Int!, $after: String) {
    repository(owner: $owner, name: $name) {
        discussion(number: $number) {
            comments(first: $first, after: $after) {
                edges {
                    node {
                        id
                        body
                        author { login }
                    }
                }
                pageInfo {
                    endCursor
                    hasNextPage
                }
            }
        }
    }
}`
)
