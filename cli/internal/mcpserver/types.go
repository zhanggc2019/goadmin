package mcpserver

import (
	"errors"
	"net/url"
	"strconv"
)

type empty struct{}

func (empty) query() (url.Values, error) { return nil, nil }

type pageInput struct {
	Page     int `json:"page,omitempty" jsonschema:"One-based page number (default 1)"`
	PageSize int `json:"page_size,omitempty" jsonschema:"Results per page (default 10, maximum 50)"`
}

func (p pageInput) query() (url.Values, error) {
	if p.Page == 0 {
		p.Page = 1
	}
	if p.PageSize == 0 {
		p.PageSize = 10
	}
	if p.Page < 1 || p.Page > 1000000 || p.PageSize < 1 || p.PageSize > 50 {
		return nil, errors.New("page must be 1–1000000 and page_size must be 1–50")
	}
	return url.Values{"page": {strconv.Itoa(p.Page)}, "page_size": {strconv.Itoa(p.PageSize)}}, nil
}

type activityInput struct {
	pageInput
	Audit  *bool  `json:"audit,omitempty" jsonschema:"True for audit events only, false for ordinary operations, omit for both"`
	Result string `json:"result,omitempty" jsonschema:"Optional filter: success, failed or denied"`
}

func (p activityInput) query() (url.Values, error) {
	q, err := p.pageInput.query()
	if err != nil {
		return nil, err
	}
	if p.Audit != nil {
		q.Set("audit", strconv.FormatBool(*p.Audit))
	}
	switch p.Result {
	case "":
	case "success", "failed", "denied":
		q.Set("result", p.Result)
	default:
		return nil, errors.New("invalid result")
	}
	return q, nil
}

type loginInput struct {
	pageInput
	Status string `json:"status,omitempty" jsonschema:"Optional filter: success or failed"`
}

func (p loginInput) query() (url.Values, error) {
	q, err := p.pageInput.query()
	if err != nil {
		return nil, err
	}
	switch p.Status {
	case "":
	case "success", "failed":
		q.Set("status", p.Status)
	default:
		return nil, errors.New("invalid status")
	}
	return q, nil
}

type page[T any] struct {
	List     []T `json:"list"`
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int `json:"total"`
}
type account struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Status   string `json:"status"`
}
type role struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}
type activity struct {
	ID         string `json:"id"`
	ActorID    string `json:"actor_id"`
	TargetID   string `json:"target_id"`
	Method     string `json:"method"`
	Route      string `json:"route"`
	Source     string `json:"source"`
	Status     int    `json:"status"`
	Audit      bool   `json:"audit"`
	OccurredAt string `json:"occurred_at"`
}
type day struct {
	Day     string `json:"day"`
	Total   int    `json:"total"`
	Audited int    `json:"audited"`
	Failed  int    `json:"failed"`
	Denied  int    `json:"denied"`
}
type login struct {
	ID        string `json:"id"`
	Source    string `json:"source"`
	Status    string `json:"status"`
	LoginTime string `json:"login_time"`
}
