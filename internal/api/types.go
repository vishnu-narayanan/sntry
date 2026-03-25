package api

import "encoding/json"

type Issue struct {
	ID        string `json:"id"`
	ShortID   string `json:"shortId"`
	Title     string `json:"title"`
	Culprit   string `json:"culprit"`
	Level     string `json:"level"`
	Status    string `json:"status"`
	Substatus string `json:"substatus"`
	Count     string `json:"count"`
	UserCount int    `json:"userCount"`
	FirstSeen string `json:"firstSeen"`
	LastSeen  string `json:"lastSeen"`
	Permalink string `json:"permalink"`
	Priority  string `json:"priority"`
	Project   struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Slug     string `json:"slug"`
		Platform string `json:"platform"`
	} `json:"project"`
	IsUnhandled bool `json:"isUnhandled"`
	Metadata    struct {
		Type     string `json:"type"`
		Value    string `json:"value"`
		Filename string `json:"filename"`
		Function string `json:"function"`
	} `json:"metadata"`
}

type IssueDetail struct {
	Issue
	NumComments  int              `json:"numComments"`
	AssignedTo   json.RawMessage  `json:"assignedTo"`
	IsBookmarked bool             `json:"isBookmarked"`
	Stats        map[string][][2]float64 `json:"stats"`
	FirstRelease *Release         `json:"firstRelease"`
	LastRelease  *Release         `json:"lastRelease"`
	Activity     []Activity       `json:"activity"`
}

type Release struct {
	Version      string `json:"version"`
	ShortVersion string `json:"shortVersion"`
	DateCreated  string `json:"dateCreated"`
}

type Activity struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
	Date string          `json:"dateCreated"`
	User *struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	} `json:"user"`
}

type TagInfo struct {
	Key          string `json:"key"`
	Name         string `json:"name"`
	UniqueValues int    `json:"uniqueValues"`
	TotalValues  int    `json:"totalValues"`
}

type TagDetail struct {
	Key          string     `json:"key"`
	Name         string     `json:"name"`
	UniqueValues int        `json:"uniqueValues"`
	TotalValues  int        `json:"totalValues"`
	TopValues    []TagValue `json:"topValues"`
}

type TagValue struct {
	Key       string `json:"key"`
	Name      string `json:"name"`
	Value     string `json:"value"`
	Count     int    `json:"count"`
	FirstSeen string `json:"firstSeen"`
	LastSeen  string `json:"lastSeen"`
}

type Event struct {
	EventID     string      `json:"eventID"`
	ID          string      `json:"id"`
	GroupID     string      `json:"groupID"`
	Title       string      `json:"title"`
	Message     string      `json:"message"`
	DateCreated string      `json:"dateCreated"`
	Context     interface{} `json:"context"`
	Tags        []EventTag  `json:"tags"`
	Entries     []Entry     `json:"entries"`
	User        *EventUser  `json:"user"`
}

type EventTag struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type EventUser struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Username string `json:"username"`
	IP       string `json:"ipAddress"`
}

type Entry struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type ExceptionData struct {
	Values []ExceptionValue `json:"values"`
}

type ExceptionValue struct {
	Type       string      `json:"type"`
	Value      string      `json:"value"`
	Stacktrace *Stacktrace `json:"stacktrace"`
	Mechanism  *Mechanism  `json:"mechanism"`
}

type Stacktrace struct {
	Frames []Frame `json:"frames"`
}

type Frame struct {
	Filename    string `json:"filename"`
	AbsPath     string `json:"absPath"`
	Function    string `json:"function"`
	Module      string `json:"module"`
	LineNo      int    `json:"lineNo"`
	ColNo       int    `json:"colNo"`
	InApp       bool   `json:"inApp"`
	Context     []interface{} `json:"context"`
	PreContext  []string `json:"preContext"`
	PostContext []string `json:"postContext"`
}

type Mechanism struct {
	Type    string `json:"type"`
	Handled bool   `json:"handled"`
}

type BreadcrumbData struct {
	Values []Breadcrumb `json:"values"`
}

type Breadcrumb struct {
	Type      string `json:"type"`
	Category  string `json:"category"`
	Message   string `json:"message"`
	Level     string `json:"level"`
	Timestamp string `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
}
