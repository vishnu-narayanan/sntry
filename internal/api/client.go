package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/vishnu-narayanan/sntry/internal/config"
)

type Client struct {
	cfg        *config.Config
	http       *http.Client
	Org        string
	projectIDs map[string]string // slug -> numeric ID cache
}

func NewClient(cfg *config.Config, org string) *Client {
	o := cfg.Org
	if org != "" {
		o = org
	}
	return &Client{
		cfg: cfg,
		http: &http.Client{
			Timeout: 30 * time.Second,
		},
		Org:        o,
		projectIDs: make(map[string]string),
	}
}

func (c *Client) get(path string, params url.Values) ([]byte, http.Header, error) {
	u := fmt.Sprintf("%s/api/0/%s", c.cfg.URL, path)
	if len(params) > 0 {
		u += "?" + params.Encode()
	}

	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.AuthToken)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	return body, resp.Header, nil
}

// resolveProjectID converts a project slug to its numeric ID.
// If the input is already numeric, it's returned as-is.
func (c *Client) resolveProjectID(slug string) (string, error) {
	if slug == "" {
		return "", nil
	}
	// Already numeric
	if isNumeric(slug) {
		return slug, nil
	}
	// Check cache
	if id, ok := c.projectIDs[slug]; ok {
		return id, nil
	}
	// Fetch from API
	body, _, err := c.get(fmt.Sprintf("projects/%s/%s/", c.Org, slug), nil)
	if err != nil {
		return "", fmt.Errorf("could not resolve project '%s': %w", slug, err)
	}
	var proj struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &proj); err != nil {
		return "", err
	}
	c.projectIDs[slug] = proj.ID
	return proj.ID, nil
}

func isNumeric(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return len(s) > 0
}

// ListIssues returns issues for the org with search/sort/filtering.
func (c *Client) ListIssues(project, query, sort, statsPeriod string, limit int) ([]Issue, error) {
	params := url.Values{}
	if project != "" {
		projectID, err := c.resolveProjectID(project)
		if err != nil {
			return nil, err
		}
		params.Set("project", projectID)
	}
	if query != "" {
		params.Set("query", query)
	}
	if sort != "" {
		params.Set("sort", sort)
	}
	if statsPeriod != "" {
		params.Set("statsPeriod", statsPeriod)
	}
	if limit > 0 {
		params.Set("limit", fmt.Sprintf("%d", limit))
	}
	params.Set("groupStatsPeriod", "auto")

	body, _, err := c.get(fmt.Sprintf("organizations/%s/issues/", c.Org), params)
	if err != nil {
		return nil, err
	}

	var issues []Issue
	if err := json.Unmarshal(body, &issues); err != nil {
		return nil, fmt.Errorf("failed to parse issues: %w", err)
	}
	return issues, nil
}

// GetIssue returns full details for a single issue.
func (c *Client) GetIssue(issueID string) (*IssueDetail, error) {
	body, _, err := c.get(fmt.Sprintf("organizations/%s/issues/%s/", c.Org, issueID), nil)
	if err != nil {
		return nil, err
	}

	var issue IssueDetail
	if err := json.Unmarshal(body, &issue); err != nil {
		return nil, fmt.Errorf("failed to parse issue: %w", err)
	}
	return &issue, nil
}

// GetIssueTags returns tag distribution for an issue.
func (c *Client) GetIssueTags(issueID string) ([]TagInfo, error) {
	body, _, err := c.get(fmt.Sprintf("organizations/%s/issues/%s/tags/", c.Org, issueID), nil)
	if err != nil {
		return nil, err
	}

	var tags []TagInfo
	if err := json.Unmarshal(body, &tags); err != nil {
		return nil, fmt.Errorf("failed to parse tags: %w", err)
	}
	return tags, nil
}

// GetIssueTagValues returns values for a specific tag on an issue.
func (c *Client) GetIssueTagValues(issueID, tagKey string) (*TagDetail, error) {
	body, _, err := c.get(fmt.Sprintf("organizations/%s/issues/%s/tags/%s/", c.Org, issueID, tagKey), nil)
	if err != nil {
		return nil, err
	}

	var tag TagDetail
	if err := json.Unmarshal(body, &tag); err != nil {
		return nil, fmt.Errorf("failed to parse tag: %w", err)
	}
	return &tag, nil
}

// GetLatestEvent returns the latest event for an issue.
func (c *Client) GetLatestEvent(issueID string) (*Event, error) {
	body, _, err := c.get(fmt.Sprintf("organizations/%s/issues/%s/events/latest/", c.Org, issueID), nil)
	if err != nil {
		return nil, err
	}

	var event Event
	if err := json.Unmarshal(body, &event); err != nil {
		return nil, fmt.Errorf("failed to parse event: %w", err)
	}
	return &event, nil
}

// GetEvent returns a specific event by ID.
func (c *Client) GetEvent(projectSlug, eventID string) (*Event, error) {
	body, _, err := c.get(fmt.Sprintf("projects/%s/%s/events/%s/", c.Org, projectSlug, eventID), nil)
	if err != nil {
		return nil, err
	}

	var event Event
	if err := json.Unmarshal(body, &event); err != nil {
		return nil, fmt.Errorf("failed to parse event: %w", err)
	}
	return &event, nil
}

// GetProjectStats returns event count time-series for a project.
func (c *Client) GetProjectStats(projectSlug, stat, resolution string, since, until int64) ([][2]int64, error) {
	params := url.Values{}
	params.Set("stat", stat)
	params.Set("resolution", resolution)
	if since > 0 {
		params.Set("since", fmt.Sprintf("%d", since))
	}
	if until > 0 {
		params.Set("until", fmt.Sprintf("%d", until))
	}

	body, _, err := c.get(fmt.Sprintf("projects/%s/%s/stats/", c.Org, projectSlug), params)
	if err != nil {
		return nil, err
	}

	var stats [][2]int64
	if err := json.Unmarshal(body, &stats); err != nil {
		return nil, fmt.Errorf("failed to parse stats: %w", err)
	}
	return stats, nil
}

// ListIssueEvents returns events for an issue.
func (c *Client) ListIssueEvents(issueID string, limit int) ([]Event, error) {
	params := url.Values{}
	if limit > 0 {
		params.Set("limit", fmt.Sprintf("%d", limit))
	}
	params.Set("full", "true")

	body, _, err := c.get(fmt.Sprintf("organizations/%s/issues/%s/events/", c.Org, issueID), params)
	if err != nil {
		return nil, err
	}

	var events []Event
	if err := json.Unmarshal(body, &events); err != nil {
		return nil, fmt.Errorf("failed to parse events: %w", err)
	}
	return events, nil
}
