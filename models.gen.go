// Code generated from openapi/company-v3.json; DO NOT EDIT.

// Every shape the Company API answers with or accepts.
//
// A field the document marks optional is a pointer in an answer and an Opt in a request: a
// relation is absent from an answer unless `include` asked for it, and a field left out of a
// write keeps whatever is stored where a null one clears it.

package clockster

import (
	"io"
)

// MeResponse is part of what GET /company/v3/me answers.
type MeResponse struct {
	Data Company `json:"data"`
}

// Company is a shape the API names: every operation that answers one shares this type.
type Company struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

// AttendanceListParams is the query of GET /company/v3/attendance.
type AttendanceListParams struct {
	// Start of the window, inclusive (YYYY-MM-DD).
	DateFrom string `json:"date_from"`

	// End of the window, inclusive (YYYY-MM-DD).
	DateTo string `json:"date_to"`

	// How many rows one page holds. Defaults to 50.
	PerPage Opt[int64] `json:"per_page,omitzero"`

	// The `meta.next_cursor` of the previous page. Omit it for the first. A cursor is bound to the
	// filters it was issued under — change them and start again.
	Cursor Opt[string] `json:"cursor,omitzero"`

	// Only rows belonging to these people, by id.
	Users []int64 `json:"users,omitzero"`

	// Only these locations, by id.
	Locations []int64 `json:"locations,omitzero"`

	// Only rows in these states.
	// One of "out", "in", "break".
	Statuses []string `json:"statuses,omitzero"`

	// Only marks recorded this way — a device, the mobile app, or a person entering them by hand.
	// One of "device", "mobile", "frontend", "api", "system".
	Sources []string `json:"sources,omitzero"`

	// Only marks written at or after this instant (ISO 8601), whatever day they are for; `created_at`
	// says when each reached us, null on marks written before it was recorded. A mark's time and
	// direction never change, but a device sending one again can rewrite its location and zone
	// without changing `created_at`. A deleted mark is no longer listed, so polling cannot see a
	// deletion: read the window again without `updated_since` and drop the ids it no longer lists.
	UpdatedSince Opt[string] `json:"updated_since,omitzero"`

	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	// One of "user", "location", "attachments".
	Include []string `json:"include,omitzero"`
}

// AttendanceListResponse is part of what GET /company/v3/attendance answers.
type AttendanceListResponse struct {
	Data  []AttendanceRecord `json:"data"`
	Links PageLinks          `json:"links"`
	Meta  PageMeta           `json:"meta"`
}

// AttendanceRecord is a shape the API names: every operation that answers one shares this type.
type AttendanceRecord struct {
	ID          int64          `json:"id"`
	UserID      int64          `json:"user_id"`
	LocationID  *int64         `json:"location_id"`
	Datetime    string         `json:"datetime"`
	Status      string         `json:"status"`
	Source      string         `json:"source"`
	Latitude    *float64       `json:"latitude"`
	Longitude   *float64       `json:"longitude"`
	Address     *string        `json:"address"`
	Comment     *string        `json:"comment"`
	CreatedAt   *string        `json:"created_at"`
	User        *EmployeeShort `json:"user"`
	Location    *Location      `json:"location"`
	Attachments []Attachment   `json:"attachments"`
}

// EmployeeShort is a shape the API names: every operation that answers one shares this type.
type EmployeeShort struct {
	ID         int64   `json:"id"`
	ExternalID *string `json:"external_id"`
	Code       *string `json:"code"`
	FirstName  string  `json:"first_name"`
	MiddleName *string `json:"middle_name"`
	LastName   *string `json:"last_name"`
}

// Location is a shape the API names: every operation that answers one shares this type.
type Location struct {
	ID          int64           `json:"id"`
	ExternalID  *string         `json:"external_id"`
	Code        *string         `json:"code"`
	Title       string          `json:"title"`
	Description *string         `json:"description"`
	Latitude    *float64        `json:"latitude"`
	Longitude   *float64        `json:"longitude"`
	Radius      int64           `json:"radius"`
	CreatedAt   *string         `json:"created_at"`
	UpdatedAt   *string         `json:"updated_at"`
	Managers    []EmployeeShort `json:"managers"`
}

// Attachment is a shape the API names: every operation that answers one shares this type.
type Attachment struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Format      string  `json:"format"`
	URL         string  `json:"url"`
	CreatedAt   string  `json:"created_at"`
}

// PageLinks is a shape the API names: every operation that answers one shares this type.
type PageLinks struct {
	First any     `json:"first"`
	Last  any     `json:"last"`
	Prev  *string `json:"prev"`
	Next  *string `json:"next"`
}

// PageMeta is a shape the API names: every operation that answers one shares this type.
type PageMeta struct {
	Path       *string `json:"path"`
	PerPage    int64   `json:"per_page"`
	NextCursor *string `json:"next_cursor"`
	PrevCursor *string `json:"prev_cursor"`
}

// AttendanceRecordBody is part of what POST /company/v3/attendance takes.
type AttendanceRecordBody struct {
	// The marks to record, up to 100 a call.
	Attendance []AttendanceRecordAttendanceItem `json:"attendance"`
}

// AttendanceRecordAttendanceItem is part of what POST /company/v3/attendance takes.
type AttendanceRecordAttendanceItem struct {
	// The employee this belongs to, by the id this API issued.
	UserID int64 `json:"user_id"`

	// Where the mark was made, by id.
	LocationID Opt[int64] `json:"location_id,omitzero"`

	// The shift this mark belongs to, by id, where you know which one it is.
	ShiftID Opt[int64] `json:"shift_id,omitzero"`

	// What the mark is: coming in, going out, or going on a break.
	// One of "out", "in", "break".
	Status string `json:"status"`

	// When it happened, as `2026-08-01T09:00:00+05:00`. The offset is part of it rather than
	// optional. Not in the future, and at most 24 hours late.
	Datetime string `json:"datetime"`

	// A note carried alongside, for people to read.
	Comment Opt[string] `json:"comment,omitzero"`
}

// AttendanceRecordResponse is part of what POST /company/v3/attendance answers.
type AttendanceRecordResponse struct {
	Data []AttendanceOutcome `json:"data"`
}

// AttendanceOutcome is a shape the API names: every operation that answers one shares this type.
type AttendanceOutcome struct {
	UserID   int64  `json:"user_id"`
	Datetime string `json:"datetime"`
	Status   string `json:"status"`
	ID       int64  `json:"id"`
	Result   string `json:"result"`
}

// ChecklistsCreateBody is part of what POST /company/v3/checklists takes.
type ChecklistsCreateBody struct {
	// The checklists to create, up to 100 a call and 2,000 items across them.
	Checklists []ChecklistsCreateChecklist `json:"checklists"`
}

// ChecklistsCreateChecklist is part of what POST /company/v3/checklists takes.
type ChecklistsCreateChecklist struct {
	// Your own key for this checklist. A key already on file answers `exists` and nothing is applied.
	ExternalID string `json:"external_id"`

	// The name this is shown under.
	Title string `json:"title"`

	// Free text about this row, for people rather than for your code.
	Description Opt[string] `json:"description,omitzero"`

	// On a checklist, `default` or `audit`. On an item, the answer it takes: `checkbox` or `boolean`
	// a boolean, `option` one of `bad`, `normal` or `good`, `number` an integer, `comment` free text.
	// One of "default", "audit".
	Type string `json:"type"`

	// One of "low", "normal", "high".
	Priority string `json:"priority"`

	// The UTC offset the clock times beside it are read in — `Z`, or `+05:00`. An offset rather than
	// a zone name, so the day is fixed to a moment rather than to a rule that may be changed later.
	Timezone string `json:"timezone"`

	// The day it opens, `YYYY-MM-DD`: today in `timezone` for a new key.
	DateStart string `json:"date_start"`

	// The last day it may be filled in, `YYYY-MM-DD`: on or after `date_start`, at most 30 days past
	// it.
	DateEnd string `json:"date_end"`

	// When in the day it starts, as a clock time `HH:MM:SS`.
	TimeStart Opt[string] `json:"time_start,omitzero"`

	// When in the day it ends, as a clock time `HH:MM:SS`.
	TimeEnd Opt[string] `json:"time_end,omitzero"`

	// When today the "new checklist" push goes out, `HH:MM:SS` in `timezone`.
	TimeNotify Opt[string] `json:"time_notify,omitzero"`
	ReqApprove Opt[bool]   `json:"req_approve,omitzero"`
	ReqNotify  Opt[bool]   `json:"req_notify,omitzero"`
	Geofence   Opt[bool]   `json:"geofence,omitzero"`
	Gallery    Opt[bool]   `json:"gallery,omitzero"`

	// Keeps the status when the time runs out: an untouched checklist stays `created` rather than
	// turning `pastdue`, and a started one stays `started` rather than being handed in by itself.
	IsKeepStatus Opt[bool] `json:"is_keep_status,omitzero"`

	// The pass mark for `score_percent`. A handed-in checklist below `min_score`, or with any item
	// left unticked, is `incompleted`; an open required item refuses the hand-in. With `req_approve`
	// it goes to `pending`, and the same rule settles it once approved.
	MinScore Opt[int64] `json:"min_score,omitzero"`

	// Who it is filed under, by id; the author can fill it in too. Without it the checklist has no
	// author, and the checklists report names the calling key instead.
	AuthorID Opt[int64] `json:"author_id,omitzero"`

	// Aimed at people at these locations, by id. Left out or empty: every location. Your company's
	// own locations only: one shared from a parent company, which `GET /company/v3/locations` also
	// lists, is a `422`.
	Locations []int64 `json:"locations,omitzero"`

	// Aimed at people in these departments, by id. Left out or empty: every department.
	Departments []int64 `json:"departments,omitzero"`

	// Aimed at people in these positions, by id. Left out or empty: every position.
	Positions []int64 `json:"positions,omitzero"`

	// Aimed at people in these user filters, by id. Left out or empty: every user filter. It narrows
	// who sees the checklist but lets nobody fill it in.
	UserFilters []int64 `json:"user_filters,omitzero"`

	// People the checklist is assigned to by name, by id, on top of the audience.
	Users []int64 `json:"users,omitzero"`

	// Who approves or is notified, by id. Required with `req_approve` or `req_notify`.
	Managers []int64 `json:"managers,omitzero"`

	// The questions, in the order given.
	Items []ChecklistsCreateChecklistItem `json:"items"`
}

// ChecklistsCreateChecklistItem is part of what POST /company/v3/checklists takes.
type ChecklistsCreateChecklistItem struct {
	// The heading the item sits under. Items naming the same section share it; an item without one
	// sits under an unnamed one.
	Section Opt[string] `json:"section,omitzero"`

	// The name this is shown under.
	Title string `json:"title"`

	// On a checklist, `default` or `audit`. On an item, the answer it takes: `checkbox` or `boolean`
	// a boolean, `option` one of `bad`, `normal` or `good`, `number` an integer, `comment` free text.
	// One of "checkbox", "boolean", "option", "number", "comment".
	Type       string `json:"type"`
	IsRequired bool   `json:"is_required"`
	Photos     int64  `json:"photos"`
	Geofence   bool   `json:"geofence"`

	// When in the day it starts, as a clock time `HH:MM:SS`.
	TimeStart Opt[string] `json:"time_start,omitzero"`

	// When in the day it ends, as a clock time `HH:MM:SS`.
	TimeEnd Opt[string] `json:"time_end,omitzero"`

	// What the item weighs in `score_percent`.
	Score     Opt[int64] `json:"score,omitzero"`
	MinNumber Opt[int64] `json:"min_number,omitzero"`
	MaxNumber Opt[int64] `json:"max_number,omitzero"`
}

// ChecklistsCreateResponse is part of what POST /company/v3/checklists answers.
type ChecklistsCreateResponse struct {
	Data []UpsertOutcome `json:"data"`
}

// UpsertOutcome is a shape the API names: every operation that answers one shares this type.
type UpsertOutcome struct {
	ExternalID *string `json:"external_id"`
	ID         int64   `json:"id"`
	Result     string  `json:"result"`
}

// ChecklistsDeleteResponse is part of what DELETE /company/v3/checklists/{id} answers.
type ChecklistsDeleteResponse struct {
	Data DeleteOutcome `json:"data"`
}

// DeleteOutcome is a shape the API names: every operation that answers one shares this type.
type DeleteOutcome struct {
	ID     int64  `json:"id"`
	Result string `json:"result"`
}

// ChecklistsGetParams is the query of GET /company/v3/checklists/{id}.
type ChecklistsGetParams struct {
	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	// One of "items", "managers", "users", "issues", "comments", "attachments", "author".
	Include []string `json:"include,omitzero"`
}

// ChecklistsGetResponse is part of what GET /company/v3/checklists/{id} answers.
type ChecklistsGetResponse struct {
	Data Checklist `json:"data"`
}

// Checklist is a shape the API names: every operation that answers one shares this type.
type Checklist struct {
	ID           int64              `json:"id"`
	ExternalID   *string            `json:"external_id"`
	Title        string             `json:"title"`
	Description  *string            `json:"description"`
	Type         string             `json:"type"`
	Status       string             `json:"status"`
	Priority     string             `json:"priority"`
	MinScore     *int64             `json:"min_score"`
	ScorePercent int64              `json:"score_percent"`
	TemplateID   *int64             `json:"template_id"`
	AuthorID     *int64             `json:"author_id"`
	Locations    []int64            `json:"locations"`
	Departments  []int64            `json:"departments"`
	Positions    []int64            `json:"positions"`
	UserFilters  []int64            `json:"user_filters"`
	DateStart    *string            `json:"date_start"`
	DateEnd      *string            `json:"date_end"`
	TimeStart    *string            `json:"time_start"`
	TimeEnd      *string            `json:"time_end"`
	Timezone     *string            `json:"timezone"`
	TimeNotify   *string            `json:"time_notify"`
	ReqApprove   bool               `json:"req_approve"`
	ReqNotify    bool               `json:"req_notify"`
	Geofence     bool               `json:"geofence"`
	Gallery      bool               `json:"gallery"`
	IsKeepStatus bool               `json:"is_keep_status"`
	TimeWorked   int64              `json:"time_worked"`
	StartedAt    *string            `json:"started_at"`
	CompletedAt  *string            `json:"completed_at"`
	CreatedAt    string             `json:"created_at"`
	UpdatedAt    string             `json:"updated_at"`
	Items        []ChecklistItem    `json:"items"`
	Managers     []ChecklistManager `json:"managers"`
	Users        []EmployeeShort    `json:"users"`
	Issues       []ChecklistIssue   `json:"issues"`
	Comments     []ChecklistComment `json:"comments"`
	Attachments  []Attachment       `json:"attachments"`
	Author       *EmployeeShort     `json:"author"`
}

// ChecklistItem is a shape the API names: every operation that answers one shares this type.
type ChecklistItem struct {
	ID         int64   `json:"id"`
	Section    *string `json:"section"`
	Title      string  `json:"title"`
	Type       string  `json:"type"`
	IsRequired bool    `json:"is_required"`
	Photos     int64   `json:"photos"`
	Geofence   bool    `json:"geofence"`
	TimeStart  *string `json:"time_start"`
	TimeEnd    *string `json:"time_end"`
	MinNumber  *int64  `json:"min_number"`
	MaxNumber  *int64  `json:"max_number"`

	// One of boolean, integer, string.
	Value       any            `json:"value"`
	Note        *string        `json:"note"`
	Score       int64          `json:"score"`
	IsCompleted bool           `json:"is_completed"`
	CompletedAt *string        `json:"completed_at"`
	User        *EmployeeShort `json:"user"`
	Latitude    *float64       `json:"latitude"`
	Longitude   *float64       `json:"longitude"`
	HasIssue    bool           `json:"has_issue"`
	Issue       *string        `json:"issue"`
	Attachments []Attachment   `json:"attachments"`
}

// ChecklistManager is a shape the API names: every operation that answers one shares this type.
type ChecklistManager struct {
	ID         int64   `json:"id"`
	ExternalID *string `json:"external_id"`
	Code       *string `json:"code"`
	FirstName  string  `json:"first_name"`
	MiddleName *string `json:"middle_name"`
	LastName   *string `json:"last_name"`
	Status     string  `json:"status"`
	UpdatedAt  string  `json:"updated_at"`
}

// ChecklistIssue is a shape the API names: every operation that answers one shares this type.
type ChecklistIssue struct {
	ID           int64   `json:"id"`
	ItemID       int64   `json:"item_id"`
	Stage        string  `json:"stage"`
	Severity     string  `json:"severity"`
	Description  *string `json:"description"`
	ReporterID   *int64  `json:"reporter_id"`
	AssigneeID   *int64  `json:"assignee_id"`
	DueDate      *string `json:"due_date"`
	ResolvedNote *string `json:"resolved_note"`
	ResolvedAt   *string `json:"resolved_at"`
	ResolvedBy   *int64  `json:"resolved_by"`
	VerifiedAt   *string `json:"verified_at"`
	VerifiedBy   *int64  `json:"verified_by"`
	CreatedAt    string  `json:"created_at"`
}

// ChecklistComment is a shape the API names: every operation that answers one shares this type.
type ChecklistComment struct {
	ID        int64          `json:"id"`
	ParentID  *int64         `json:"parent_id"`
	User      *EmployeeShort `json:"user"`
	Text      string         `json:"text"`
	CreatedAt string         `json:"created_at"`
}

// ChecklistsListParams is the query of GET /company/v3/checklists.
type ChecklistsListParams struct {
	// How many rows one page holds. Defaults to 50.
	PerPage Opt[int64] `json:"per_page,omitzero"`

	// The `meta.next_cursor` of the previous page. Omit it for the first. A cursor is bound to the
	// filters it was issued under — change them and start again.
	Cursor Opt[string] `json:"cursor,omitzero"`

	// Only rows carrying these keys of yours: write with your key, read back with it.
	ExternalIDs []string `json:"external_ids,omitzero"`

	// Only rows in these states.
	// One of "created", "started", "completed", "incompleted", "pastdue", "pending".
	Statuses []string `json:"statuses,omitzero"`

	// Only rows of these types.
	// One of "default", "audit".
	Types []string `json:"types,omitzero"`

	// Only rows issued from these templates, by id.
	Templates []int64 `json:"templates,omitzero"`

	// Only checklists aimed at one of these locations, by id. Your company's own locations only: one
	// shared from a parent company, which `GET /company/v3/locations` also lists, is a `422`.
	Locations []int64 `json:"locations,omitzero"`

	// Starting on or after this date (YYYY-MM-DD).
	StartFrom Opt[string] `json:"start_from,omitzero"`

	// Starting on or before this date (YYYY-MM-DD).
	StartTo Opt[string] `json:"start_to,omitzero"`

	// Only rows changed at or after this instant (ISO 8601). The cheap way to sync: ask for what
	// moved, not for everything.
	UpdatedSince Opt[string] `json:"updated_since,omitzero"`

	// Free text over the title.
	Search Opt[string] `json:"search,omitzero"`

	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	// One of "items", "managers", "users", "issues", "comments", "attachments", "author".
	Include []string `json:"include,omitzero"`
}

// ChecklistsListResponse is part of what GET /company/v3/checklists answers.
type ChecklistsListResponse struct {
	Data []Checklist `json:"data"`
	Meta PageMeta    `json:"meta"`
}

// DepartmentsDeleteResponse is part of what DELETE /company/v3/departments/{id} answers.
type DepartmentsDeleteResponse struct {
	Data DeleteOutcome `json:"data"`
}

// DepartmentsGetParams is the query of GET /company/v3/departments/{id}.
type DepartmentsGetParams struct {
	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	// One of "managers".
	Include []string `json:"include,omitzero"`
}

// DepartmentsGetResponse is part of what GET /company/v3/departments/{id} answers.
type DepartmentsGetResponse struct {
	Data Department `json:"data"`
}

// Department is a shape the API names: every operation that answers one shares this type.
type Department struct {
	ID          int64           `json:"id"`
	ExternalID  *string         `json:"external_id"`
	Title       string          `json:"title"`
	Description *string         `json:"description"`
	CreatedAt   *string         `json:"created_at"`
	UpdatedAt   *string         `json:"updated_at"`
	Managers    []EmployeeShort `json:"managers"`
}

// DepartmentsListParams is the query of GET /company/v3/departments.
type DepartmentsListParams struct {
	// How many rows one page holds. Defaults to 50.
	PerPage Opt[int64] `json:"per_page,omitzero"`

	// The `meta.next_cursor` of the previous page. Omit it for the first. A cursor is bound to the
	// filters it was issued under — change them and start again.
	Cursor Opt[string] `json:"cursor,omitzero"`

	// Free text over the names the section lists.
	Search Opt[string] `json:"search,omitzero"`

	// Only rows changed at or after this instant (ISO 8601). The cheap way to sync: ask for what
	// moved, not for everything.
	UpdatedSince Opt[string] `json:"updated_since,omitzero"`

	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	// One of "managers".
	Include []string `json:"include,omitzero"`
}

// DepartmentsListResponse is part of what GET /company/v3/departments answers.
type DepartmentsListResponse struct {
	Data  []Department `json:"data"`
	Links PageLinks    `json:"links"`
	Meta  PageMeta     `json:"meta"`
}

// DepartmentsUpsertBody is part of what POST /company/v3/departments/upsert takes.
type DepartmentsUpsertBody struct {
	// The rows to write. Each carries your own `external_id`, and a row already stored under that key
	// is updated rather than added.
	Items []DepartmentsUpsertItem `json:"items"`
}

// DepartmentsUpsertItem is part of what POST /company/v3/departments/upsert takes.
type DepartmentsUpsertItem struct {
	// Your own key for this row. Send it on every write and the next one updates rather than
	// duplicates.
	ExternalID string `json:"external_id"`

	// The name this is shown under.
	Title string `json:"title"`

	// Free text about this row, for people rather than for your code.
	Description Opt[string] `json:"description,omitzero"`
}

// DepartmentsUpsertResponse is part of what POST /company/v3/departments/upsert answers.
type DepartmentsUpsertResponse struct {
	Data []UpsertOutcome `json:"data"`
}

// DocumentsDeleteResponse is part of what DELETE /company/v3/documents/{id} answers.
type DocumentsDeleteResponse struct {
	Data DeleteOutcome `json:"data"`
}

// DocumentsGetParams is the query of GET /company/v3/documents/{id}.
type DocumentsGetParams struct {
	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	// One of "attachments", "signers", "labor_contract".
	Include []string `json:"include,omitzero"`
}

// DocumentsGetResponse is part of what GET /company/v3/documents/{id} answers.
type DocumentsGetResponse struct {
	Data Document `json:"data"`
}

// Document is a shape the API names: every operation that answers one shares this type.
type Document struct {
	ID               int64             `json:"id"`
	ExternalID       *string           `json:"external_id"`
	UserID           *int64            `json:"user_id"`
	AuthorID         *int64            `json:"author_id"`
	Party            string            `json:"party"`
	Type             string            `json:"type"`
	Name             *string           `json:"name"`
	ContractNumber   *string           `json:"contract_number"`
	EmploymentType   *string           `json:"employment_type"`
	StartDate        *string           `json:"start_date"`
	EndDate          *string           `json:"end_date"`
	ExpirationDate   *string           `json:"expiration_date"`
	ParentDocumentID *int64            `json:"parent_document_id"`
	Signature        DocumentSignature `json:"signature"`
	RevokedAt        *string           `json:"revoked_at"`
	CreatedAt        string            `json:"created_at"`
	UpdatedAt        *string           `json:"updated_at"`
	Attachments      []Attachment      `json:"attachments"`
	Signers          []DocumentSigner  `json:"signers"`
	LaborContract    *LaborContract    `json:"labor_contract"`
}

// DocumentSignature is a shape the API names: every operation that answers one shares this type.
type DocumentSignature struct {
	State       string  `json:"state"`
	CompletedAt *string `json:"completed_at"`
}

// DocumentSigner is a shape the API names: every operation that answers one shares this type.
type DocumentSigner struct {
	Type      string  `json:"type"`
	Status    string  `json:"status"`
	SignedAt  *string `json:"signed_at"`
	SignedVia *string `json:"signed_via"`
	PartyID   int64   `json:"party_id"`
	PartyType string  `json:"party_type"`
}

// LaborContract is a shape the API names: every operation that answers one shares this type.
type LaborContract struct {
	ID                 int64   `json:"id"`
	ExternalContractID string  `json:"external_contract_id"`
	IIN                string  `json:"iin"`
	ContractNumber     *string `json:"contract_number"`
	ContractDate       *string `json:"contract_date"`
	BeginDate          *string `json:"begin_date"`
	EndDate            *string `json:"end_date"`
	TerminationDate    *string `json:"termination_date"`
	EstablishedPost    *string `json:"established_post"`
	HasContractFile    bool    `json:"has_contract_file"`
}

// DocumentsListParams is the query of GET /company/v3/documents.
type DocumentsListParams struct {
	// How many rows one page holds. Defaults to 50.
	PerPage Opt[int64] `json:"per_page,omitzero"`

	// The `meta.next_cursor` of the previous page. Omit it for the first. A cursor is bound to the
	// filters it was issued under — change them and start again.
	Cursor Opt[string] `json:"cursor,omitzero"`

	// Whose side of the document to read.
	// One of "employee", "counterparty".
	Party Opt[string] `json:"party,omitzero"`

	// Only rows carrying these keys of yours. The other half of an upsert: write with your key, read
	// back with it.
	ExternalIDs []string `json:"external_ids,omitzero"`

	// Only rows belonging to these people, by id.
	Users []int64 `json:"users,omitzero"`

	// Only these locations, by id.
	Locations []int64 `json:"locations,omitzero"`

	// Only these departments, by id.
	Departments []int64 `json:"departments,omitzero"`

	// Only these positions, by id.
	Positions []int64 `json:"positions,omitzero"`

	// Only these user filters, by id.
	UserFilters []int64 `json:"user_filters,omitzero"`

	// Only rows of these types.
	// One of "passport", "cv", "diploma", "medical", "photo", "other", "medical_book",
	// "employment_agreement", "termination_of_employment_agreement", "equipment_agreement",
	// "application", "order", "supplementary_agreement", "job_description", "nda",
	// "non_compete_agreement", "data_processing_agreement", "act_of_service_acceptance",
	// "health_and_safety_briefing", "shift_schedule", "letter", "vacation_schedule", "contract",
	// "agreement", "goods_release_note", "reconciliation_act", "return_to_supplier",
	// "asset_transfer_act", "driver_license", "birth_certificate", "marriage_certificate",
	// "divorce_certificate", "change_fio_certificate", "srts", "vaccination", "social_id",
	// "disability_certificate", "large_family_certificate", "asp_certificate", "tech_passport",
	// "pension", "rk_passport", "student_card", "vnzh", "pcr_certificate", "lbg_card",
	// "insurance_policy", "hunter", "oralman", "attorney".
	Types []string `json:"types,omitzero"`

	// Only documents covering these employment terms.
	// One of "full_time", "part_time", "irregular_hours", "contract_1", "contract_2",
	// "apprenticeship", "traineeship", "piece_rate", "probation", "outstaffing".
	EmploymentTypes []string `json:"employment_types,omitzero"`

	// Free text over the names the section lists.
	Search Opt[string] `json:"search,omitzero"`

	// Only rows changed at or after this instant (ISO 8601). The cheap way to sync: ask for what
	// moved, not for everything.
	UpdatedSince Opt[string] `json:"updated_since,omitzero"`

	// Expiring after this date (YYYY-MM-DD) — how you find what is about to lapse.
	ExpiresAfter Opt[string] `json:"expires_after,omitzero"`

	// Expiring before this date (YYYY-MM-DD).
	ExpiresBefore Opt[string] `json:"expires_before,omitzero"`

	// In force at or after this date (YYYY-MM-DD).
	EffectiveFrom Opt[string] `json:"effective_from,omitzero"`

	// In force at or before this date (YYYY-MM-DD).
	EffectiveTo Opt[string] `json:"effective_to,omitzero"`

	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	// One of "attachments", "signers", "labor_contract".
	Include []string `json:"include,omitzero"`
}

// DocumentsListResponse is part of what GET /company/v3/documents answers.
type DocumentsListResponse struct {
	Data  []Document `json:"data"`
	Links PageLinks  `json:"links"`
	Meta  PageMeta   `json:"meta"`
}

// DocumentsUpsertBody is part of what POST /company/v3/documents/upsert takes.
type DocumentsUpsertBody struct {
	// The documents to write, up to 100 a call.
	Documents []DocumentsUpsertDocument `json:"documents"`
}

// DocumentsUpsertDocument is part of what POST /company/v3/documents/upsert takes.
type DocumentsUpsertDocument struct {
	// Your own key for this row. Send it on every write and the next one updates rather than
	// duplicates.
	ExternalID string `json:"external_id"`

	// Which kind of document this is.
	// One of "passport", "cv", "diploma", "medical", "photo", "other", "medical_book",
	// "employment_agreement", "termination_of_employment_agreement", "equipment_agreement",
	// "application", "order", "supplementary_agreement", "job_description", "nda",
	// "non_compete_agreement", "data_processing_agreement", "act_of_service_acceptance",
	// "health_and_safety_briefing", "shift_schedule", "letter", "vacation_schedule", "contract",
	// "agreement", "goods_release_note", "reconciliation_act", "return_to_supplier",
	// "asset_transfer_act", "driver_license", "birth_certificate", "marriage_certificate",
	// "divorce_certificate", "change_fio_certificate", "srts", "vaccination", "social_id",
	// "disability_certificate", "large_family_certificate", "asp_certificate", "tech_passport",
	// "pension", "rk_passport", "student_card", "vnzh", "pcr_certificate", "lbg_card",
	// "insurance_policy", "hunter", "oralman", "attorney".
	Type string `json:"type"`

	// The employee this belongs to, by the id this API issued.
	UserID int64 `json:"user_id"`

	// What to call this document.
	Name Opt[string] `json:"name,omitzero"`

	// The number written on the contract.
	ContractNumber Opt[string] `json:"contract_number,omitzero"`

	// The terms the contract is on.
	// One of "full_time", "part_time", "irregular_hours", "contract_1", "contract_2",
	// "apprenticeship", "traineeship", "piece_rate", "probation", "outstaffing".
	EmploymentType Opt[string] `json:"employment_type,omitzero"`

	// The day it begins, `YYYY-MM-DD`.
	StartDate Opt[string] `json:"start_date,omitzero"`

	// The day it ends, `YYYY-MM-DD`.
	EndDate Opt[string] `json:"end_date,omitzero"`

	// The day it stops being valid, `YYYY-MM-DD`.
	ExpirationDate Opt[string] `json:"expiration_date,omitzero"`

	// The document this one hangs under, by your key for that one.
	ParentExternalID Opt[string] `json:"parent_external_id,omitzero"`

	// The stored file this points at, from `POST /files`. Upload the bytes first and name the id it
	// answered with.
	FileID Opt[int64] `json:"file_id,omitzero"`
}

// DocumentsUpsertResponse is part of what POST /company/v3/documents/upsert answers.
type DocumentsUpsertResponse struct {
	Data []UpsertOutcome `json:"data"`
}

// FilesUploadForm is what POST /company/v3/files takes. It carries bytes rather than JSON,
// which is what makes this the one operation sent as multipart.
type FilesUploadForm struct {
	// File is the bytes to store, read to the end before the request is sent.
	File io.Reader

	// Filename is the name the bytes travel under. Empty is sent as "upload".
	Filename string

	// What to call this document.
	Name Opt[string] `json:"name,omitzero"`
}

// FilesUploadResponse is part of what POST /company/v3/files answers.
type FilesUploadResponse struct {
	Data UploadedFile `json:"data"`
}

// UploadedFile is a shape the API names: every operation that answers one shares this type.
type UploadedFile struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Format    string `json:"format"`
	URL       string `json:"url"`
	CreatedAt string `json:"created_at"`
}

// LocationsDeleteResponse is part of what DELETE /company/v3/locations/{id} answers.
type LocationsDeleteResponse struct {
	Data DeleteOutcome `json:"data"`
}

// LocationsGetParams is the query of GET /company/v3/locations/{id}.
type LocationsGetParams struct {
	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	// One of "managers".
	Include []string `json:"include,omitzero"`
}

// LocationsGetResponse is part of what GET /company/v3/locations/{id} answers.
type LocationsGetResponse struct {
	Data Location `json:"data"`
}

// LocationsListParams is the query of GET /company/v3/locations.
type LocationsListParams struct {
	// How many rows one page holds. Defaults to 50.
	PerPage Opt[int64] `json:"per_page,omitzero"`

	// The `meta.next_cursor` of the previous page. Omit it for the first. A cursor is bound to the
	// filters it was issued under — change them and start again.
	Cursor Opt[string] `json:"cursor,omitzero"`

	// Free text over the names the section lists.
	Search Opt[string] `json:"search,omitzero"`

	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	// One of "managers".
	Include []string `json:"include,omitzero"`

	// Only these employee codes.
	Codes []string `json:"codes,omitzero"`

	// Only rows changed at or after this instant (ISO 8601). The cheap way to sync: ask for what
	// moved, not for everything.
	UpdatedSince Opt[string] `json:"updated_since,omitzero"`
}

// LocationsListResponse is part of what GET /company/v3/locations answers.
type LocationsListResponse struct {
	Data  []Location `json:"data"`
	Links PageLinks  `json:"links"`
	Meta  PageMeta   `json:"meta"`
}

// LocationsUpsertBody is part of what POST /company/v3/locations/upsert takes.
type LocationsUpsertBody struct {
	// The rows to write. Each carries your own `external_id`, and a row already stored under that key
	// is updated rather than added.
	Items []LocationsUpsertItem `json:"items"`
}

// LocationsUpsertItem is part of what POST /company/v3/locations/upsert takes.
type LocationsUpsertItem struct {
	// Your own key for this row. Send it on every write and the next one updates rather than
	// duplicates.
	ExternalID string `json:"external_id"`

	// The name this is shown under.
	Title string `json:"title"`

	// Free text about this row, for people rather than for your code.
	Description Opt[string] `json:"description,omitzero"`

	// A short code people read, yours to choose. The listing beside this write can filter on it.
	Code Opt[string] `json:"code,omitzero"`

	// Where the location is. A mobile clock-in is checked against this and `radius`.
	Latitude Opt[float64] `json:"latitude,omitzero"`

	// Where the location is. A mobile clock-in is checked against this and `radius`.
	Longitude Opt[float64] `json:"longitude,omitzero"`

	// How far from those coordinates a mobile clock-in still counts, in metres. A location written
	// without one gets 100.
	Radius Opt[int64] `json:"radius,omitzero"`
}

// LocationsUpsertResponse is part of what POST /company/v3/locations/upsert answers.
type LocationsUpsertResponse struct {
	Data []UpsertOutcome `json:"data"`
}

// PayrollPayslipsListParams is the query of GET /company/v3/payroll/payslips.
type PayrollPayslipsListParams struct {
	// How many rows one page holds. Defaults to 50.
	PerPage Opt[int64] `json:"per_page,omitzero"`

	// The `meta.next_cursor` of the previous page. Omit it for the first. A cursor is bound to the
	// filters it was issued under — change them and start again.
	Cursor Opt[string] `json:"cursor,omitzero"`

	// Only rows belonging to these people, by id.
	Users []int64 `json:"users,omitzero"`

	// Only rows in these states.
	// One of "draft", "approved", "paid".
	Statuses []string `json:"statuses,omitzero"`

	// Only these months, as YYYY-MM.
	Months []string `json:"months,omitzero"`

	// Only rows changed at or after this instant (ISO 8601). The cheap way to sync: ask for what
	// moved, not for everything.
	UpdatedSince Opt[string] `json:"updated_since,omitzero"`
}

// PayrollPayslipsListResponse is part of what GET /company/v3/payroll/payslips answers.
type PayrollPayslipsListResponse struct {
	Data []Payslip `json:"data"`
	Meta PageMeta  `json:"meta"`
}

// Payslip is a shape the API names: every operation that answers one shares this type.
type Payslip struct {
	ID         int64         `json:"id"`
	User       EmployeeRef   `json:"user"`
	AuthorID   *int64        `json:"author_id"`
	Period     PayslipPeriod `json:"period"`
	Status     string        `json:"status"`
	Currency   *string       `json:"currency"`
	TakeHome   *float64      `json:"take_home"`
	Ctc        *float64      `json:"ctc"`
	Salary     PayslipSalary `json:"salary"`
	Additions  []PayslipLine `json:"additions"`
	Deductions []PayslipLine `json:"deductions"`
	Allowances []PayslipLine `json:"allowances"`
	LoanRepaid float64       `json:"loan_repaid"`
	UpdatedAt  *string       `json:"updated_at"`
}

// EmployeeRef is a shape the API names: every operation that answers one shares this type.
type EmployeeRef struct {
	ID         int64   `json:"id"`
	ExternalID *string `json:"external_id"`
}

// PayslipPeriod is a shape the API names: every operation that answers one shares this type.
type PayslipPeriod struct {
	From  string  `json:"from"`
	To    string  `json:"to"`
	Month *string `json:"month"`
}

// PayslipSalary is a shape the API names: every operation that answers one shares this type.
type PayslipSalary struct {
	BasicRate  *float64 `json:"basic_rate"`
	BasicType  *string  `json:"basic_type"`
	WorkDays   *int64   `json:"work_days"`
	WorkedDays *int64   `json:"worked_days"`
}

// PayslipLine is a shape the API names: every operation that answers one shares this type.
type PayslipLine struct {
	Title   string  `json:"title"`
	Type    string  `json:"type"`
	Value   float64 `json:"value"`
	PreTax  bool    `json:"pre_tax"`
	Comment *string `json:"comment"`
}

// PayrollSingleAdjustmentsCreateBody is part of what POST /company/v3/payroll/single-adjustments takes.
type PayrollSingleAdjustmentsCreateBody struct {
	// The adjustments to file, up to 100 a call.
	Adjustments []PayrollSingleAdjustmentsCreateAdjustment `json:"adjustments"`
}

// PayrollSingleAdjustmentsCreateAdjustment is part of what POST /company/v3/payroll/single-adjustments takes.
type PayrollSingleAdjustmentsCreateAdjustment struct {
	// The employee this belongs to, by the id this API issued.
	UserID int64 `json:"user_id"`

	// What the amount does: an addition or a deduction, before or after tax, a service charge, a
	// one-off loan, or a withholding from the take-home pay that leaves the company's cost as it is.
	// One of "service_charge", "single_addition_pre_tax", "single_addition_post_tax", "single_loan",
	// "single_deduction_pre_tax", "single_deduction_post_tax", "withholding".
	Type string `json:"type"`

	// How much, never negative — `type` says which way it goes. At most two decimal places.
	Amount float64 `json:"amount"`

	// The day it is dated, `YYYY-MM-DD`. The payslip whose period holds this day takes it in.
	Date string `json:"date"`

	// The name this is shown under.
	Title Opt[string] `json:"title,omitzero"`
}

// PayrollSingleAdjustmentsCreateResponse is part of what POST /company/v3/payroll/single-adjustments answers.
type PayrollSingleAdjustmentsCreateResponse struct {
	Data []SingleAdjustment `json:"data"`
}

// SingleAdjustment is a shape the API names: every operation that answers one shares this type.
type SingleAdjustment struct {
	ID        int64       `json:"id"`
	User      EmployeeRef `json:"user"`
	Type      string      `json:"type"`
	Title     *string     `json:"title"`
	Amount    *float64    `json:"amount"`
	Date      string      `json:"date"`
	CreatedAt string      `json:"created_at"`
}

// PayrollSingleAdjustmentsDeleteResponse is part of what DELETE /company/v3/payroll/single-adjustments/{id} answers.
type PayrollSingleAdjustmentsDeleteResponse struct {
	Data DeleteOutcome `json:"data"`
}

// PayrollSingleAdjustmentsListParams is the query of GET /company/v3/payroll/single-adjustments.
type PayrollSingleAdjustmentsListParams struct {
	// How many rows one page holds. Defaults to 50.
	PerPage Opt[int64] `json:"per_page,omitzero"`

	// The `meta.next_cursor` of the previous page. Omit it for the first. A cursor is bound to the
	// filters it was issued under — change them and start again.
	Cursor Opt[string] `json:"cursor,omitzero"`

	// Only rows belonging to these people, by id.
	Users []int64 `json:"users,omitzero"`

	// Only rows of these types.
	// One of "service_charge", "single_addition_pre_tax", "single_addition_post_tax", "single_loan",
	// "single_deduction_pre_tax", "single_deduction_post_tax", "withholding".
	Types []string `json:"types,omitzero"`

	// Start of the window, inclusive (YYYY-MM-DD).
	DateFrom Opt[string] `json:"date_from,omitzero"`

	// End of the window, inclusive (YYYY-MM-DD).
	DateTo Opt[string] `json:"date_to,omitzero"`
}

// PayrollSingleAdjustmentsListResponse is part of what GET /company/v3/payroll/single-adjustments answers.
type PayrollSingleAdjustmentsListResponse struct {
	Data  []SingleAdjustment `json:"data"`
	Links PageLinks          `json:"links"`
	Meta  PageMeta           `json:"meta"`
}

// PermissionTemplatesGetResponse is part of what GET /company/v3/permission-templates/{id} answers.
type PermissionTemplatesGetResponse struct {
	Data PermissionTemplate `json:"data"`
}

// PermissionTemplate is a shape the API names: every operation that answers one shares this type.
type PermissionTemplate struct {
	ID          int64   `json:"id"`
	Title       string  `json:"title"`
	Description *string `json:"description"`
	Role        *string `json:"role"`
	IsDefault   bool    `json:"is_default"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

// PermissionTemplatesListParams is the query of GET /company/v3/permission-templates.
type PermissionTemplatesListParams struct {
	// How many rows one page holds. Defaults to 50.
	PerPage Opt[int64] `json:"per_page,omitzero"`

	// The `meta.next_cursor` of the previous page. Omit it for the first. A cursor is bound to the
	// filters it was issued under — change them and start again.
	Cursor Opt[string] `json:"cursor,omitzero"`

	// Free text over the names the section lists.
	Search Opt[string] `json:"search,omitzero"`

	// Only rows changed at or after this instant (ISO 8601). The cheap way to sync: ask for what
	// moved, not for everything.
	UpdatedSince Opt[string] `json:"updated_since,omitzero"`

	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	Include []string `json:"include,omitzero"`

	// Only the templates that give this role.
	// One of "admin", "employee".
	Role Opt[string] `json:"role,omitzero"`
}

// PermissionTemplatesListResponse is part of what GET /company/v3/permission-templates answers.
type PermissionTemplatesListResponse struct {
	Data  []PermissionTemplate `json:"data"`
	Links PageLinks            `json:"links"`
	Meta  PageMeta             `json:"meta"`
}

// PositionsDeleteResponse is part of what DELETE /company/v3/positions/{id} answers.
type PositionsDeleteResponse struct {
	Data DeleteOutcome `json:"data"`
}

// PositionsGetParams is the query of GET /company/v3/positions/{id}.
type PositionsGetParams struct {
	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	Include []string `json:"include,omitzero"`
}

// PositionsGetResponse is part of what GET /company/v3/positions/{id} answers.
type PositionsGetResponse struct {
	Data Position `json:"data"`
}

// Position is a shape the API names: every operation that answers one shares this type.
type Position struct {
	ID          int64   `json:"id"`
	ExternalID  *string `json:"external_id"`
	Title       string  `json:"title"`
	Description *string `json:"description"`
	CreatedAt   *string `json:"created_at"`
	UpdatedAt   *string `json:"updated_at"`
}

// PositionsListParams is the query of GET /company/v3/positions.
type PositionsListParams struct {
	// How many rows one page holds. Defaults to 50.
	PerPage Opt[int64] `json:"per_page,omitzero"`

	// The `meta.next_cursor` of the previous page. Omit it for the first. A cursor is bound to the
	// filters it was issued under — change them and start again.
	Cursor Opt[string] `json:"cursor,omitzero"`

	// Free text over the names the section lists.
	Search Opt[string] `json:"search,omitzero"`

	// Only rows changed at or after this instant (ISO 8601). The cheap way to sync: ask for what
	// moved, not for everything.
	UpdatedSince Opt[string] `json:"updated_since,omitzero"`

	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	Include []string `json:"include,omitzero"`
}

// PositionsListResponse is part of what GET /company/v3/positions answers.
type PositionsListResponse struct {
	Data  []Position `json:"data"`
	Links PageLinks  `json:"links"`
	Meta  PageMeta   `json:"meta"`
}

// PositionsUpsertBody is part of what POST /company/v3/positions/upsert takes.
type PositionsUpsertBody struct {
	// The rows to write. Each carries your own `external_id`, and a row already stored under that key
	// is updated rather than added.
	Items []PositionsUpsertItem `json:"items"`
}

// PositionsUpsertItem is part of what POST /company/v3/positions/upsert takes.
type PositionsUpsertItem struct {
	// Your own key for this row. Send it on every write and the next one updates rather than
	// duplicates.
	ExternalID string `json:"external_id"`

	// The name this is shown under.
	Title string `json:"title"`

	// Free text about this row, for people rather than for your code.
	Description Opt[string] `json:"description,omitzero"`
}

// PositionsUpsertResponse is part of what POST /company/v3/positions/upsert answers.
type PositionsUpsertResponse struct {
	Data []UpsertOutcome `json:"data"`
}

// SchedulesCreateBody is part of what POST /company/v3/schedules takes.
type SchedulesCreateBody struct {
	// The days to write, up to 25 a call. Each is one of three shapes, and `type` says which.
	Schedules []SchedulesCreateSchedule `json:"schedules"`
}

// SchedulesCreateSchedule is one of WorkSchedule, FreeSchedule, LeaveSchedule.
//
// Which one is read off "type", so that field carries the value named beside each type
// below rather than any of the values it accepts.
type SchedulesCreateSchedule interface {
	isSchedulesCreateSchedule()
}

func (WorkSchedule) isSchedulesCreateSchedule()  {}
func (FreeSchedule) isSchedulesCreateSchedule()  {}
func (LeaveSchedule) isSchedulesCreateSchedule() {}

// WorkSchedule is a shape the API names: every operation that takes one shares this type.
type WorkSchedule struct {
	// Which kind of day this is, and with it what else the item requires.
	// One of "work", "free", "leave".
	Type string `json:"type"`

	// The days this applies to, each `YYYY-MM-DD`. No repeats.
	Dates []string `json:"dates"`

	// Who the day is for, by id. At least one, and no repeats.
	Users []int64 `json:"users"`

	// The location this is filed against, by id. Null clears it.
	LocationID Opt[int64] `json:"location_id,omitzero"`

	// The department this is filed against, by id. Null clears it.
	DepartmentID Opt[int64] `json:"department_id,omitzero"`

	// The position this is filed against, by id. Null clears it.
	PositionID Opt[int64] `json:"position_id,omitzero"`

	// The UTC offset the clock times beside it are read in — `Z`, or `+05:00`. An offset rather than
	// a zone name, so the day is fixed to a moment rather than to a rule that may be changed later.
	Timezone string `json:"timezone"`

	// When it starts, as a clock time `HH:MM:SS`, read in the offset beside it.
	Start Opt[string] `json:"start,omitzero"`

	// When it ends, as a clock time `HH:MM:SS`, read in the offset beside it.
	End Opt[string] `json:"end,omitzero"`

	// Unpaid break within the day, in seconds.
	BreakTime Opt[int64] `json:"break_time,omitzero"`

	// How late an arrival still counts as on time, in seconds.
	GraceStart Opt[int64] `json:"grace_start,omitzero"`

	// How early a departure still counts as a full day, in seconds.
	GraceEnd Opt[int64] `json:"grace_end,omitzero"`

	// How long before the start a punch still belongs to the day, in seconds, whole hours only. Left
	// out or null, the company setting applies.
	BoundaryStart Opt[int64] `json:"boundary_start,omitzero"`

	// How long after the end a punch still belongs to the day, in seconds, whole hours only. Left out
	// or null, the company setting applies.
	BoundaryEnd Opt[int64] `json:"boundary_end,omitzero"`

	// Split the day into shifts instead of one span. Each carries its own clock times and may sit
	// somewhere other than the day does.
	Shifts []WorkScheduleShift `json:"shifts,omitzero"`
}

// WorkScheduleShift is part of WorkSchedule.
type WorkScheduleShift struct {
	// When it starts, as a clock time `HH:MM:SS`, read in the offset beside it.
	Start string `json:"start"`

	// When it ends, as a clock time `HH:MM:SS`, read in the offset beside it.
	End string `json:"end"`

	// The location this is filed against, by id. Null clears it.
	LocationID Opt[int64] `json:"location_id,omitzero"`

	// The department this is filed against, by id. Null clears it.
	DepartmentID Opt[int64] `json:"department_id,omitzero"`

	// The position this is filed against, by id. Null clears it.
	PositionID Opt[int64] `json:"position_id,omitzero"`
}

// FreeSchedule is a shape the API names: every operation that takes one shares this type.
type FreeSchedule struct {
	// Which kind of day this is, and with it what else the item requires.
	// One of "work", "free", "leave".
	Type string `json:"type"`

	// The days this applies to, each `YYYY-MM-DD`. No repeats.
	Dates []string `json:"dates"`

	// Who the day is for, by id. At least one, and no repeats.
	Users []int64 `json:"users"`

	// The location this is filed against, by id. Null clears it.
	LocationID Opt[int64] `json:"location_id,omitzero"`

	// The department this is filed against, by id. Null clears it.
	DepartmentID Opt[int64] `json:"department_id,omitzero"`

	// The position this is filed against, by id. Null clears it.
	PositionID Opt[int64] `json:"position_id,omitzero"`

	// The UTC offset the clock times beside it are read in — `Z`, or `+05:00`. An offset rather than
	// a zone name, so the day is fixed to a moment rather than to a rule that may be changed later.
	Timezone string `json:"timezone"`

	// When it starts, as a clock time `HH:MM:SS`, read in the offset beside it.
	Start string `json:"start"`

	// When it ends, as a clock time `HH:MM:SS`, read in the offset beside it.
	End string `json:"end"`

	// How long the person is expected to work that day, in seconds.
	TimePlanned Opt[int64] `json:"time_planned,omitzero"`

	// How long after the end a punch still belongs to the day, in seconds, whole hours only. Left out
	// or null, the company setting applies.
	BoundaryEnd Opt[int64] `json:"boundary_end,omitzero"`
}

// LeaveSchedule is a shape the API names: every operation that takes one shares this type.
type LeaveSchedule struct {
	// Which kind of day this is, and with it what else the item requires.
	// One of "work", "free", "leave".
	Type string `json:"type"`

	// The days this applies to, each `YYYY-MM-DD`. No repeats.
	Dates []string `json:"dates"`

	// Who the day is for, by id. At least one, and no repeats.
	Users []int64 `json:"users"`

	// The location this is filed against, by id. Null clears it.
	LocationID Opt[int64] `json:"location_id,omitzero"`

	// The department this is filed against, by id. Null clears it.
	DepartmentID Opt[int64] `json:"department_id,omitzero"`

	// The position this is filed against, by id. Null clears it.
	PositionID Opt[int64] `json:"position_id,omitzero"`

	// What kind of leave the day is.
	// One of "annual", "unpaid", "sick", "unpaid_sick", "maternity", "paternity", "special",
	// "day_off", "compensatory", "personal", "emergency", "unexcused_absence".
	LeaveType string `json:"leave_type"`
}

// SchedulesCreateResponse is part of what POST /company/v3/schedules answers.
type SchedulesCreateResponse struct {
	Data []Schedule `json:"data"`
}

// Schedule is a shape the API names: every operation that answers one shares this type.
type Schedule struct {
	ID            int64           `json:"id"`
	Type          string          `json:"type"`
	LeaveType     *string         `json:"leave_type"`
	IsSplit       bool            `json:"is_split"`
	Dates         []string        `json:"dates"`
	Timezone      *string         `json:"timezone"`
	Start         *string         `json:"start"`
	End           *string         `json:"end"`
	TimePlanned   int64           `json:"time_planned"`
	BreakTime     int64           `json:"break_time"`
	GraceStart    int64           `json:"grace_start"`
	GraceEnd      int64           `json:"grace_end"`
	BoundaryStart int64           `json:"boundary_start"`
	BoundaryEnd   int64           `json:"boundary_end"`
	LocationID    *int64          `json:"location_id"`
	DepartmentID  *int64          `json:"department_id"`
	PositionID    *int64          `json:"position_id"`
	Shifts        []ScheduleShift `json:"shifts"`
	Users         []EmployeeRef   `json:"users"`
}

// ScheduleShift is a shape the API names: every operation that answers one shares this type.
type ScheduleShift struct {
	ID           int64   `json:"id"`
	Start        *string `json:"start"`
	End          *string `json:"end"`
	TimePlanned  int64   `json:"time_planned"`
	LocationID   *int64  `json:"location_id"`
	DepartmentID *int64  `json:"department_id"`
	PositionID   *int64  `json:"position_id"`
}

// SchedulesDeleteResponse is part of what DELETE /company/v3/schedules/{id} answers.
type SchedulesDeleteResponse struct {
	Data DeleteOutcome `json:"data"`
}

// SchedulesGetResponse is part of what GET /company/v3/schedules/{id} answers.
type SchedulesGetResponse struct {
	Data Schedule `json:"data"`
}

// TasksDeleteResponse is part of what DELETE /company/v3/tasks/{id} answers.
type TasksDeleteResponse struct {
	Data DeleteOutcome `json:"data"`
}

// TasksGetParams is the query of GET /company/v3/tasks/{id}.
type TasksGetParams struct {
	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	// One of "items", "managers", "user", "author".
	Include []string `json:"include,omitzero"`
}

// TasksGetResponse is part of what GET /company/v3/tasks/{id} answers.
type TasksGetResponse struct {
	Data Task `json:"data"`
}

// Task is a shape the API names: every operation that answers one shares this type.
type Task struct {
	ID           int64           `json:"id"`
	ExternalID   *string         `json:"external_id"`
	Title        string          `json:"title"`
	Description  *string         `json:"description"`
	Status       string          `json:"status"`
	Active       bool            `json:"active"`
	Priority     int64           `json:"priority"`
	UserID       *int64          `json:"user_id"`
	AuthorID     *int64          `json:"author_id"`
	CategoryID   *int64          `json:"category_id"`
	LocationID   *int64          `json:"location_id"`
	DepartmentID *int64          `json:"department_id"`
	PositionID   *int64          `json:"position_id"`
	DueDate      *string         `json:"due_date"`
	TimeStart    *string         `json:"time_start"`
	TimeEnd      *string         `json:"time_end"`
	Timezone     *string         `json:"timezone"`
	KpiPlan      float64         `json:"kpi_plan"`
	KpiFact      float64         `json:"kpi_fact"`
	TimeWorked   int64           `json:"time_worked"`
	StartedAt    *string         `json:"started_at"`
	FinishedAt   *string         `json:"finished_at"`
	CreatedAt    string          `json:"created_at"`
	UpdatedAt    string          `json:"updated_at"`
	Items        []TaskItem      `json:"items"`
	Managers     []EmployeeShort `json:"managers"`
	User         *EmployeeShort  `json:"user"`
	Author       *EmployeeShort  `json:"author"`
}

// TaskItem is a shape the API names: every operation that answers one shares this type.
type TaskItem struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Order       *int64 `json:"order"`
	IsCompleted bool   `json:"is_completed"`
}

// TasksListParams is the query of GET /company/v3/tasks.
type TasksListParams struct {
	// How many rows one page holds. Defaults to 50.
	PerPage Opt[int64] `json:"per_page,omitzero"`

	// The `meta.next_cursor` of the previous page. Omit it for the first. A cursor is bound to the
	// filters it was issued under — change them and start again.
	Cursor Opt[string] `json:"cursor,omitzero"`

	// Only rows carrying these keys of yours. The other half of an upsert: write with your key, read
	// back with it.
	ExternalIDs []string `json:"external_ids,omitzero"`

	// Only rows belonging to these people, by id.
	Users []int64 `json:"users,omitzero"`

	// Only rows in these categories.
	Categories []int64 `json:"categories,omitzero"`

	// Only rows in these states.
	// One of "created", "started", "paused", "completed", "incompleted", "pastdue".
	Statuses []string `json:"statuses,omitzero"`

	// Only rows switched on (`true`) or off (`false`). Omit for both.
	Active Opt[bool] `json:"active,omitzero"`

	// Free text over the names the section lists.
	Search Opt[string] `json:"search,omitzero"`

	// Due at or after this date (YYYY-MM-DD).
	DueFrom Opt[string] `json:"due_from,omitzero"`

	// Due at or before this date (YYYY-MM-DD).
	DueTo Opt[string] `json:"due_to,omitzero"`

	// Only rows changed at or after this instant (ISO 8601). The cheap way to sync: ask for what
	// moved, not for everything.
	UpdatedSince Opt[string] `json:"updated_since,omitzero"`

	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	// One of "items", "managers", "user", "author".
	Include []string `json:"include,omitzero"`
}

// TasksListResponse is part of what GET /company/v3/tasks answers.
type TasksListResponse struct {
	Data []Task   `json:"data"`
	Meta PageMeta `json:"meta"`
}

// TasksUpsertBody is part of what POST /company/v3/tasks/upsert takes.
type TasksUpsertBody struct {
	// The tasks to write, up to 100 a call.
	Tasks []TasksUpsertTask `json:"tasks"`
}

// TasksUpsertTask is part of what POST /company/v3/tasks/upsert takes.
type TasksUpsertTask struct {
	// Your own key for this row. Send it on every write and the next one updates rather than
	// duplicates.
	ExternalID string `json:"external_id"`

	// The name this is shown under.
	Title string `json:"title"`

	// Free text about this row, for people rather than for your code.
	Description Opt[string] `json:"description,omitzero"`

	// The employee this belongs to, by the id this API issued.
	UserID int64 `json:"user_id"`

	// The category it belongs to, by id.
	CategoryID Opt[int64] `json:"category_id,omitzero"`

	// The location this is filed against, by id. Null clears it.
	LocationID Opt[int64] `json:"location_id,omitzero"`

	// The department this is filed against, by id. Null clears it.
	DepartmentID Opt[int64] `json:"department_id,omitzero"`

	// The position this is filed against, by id. Null clears it.
	PositionID Opt[int64] `json:"position_id,omitzero"`

	// The day it is due, `YYYY-MM-DD`.
	DueDate Opt[string] `json:"due_date,omitzero"`

	// When in the day it starts, as a clock time `HH:MM:SS`.
	TimeStart Opt[string] `json:"time_start,omitzero"`

	// When in the day it ends, as a clock time `HH:MM:SS`.
	TimeEnd Opt[string] `json:"time_end,omitzero"`

	// The UTC offset the clock times beside it are read in — `Z`, or `+05:00`. An offset rather than
	// a zone name, so the day is fixed to a moment rather than to a rule that may be changed later.
	Timezone Opt[string] `json:"timezone,omitzero"`

	// Whether the task is flagged as a priority: `1` if it is, `0` if not.
	// One of 0, 1.
	Priority Opt[int64] `json:"priority,omitzero"`

	// Whether the task is active.
	Active Opt[bool] `json:"active,omitzero"`

	// The planned figure this task is measured against.
	KpiPlan Opt[float64] `json:"kpi_plan,omitzero"`

	// Who may decide on this task, by id. Up to ten.
	Managers []int64 `json:"managers,omitzero"`

	// The checklist inside this task, in the order given.
	Items []TasksUpsertTaskItem `json:"items,omitzero"`
}

// TasksUpsertTaskItem is part of what POST /company/v3/tasks/upsert takes.
type TasksUpsertTaskItem struct {
	// The name this is shown under.
	Title string `json:"title"`

	// Where this item sits in the checklist, counting from zero.
	Order Opt[int64] `json:"order,omitzero"`
}

// TasksUpsertResponse is part of what POST /company/v3/tasks/upsert answers.
type TasksUpsertResponse struct {
	Data []UpsertOutcome `json:"data"`
}

// TimesheetsListParams is the query of GET /company/v3/timesheets.
type TimesheetsListParams struct {
	// Start of the window, inclusive (YYYY-MM-DD).
	DateFrom string `json:"date_from"`

	// End of the window, inclusive (YYYY-MM-DD).
	DateTo string `json:"date_to"`

	// The `meta.next_cursor` of the previous page. Omit it for the first. A cursor is bound to the
	// filters it was issued under — change them and start again.
	Cursor Opt[string] `json:"cursor,omitzero"`

	// Only rows belonging to these people, by id.
	Users []int64 `json:"users,omitzero"`

	// Only these locations, by id.
	Locations []int64 `json:"locations,omitzero"`

	// Only these departments, by id.
	Departments []int64 `json:"departments,omitzero"`

	// Only these positions, by id.
	Positions []int64 `json:"positions,omitzero"`

	// Only people on these employment terms.
	Employment Opt[string] `json:"employment,omitzero"`

	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	// One of "actual", "variance", "user", "location", "department", "position".
	Include []string `json:"include,omitzero"`
}

// TimesheetsListResponse is part of what GET /company/v3/timesheets answers.
type TimesheetsListResponse struct {
	Data []TimesheetDay    `json:"data"`
	Meta TimesheetPageMeta `json:"meta"`
}

// TimesheetDay is a shape the API names: every operation that answers one shares this type.
type TimesheetDay struct {
	Date     string             `json:"date"`
	User     EmployeeIdentity   `json:"user"`
	Planned  *TimesheetPlan     `json:"planned"`
	Actual   *TimesheetActual   `json:"actual"`
	Variance *TimesheetVariance `json:"variance"`
}

// EmployeeIdentity is a shape the API names: every operation that answers one shares this type.
type EmployeeIdentity struct {
	ID         int64   `json:"id"`
	ExternalID *string `json:"external_id"`
	Code       *string `json:"code"`
	FirstName  *string `json:"first_name"`
	MiddleName *string `json:"middle_name"`
	LastName   *string `json:"last_name"`
}

// TimesheetPlan is a shape the API names: every operation that answers one shares this type.
type TimesheetPlan struct {
	ScheduleID   int64                `json:"schedule_id"`
	Type         string               `json:"type"`
	LeaveType    *string              `json:"leave_type"`
	IsSplit      bool                 `json:"is_split"`
	Timezone     *string              `json:"timezone"`
	Start        *string              `json:"start"`
	End          *string              `json:"end"`
	TimePlanned  int64                `json:"time_planned"`
	BreakTime    int64                `json:"break_time"`
	GraceStart   int64                `json:"grace_start"`
	GraceEnd     int64                `json:"grace_end"`
	Shifts       []TimesheetPlanShift `json:"shifts"`
	LocationID   *int64               `json:"location_id"`
	DepartmentID *int64               `json:"department_id"`
	PositionID   *int64               `json:"position_id"`
	Location     *EntityRef           `json:"location"`
	Department   *EntityRef           `json:"department"`
	Position     *EntityRef           `json:"position"`
}

// TimesheetPlanShift is a shape the API names: every operation that answers one shares this type.
type TimesheetPlanShift struct {
	ID           int64      `json:"id"`
	Code         *string    `json:"code"`
	Start        *string    `json:"start"`
	End          *string    `json:"end"`
	TimePlanned  int64      `json:"time_planned"`
	LocationID   *int64     `json:"location_id"`
	DepartmentID *int64     `json:"department_id"`
	PositionID   *int64     `json:"position_id"`
	Location     *EntityRef `json:"location"`
	Department   *EntityRef `json:"department"`
	Position     *EntityRef `json:"position"`
}

// EntityRef is a shape the API names: every operation that answers one shares this type.
type EntityRef struct {
	ID         int64   `json:"id"`
	ExternalID *string `json:"external_id"`
	Title      string  `json:"title"`
}

// TimesheetActual is a shape the API names: every operation that answers one shares this type.
type TimesheetActual struct {
	In               *string                `json:"in"`
	Out              *string                `json:"out"`
	TimeWorked       int64                  `json:"time_worked"`
	TimeBreak        int64                  `json:"time_break"`
	TimeWorkedDayOff int64                  `json:"time_worked_day_off"`
	TimeNight        int64                  `json:"time_night"`
	Shifts           []TimesheetActualShift `json:"shifts"`
}

// TimesheetActualShift is a shape the API names: every operation that answers one shares this type.
type TimesheetActualShift struct {
	ID         int64   `json:"id"`
	In         *string `json:"in"`
	Out        *string `json:"out"`
	TimeWorked int64   `json:"time_worked"`
}

// TimesheetVariance is a shape the API names: every operation that answers one shares this type.
type TimesheetVariance struct {
	TimeLate        int64 `json:"time_late"`
	TimeEarlyLeft   int64 `json:"time_early_left"`
	TimeOverworked  int64 `json:"time_overworked"`
	TimeUnderworked int64 `json:"time_underworked"`
}

// TimesheetPageMeta is a shape the API names: every operation that answers one shares this type.
type TimesheetPageMeta struct {
	UsersPerPage int64   `json:"users_per_page"`
	NextCursor   *string `json:"next_cursor"`
	PrevCursor   *string `json:"prev_cursor"`
}

// UserFiltersDeleteResponse is part of what DELETE /company/v3/user-filters/{id} answers.
type UserFiltersDeleteResponse struct {
	Data DeleteOutcome `json:"data"`
}

// UserFiltersGetParams is the query of GET /company/v3/user-filters/{id}.
type UserFiltersGetParams struct {
	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	// One of "managers".
	Include []string `json:"include,omitzero"`
}

// UserFiltersGetResponse is part of what GET /company/v3/user-filters/{id} answers.
type UserFiltersGetResponse struct {
	Data UserFilter `json:"data"`
}

// UserFilter is a shape the API names: every operation that answers one shares this type.
type UserFilter struct {
	ID          int64           `json:"id"`
	ExternalID  *string         `json:"external_id"`
	Title       string          `json:"title"`
	Description *string         `json:"description"`
	CreatedAt   string          `json:"created_at"`
	UpdatedAt   string          `json:"updated_at"`
	Managers    []EmployeeShort `json:"managers"`
}

// UserFiltersListParams is the query of GET /company/v3/user-filters.
type UserFiltersListParams struct {
	// How many rows one page holds. Defaults to 50.
	PerPage Opt[int64] `json:"per_page,omitzero"`

	// The `meta.next_cursor` of the previous page. Omit it for the first. A cursor is bound to the
	// filters it was issued under — change them and start again.
	Cursor Opt[string] `json:"cursor,omitzero"`

	// Free text over the names the section lists.
	Search Opt[string] `json:"search,omitzero"`

	// Only rows changed at or after this instant (ISO 8601). The cheap way to sync: ask for what
	// moved, not for everything.
	UpdatedSince Opt[string] `json:"updated_since,omitzero"`

	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	// One of "managers".
	Include []string `json:"include,omitzero"`
}

// UserFiltersListResponse is part of what GET /company/v3/user-filters answers.
type UserFiltersListResponse struct {
	Data  []UserFilter `json:"data"`
	Links PageLinks    `json:"links"`
	Meta  PageMeta     `json:"meta"`
}

// UserFiltersUpsertBody is part of what POST /company/v3/user-filters/upsert takes.
type UserFiltersUpsertBody struct {
	// The rows to write. Each carries your own `external_id`, and a row already stored under that key
	// is updated rather than added.
	Items []UserFiltersUpsertItem `json:"items"`
}

// UserFiltersUpsertItem is part of what POST /company/v3/user-filters/upsert takes.
type UserFiltersUpsertItem struct {
	// Your own key for this row. Send it on every write and the next one updates rather than
	// duplicates.
	ExternalID string `json:"external_id"`

	// The name this is shown under.
	Title string `json:"title"`

	// Free text about this row, for people rather than for your code.
	Description Opt[string] `json:"description,omitzero"`
}

// UserFiltersUpsertResponse is part of what POST /company/v3/user-filters/upsert answers.
type UserFiltersUpsertResponse struct {
	Data []UpsertOutcome `json:"data"`
}

// UserRequestsApproveBody is part of what POST /company/v3/user-requests/{id}/approve takes.
type UserRequestsApproveBody struct {
	// The approver the request waits on, by id. The key decides as them.
	ApproverID int64 `json:"approver_id"`

	// Their words with the decision, posted in the request's discussion as theirs.
	Comment Opt[string] `json:"comment,omitzero"`
}

// UserRequestsApproveResponse is part of what POST /company/v3/user-requests/{id}/approve answers.
type UserRequestsApproveResponse struct {
	Data UserRequest `json:"data"`
}

// UserRequest is a shape the API names: every operation that answers one shares this type.
type UserRequest struct {
	ID                int64                 `json:"id"`
	Type              string                `json:"type"`
	Subtype           *string               `json:"subtype"`
	Status            string                `json:"status"`
	AwaitingSignature bool                  `json:"awaiting_signature"`
	UserID            *int64                `json:"user_id"`
	AuthorID          *int64                `json:"author_id"`
	Period            UserRequestPeriod     `json:"period"`
	Comment           *string               `json:"comment"`
	Amount            *float64              `json:"amount"`
	Currency          *string               `json:"currency"`
	CreatedAt         string                `json:"created_at"`
	UpdatedAt         string                `json:"updated_at"`
	Content           map[string]any        `json:"content"`
	User              *EmployeeShort        `json:"user"`
	Author            *EmployeeShort        `json:"author"`
	Approvers         []UserRequestApprover `json:"approvers"`
}

// UserRequestPeriod is a shape the API names: every operation that answers one shares this type.
type UserRequestPeriod struct {
	DateStart *string `json:"date_start"`
	DateEnd   *string `json:"date_end"`
}

// UserRequestApprover is a shape the API names: every operation that answers one shares this type.
type UserRequestApprover struct {
	ID         int64   `json:"id"`
	ExternalID *string `json:"external_id"`
	Code       *string `json:"code"`
	FirstName  string  `json:"first_name"`
	MiddleName *string `json:"middle_name"`
	LastName   *string `json:"last_name"`
	Status     string  `json:"status"`
	DecidedAt  *string `json:"decided_at"`
}

// UserRequestsCancelBody is part of what POST /company/v3/user-requests/{id}/cancel takes.
type UserRequestsCancelBody struct {
	// Why, posted in the request's discussion as the employee's.
	Comment Opt[string] `json:"comment,omitzero"`
}

// UserRequestsCancelResponse is part of what POST /company/v3/user-requests/{id}/cancel answers.
type UserRequestsCancelResponse struct {
	Data UserRequest `json:"data"`
}

// UserRequestsCreateBody is one of LeaveRequestInput.
//
// Which one is read off "type", so that field carries the value named beside each type
// below rather than any of the values it accepts.
type UserRequestsCreateBody interface {
	isUserRequestsCreateBody()
}

func (LeaveRequestInput) isUserRequestsCreateBody() {}

// LeaveRequestInput is a shape the API names: every operation that takes one shares this type.
type LeaveRequestInput struct {
	// The kind of request, and with it what else the body requires. Only `leave` is filed so far;
	// another kind answers `422`.
	// One of "leave", "work", "general", "finance".
	Type string `json:"type"`

	// The employee the leave is for, by id.
	UserID int64 `json:"user_id"`

	// The employee's reason, posted in the request's discussion as theirs.
	Comment Opt[string] `json:"comment,omitzero"`

	// Who decides, in order, for an employee whose approval route names no approver but them, or who
	// has none. Ignored when the route names one.
	ApproverIDs []int64 `json:"approver_ids,omitzero"`

	// Files uploaded with `POST /company/v3/files` to attach, such as a sick note.
	FileIDs []int64 `json:"file_ids,omitzero"`

	// What kind of leave it is. `partial_day` takes hours off one worked day.
	// One of "annual", "unpaid", "sick", "unpaid_sick", "maternity", "paternity", "special",
	// "partial_day", "day_off", "compensatory", "personal", "emergency".
	LeaveType string `json:"leave_type"`

	// The days, up to two years apart and in any order. A `partial_day` takes exactly one.
	Dates []string `json:"dates"`

	// When the hours off begin, as a clock time `HH:MM:SS` read in `timezone`. For a `partial_day`
	// only.
	Start Opt[string] `json:"start,omitzero"`

	// When the hours off end, as a clock time `HH:MM:SS` read in `timezone`. For a `partial_day`
	// only.
	End Opt[string] `json:"end,omitzero"`

	// The fixed offset `start` and `end` are read in, such as `+05:00`. For a `partial_day` only.
	Timezone Opt[string] `json:"timezone,omitzero"`
}

// UserRequestsCreateResponse is part of what POST /company/v3/user-requests answers.
type UserRequestsCreateResponse struct {
	Data UserRequest `json:"data"`
}

// UserRequestsGetParams is the query of GET /company/v3/user-requests/{id}.
type UserRequestsGetParams struct {
	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	// One of "content", "user", "author", "approvers".
	Include []string `json:"include,omitzero"`
}

// UserRequestsGetResponse is part of what GET /company/v3/user-requests/{id} answers.
type UserRequestsGetResponse struct {
	Data UserRequest `json:"data"`
}

// UserRequestsListParams is the query of GET /company/v3/user-requests.
type UserRequestsListParams struct {
	// How many rows one page holds. Defaults to 50.
	PerPage Opt[int64] `json:"per_page,omitzero"`

	// The `meta.next_cursor` of the previous page. Omit it for the first. A cursor is bound to the
	// filters it was issued under — change them and start again.
	Cursor Opt[string] `json:"cursor,omitzero"`

	// Only rows of these types.
	// One of "leave", "work", "general", "finance".
	Types []string `json:"types,omitzero"`

	// Only rows in these states.
	// One of "pending", "accepted", "rejected", "cancelled", "approval", "execution", "signing".
	Statuses []string `json:"statuses,omitzero"`

	// Only rows of these subtypes, which narrow a type further.
	Subtypes []string `json:"subtypes,omitzero"`

	// Only rows belonging to these people, by id.
	Users []int64 `json:"users,omitzero"`

	// Only rows changed at or after this instant (ISO 8601). The cheap way to sync: ask for what
	// moved, not for everything.
	UpdatedSince Opt[string] `json:"updated_since,omitzero"`

	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	// One of "content", "user", "author", "approvers".
	Include []string `json:"include,omitzero"`
}

// UserRequestsListResponse is part of what GET /company/v3/user-requests answers.
type UserRequestsListResponse struct {
	Data  []UserRequest `json:"data"`
	Links PageLinks     `json:"links"`
	Meta  PageMeta      `json:"meta"`
}

// UserRequestsRejectBody is part of what POST /company/v3/user-requests/{id}/reject takes.
type UserRequestsRejectBody struct {
	// The approver the request waits on, by id. The key decides as them.
	ApproverID int64 `json:"approver_id"`

	// Their reason, posted in the request's discussion as theirs.
	Comment Opt[string] `json:"comment,omitzero"`
}

// UserRequestsRejectResponse is part of what POST /company/v3/user-requests/{id}/reject answers.
type UserRequestsRejectResponse struct {
	Data UserRequest `json:"data"`
}

// UsersDismissBody is part of what POST /company/v3/users/dismiss takes.
type UsersDismissBody struct {
	// The people to dismiss, up to 100 a call.
	Users []UsersDismissUser `json:"users"`
}

// UsersDismissUser is part of what POST /company/v3/users/dismiss takes.
type UsersDismissUser struct {
	// Who to dismiss, by your key for them. This or `id`, exactly one per item.
	ExternalID Opt[string] `json:"external_id,omitzero"`

	// Who to dismiss, by the id this API issued. This or `external_id`, exactly one per item.
	ID Opt[int64] `json:"id,omitzero"`
}

// UsersDismissResponse is part of what POST /company/v3/users/dismiss answers.
type UsersDismissResponse struct {
	Data []UpsertOutcome `json:"data"`
}

// UsersGetParams is the query of GET /company/v3/users/{id}.
type UsersGetParams struct {
	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	// One of "location", "locations", "department", "position", "user_filters", "dismissal", "meta",
	// "permission_template", "managed_locations", "managed_departments", "managed_user_filters".
	Include []string `json:"include,omitzero"`
}

// UsersGetResponse is part of what GET /company/v3/users/{id} answers.
type UsersGetResponse struct {
	Data Employee `json:"data"`
}

// Employee is a shape the API names: every operation that answers one shares this type.
type Employee struct {
	ID                 int64               `json:"id"`
	ExternalID         *string             `json:"external_id"`
	Code               *string             `json:"code"`
	FirstName          string              `json:"first_name"`
	MiddleName         *string             `json:"middle_name"`
	LastName           *string             `json:"last_name"`
	Email              *string             `json:"email"`
	Phone              *string             `json:"phone"`
	ExtraPhone         *string             `json:"extra_phone"`
	Role               *string             `json:"role"`
	Gender             *string             `json:"gender"`
	NationalID         *string             `json:"national_id"`
	TaxID              *string             `json:"tax_id"`
	InsuranceID        *string             `json:"insurance_id"`
	Employment         *string             `json:"employment"`
	Locale             string              `json:"locale"`
	Timezone           *string             `json:"timezone"`
	DateBirth          *string             `json:"date_birth"`
	DateHire           *string             `json:"date_hire"`
	DateLeave          *string             `json:"date_leave"`
	Photo              *string             `json:"photo"`
	CreatedAt          string              `json:"created_at"`
	UpdatedAt          string              `json:"updated_at"`
	DismissedAt        *string             `json:"dismissed_at"`
	Location           *Location           `json:"location"`
	Locations          []Location          `json:"locations"`
	Department         *Department         `json:"department"`
	Position           *Position           `json:"position"`
	UserFilters        []UserFilter        `json:"user_filters"`
	Dismissal          *DismissalReason    `json:"dismissal"`
	Meta               *EmployeeMeta       `json:"meta"`
	PermissionTemplate *PermissionTemplate `json:"permission_template"`
	ManagedLocations   []Location          `json:"managed_locations"`
	ManagedDepartments []Department        `json:"managed_departments"`
	ManagedUserFilters []UserFilter        `json:"managed_user_filters"`
}

// DismissalReason is a shape the API names: every operation that answers one shares this type.
type DismissalReason struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

// EmployeeMeta is a shape the API names: every operation that answers one shares this type.
type EmployeeMeta struct {
	BirthPlace           *string  `json:"birth_place"`
	MaritalStatus        *string  `json:"marital_status"`
	Religion             *string  `json:"religion"`
	BloodType            *string  `json:"blood_type"`
	Children             *int64   `json:"children"`
	ContactName          *string  `json:"contact_name"`
	Relationship         *string  `json:"relationship"`
	Phone                *string  `json:"phone"`
	DomicileAddress      *string  `json:"domicile_address"`
	DomicileCity         *string  `json:"domicile_city"`
	DomicileProvince     *string  `json:"domicile_province"`
	DomicileDistrict     *string  `json:"domicile_district"`
	DomicilePostalCode   *string  `json:"domicile_postal_code"`
	DocumentAddress      *string  `json:"document_address"`
	DocumentCity         *string  `json:"document_city"`
	DocumentProvince     *string  `json:"document_province"`
	DocumentDistrict     *string  `json:"document_district"`
	DocumentPostalCode   *string  `json:"document_postal_code"`
	EducationLevel       *string  `json:"education_level"`
	EducationInstitution *string  `json:"education_institution"`
	EducationMajor       *string  `json:"education_major"`
	GraduationYear       *int64   `json:"graduation_year"`
	EducationGpa         *float64 `json:"education_gpa"`
	FullName             *string  `json:"full_name"`
	AliasName            *string  `json:"alias_name"`
	LocalName            *string  `json:"local_name"`
	Nationality          *string  `json:"nationality"`
	MarriageDate         *string  `json:"marriage_date"`
	RetireAge            *int64   `json:"retire_age"`
	RetireDate           *string  `json:"retire_date"`
	EthnicOrigin         *string  `json:"ethnic_origin"`
	ContractNumber       *string  `json:"contract_number"`
	HealthInsuranceID    *string  `json:"health_insurance_id"`
	GovSavingsID         *string  `json:"gov_savings_id"`
	GovSavingsAcc        *string  `json:"gov_savings_acc"`
}

// UsersListParams is the query of GET /company/v3/users.
type UsersListParams struct {
	// How many rows one page holds. Defaults to 50.
	PerPage Opt[int64] `json:"per_page,omitzero"`

	// The `meta.next_cursor` of the previous page. Omit it for the first. A cursor is bound to the
	// filters it was issued under — change them and start again.
	Cursor Opt[string] `json:"cursor,omitzero"`

	// Free text over the names the section lists.
	Search Opt[string] `json:"search,omitzero"`

	// Only rows changed at or after this instant (ISO 8601). The cheap way to sync: ask for what
	// moved, not for everything.
	UpdatedSince Opt[string] `json:"updated_since,omitzero"`

	// Whether the people who left are in the answer: `active`, `dismissed`, or `all`.
	// One of "active", "dismissed", "all".
	Status Opt[string] `json:"status,omitzero"`

	// Only these ids.
	IDs []int64 `json:"ids,omitzero"`

	// Only these employee codes.
	Codes []string `json:"codes,omitzero"`

	// Only rows carrying these keys of yours. The other half of an upsert: write with your key, read
	// back with it.
	ExternalIDs []string `json:"external_ids,omitzero"`

	// Only these locations, by id.
	Locations []int64 `json:"locations,omitzero"`

	// Only these departments, by id.
	Departments []int64 `json:"departments,omitzero"`

	// Only these positions, by id.
	Positions []int64 `json:"positions,omitzero"`

	// Only these user filters, by id.
	UserFilters []int64 `json:"user_filters,omitzero"`

	// Only people on these employment terms.
	// One of "full_time", "part_time", "irregular_hours", "contract_1", "contract_2",
	// "apprenticeship", "traineeship", "piece_rate", "probation", "outstaffing".
	Employment []string `json:"employment,omitzero"`

	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	// One of "location", "locations", "department", "position", "user_filters", "dismissal", "meta",
	// "permission_template", "managed_locations", "managed_departments", "managed_user_filters".
	Include []string `json:"include,omitzero"`
}

// UsersListResponse is part of what GET /company/v3/users answers.
type UsersListResponse struct {
	Data  []Employee `json:"data"`
	Links PageLinks  `json:"links"`
	Meta  PageMeta   `json:"meta"`
}

// UsersUpsertBody is part of what POST /company/v3/users/upsert takes.
type UsersUpsertBody struct {
	// The people to write, up to 100 a call.
	Users []UsersUpsertUser `json:"users"`
}

// UsersUpsertUser is part of what POST /company/v3/users/upsert takes.
type UsersUpsertUser struct {
	// Who to update, by the id this API issued. Names somebody already here and never creates.
	ID Opt[int64] `json:"id,omitzero"`

	// Your own key for the person. Without `id`, whoever holds it is updated, or someone new created
	// under it; beside `id`, it is given to that person, and null takes theirs off.
	ExternalID Opt[string] `json:"external_id,omitzero"`

	// Given name. Required on an item that may create someone: every item without `id`.
	FirstName Opt[string] `json:"first_name,omitzero"`

	// Middle name, where the place they live uses one.
	MiddleName Opt[string] `json:"middle_name,omitzero"`

	// Family name.
	LastName Opt[string] `json:"last_name,omitzero"`

	// A short code people read, yours to choose. The listing beside this write can filter on it.
	Code Opt[string] `json:"code,omitzero"`

	// Their email address.
	Email Opt[string] `json:"email,omitzero"`

	// Their phone number.
	Phone Opt[string] `json:"phone,omitzero"`

	// A second phone number.
	ExtraPhone Opt[string] `json:"extra_phone,omitzero"`

	// Whether the person administers the company or is an employee in it; someone new is an employee
	// unless this says otherwise. A role other than the one held, or a new admin, needs
	// `access:write`, and resets their abilities to the role's own, taking any permission template
	// off.
	// One of "admin", "employee".
	Role Opt[string] `json:"role,omitzero"`

	// Their gender, as the personnel file records it.
	// One of "male", "female", "other".
	Gender Opt[string] `json:"gender,omitzero"`

	// Which language the application speaks to them in.
	// One of "en", "ru", "kk", "uk", "id", "uz", "az", "fr", "vi", "zh".
	Locale Opt[string] `json:"locale,omitzero"`

	// The zone they work in, as a name — `Asia/Almaty`. A name rather than an offset, unlike a
	// schedule or a task, because a person's zone follows the rules of the place they are in.
	Timezone Opt[string] `json:"timezone,omitzero"`

	// The day they started, `YYYY-MM-DD`.
	DateHire Opt[string] `json:"date_hire,omitzero"`

	// The day they leave or left, `YYYY-MM-DD`. Filled in for you on a dismissal that does not carry
	// one. The night after it passes they are dismissed, so giving an admin a new one needs
	// `access:write`.
	DateLeave Opt[string] `json:"date_leave,omitzero"`

	// Their date of birth, `YYYY-MM-DD`.
	DateBirth Opt[string] `json:"date_birth,omitzero"`

	// Their national identifier.
	NationalID Opt[string] `json:"national_id,omitzero"`

	// Their tax identifier.
	TaxID Opt[string] `json:"tax_id,omitzero"`

	// Their insurance identifier.
	InsuranceID Opt[string] `json:"insurance_id,omitzero"`

	// The terms they are employed on.
	// One of "full_time", "part_time", "irregular_hours", "contract_1", "contract_2",
	// "apprenticeship", "traineeship", "piece_rate", "probation", "outstaffing".
	Employment Opt[string] `json:"employment,omitzero"`

	// Free text about what this person is responsible for.
	Responsibility Opt[string] `json:"responsibility,omitzero"`

	// The location they are filed under, by id. Required on an item that may create someone —
	// everybody belongs somewhere. An admin manages the location they are moved to, so moving one
	// needs `access:write`.
	LocationID Opt[int64] `json:"location_id,omitzero"`

	// Every other location they may work at, by id, beside the one they are filed under.
	Locations []int64 `json:"locations,omitzero"`

	// The department this is filed against, by id. Null clears it.
	DepartmentID Opt[int64] `json:"department_id,omitzero"`

	// The position this is filed against, by id. Null clears it.
	PositionID Opt[int64] `json:"position_id,omitzero"`

	// The groupings they belong to, by id.
	UserFilters []int64 `json:"user_filters,omitzero"`

	// The permission template to give them, by id from `GET /permission-templates`. It sets their
	// role too, so a `role` beside it must match. Null takes their template off, leaving the role's
	// own abilities. Needs `access:write`.
	PermissionTemplateID Opt[int64] `json:"permission_template_id,omitzero"`

	// The locations they manage, by id, replacing those they do; null or an empty list clears them.
	// Their own location is always among them. Admins only; needs `access:write`.
	ManagedLocations []int64 `json:"managed_locations,omitzero"`

	// The departments they manage, by id, replacing those they do; null or an empty list clears them.
	// Admins only; needs `access:write`.
	ManagedDepartments []int64 `json:"managed_departments,omitzero"`

	// The groupings whose members they manage, by id, replacing those they do; null or an empty list
	// clears them. Admins only; needs `access:write`.
	ManagedUserFilters []int64 `json:"managed_user_filters,omitzero"`
}

// UsersUpsertResponse is part of what POST /company/v3/users/upsert answers.
type UsersUpsertResponse struct {
	Data []UpsertOutcome `json:"data"`
}

// WebhooksCreateBody is part of what POST /company/v3/webhooks takes.
type WebhooksCreateBody struct {
	// What to call this endpoint, so a list of them reads.
	Title Opt[string] `json:"title,omitzero"`

	// Where deliveries are posted. `http` or `https`.
	URL string `json:"url"`

	// An address to reach you about this endpoint.
	ContactEmail Opt[string] `json:"contact_email,omitzero"`

	// Which events this endpoint receives. At least one, and no repeats.
	// One of "user.created", "user.updated", "user.deleted", "user.restored", "user.purged",
	// "location.created", "location.updated", "location.deleted", "department.created",
	// "department.updated", "department.deleted", "position.created", "position.updated",
	// "position.deleted", "task.created", "task.completed", "task.approved", "task.rejected",
	// "task.reopened", "task.deleted", "checklist.created", "checklist.completed",
	// "checklist.approved", "checklist.rejected", "checklist.deleted", "document.signed",
	// "document.rejected", "document.revoked", "document.annulled", "payslip.approved",
	// "payslip.deleted", "user_request.created", "user_request.approved", "user_request.rejected",
	// "user_request.cancelled".
	Events []WebhooksEvent `json:"events"`

	// Send deliveries with HTTP basic authentication. Not alongside `auth_token`.
	AuthBasic *WebhooksCreateAuthBasic `json:"auth_basic,omitzero"`

	// Send deliveries carrying this bearer token. Not alongside `auth_basic`.
	AuthToken Opt[string] `json:"auth_token,omitzero"`

	// Whether the endpoint receives deliveries. False stops them without deleting it.
	Active bool `json:"active"`
}

// WebhooksCreateAuthBasic send deliveries with HTTP basic authentication. Not alongside
// `auth_token`.
type WebhooksCreateAuthBasic struct {
	// The user for `auth_basic`.
	Username Opt[string] `json:"username,omitzero"`

	// The password for `auth_basic`.
	Password Opt[string] `json:"password,omitzero"`
}

// WebhooksCreateResponse is part of what POST /company/v3/webhooks answers.
type WebhooksCreateResponse struct {
	Data WebhookEndpoint `json:"data"`
}

// WebhookEndpoint is a shape the API names: every operation that answers one shares this type.
type WebhookEndpoint struct {
	ID           int64           `json:"id"`
	Title        *string         `json:"title"`
	URL          string          `json:"url"`
	ContactEmail *string         `json:"contact_email"`
	Secret       string          `json:"secret"`
	Events       []WebhooksEvent `json:"events"`
	Auth         WebhookAuth     `json:"auth"`
	Active       bool            `json:"active"`
	Health       WebhookHealth   `json:"health"`
}

// WebhookAuth is a shape the API names: every operation that answers one shares this type.
type WebhookAuth struct {
	Type     string  `json:"type"`
	Username *string `json:"username"`
}

// WebhookHealth is a shape the API names: every operation that answers one shares this type.
type WebhookHealth struct {
	ConsecutiveFailures int64   `json:"consecutive_failures"`
	LastSuccessAt       *string `json:"last_success_at"`
	LastFailureAt       *string `json:"last_failure_at"`
	LastFailureStatus   *int64  `json:"last_failure_status"`
	DisabledAt          *string `json:"disabled_at"`
	DisabledReason      *string `json:"disabled_reason"`
}

// WebhooksDeleteResponse is part of what DELETE /company/v3/webhooks/{id} answers.
type WebhooksDeleteResponse struct {
	Data DeleteOutcome `json:"data"`
}

// WebhooksGetResponse is part of what GET /company/v3/webhooks/{id} answers.
type WebhooksGetResponse struct {
	Data WebhookEndpoint `json:"data"`
}

// WebhooksListParams is the query of GET /company/v3/webhooks.
type WebhooksListParams struct {
	// How many rows one page holds. Defaults to 50.
	PerPage Opt[int64] `json:"per_page,omitzero"`

	// The `meta.next_cursor` of the previous page. Omit it for the first. A cursor is bound to the
	// filters it was issued under — change them and start again.
	Cursor Opt[string] `json:"cursor,omitzero"`

	// Only rows switched on (`true`) or off (`false`). Omit for both.
	Active Opt[bool] `json:"active,omitzero"`
}

// WebhooksListResponse is part of what GET /company/v3/webhooks answers.
type WebhooksListResponse struct {
	Data  []WebhookEndpoint `json:"data"`
	Links PageLinks         `json:"links"`
	Meta  PageMeta          `json:"meta"`
}

// WebhooksRotateSecretResponse is part of what POST /company/v3/webhooks/{id}/secret answers.
type WebhooksRotateSecretResponse struct {
	Data WebhookEndpoint `json:"data"`
}

// WebhooksUpdateBody is part of what PUT /company/v3/webhooks/{id} takes.
type WebhooksUpdateBody struct {
	// What to call this endpoint, so a list of them reads.
	Title Opt[string] `json:"title,omitzero"`

	// Where deliveries are posted. `http` or `https`.
	URL string `json:"url"`

	// An address to reach you about this endpoint.
	ContactEmail Opt[string] `json:"contact_email,omitzero"`

	// Which events this endpoint receives. At least one, and no repeats.
	// One of "user.created", "user.updated", "user.deleted", "user.restored", "user.purged",
	// "location.created", "location.updated", "location.deleted", "department.created",
	// "department.updated", "department.deleted", "position.created", "position.updated",
	// "position.deleted", "task.created", "task.completed", "task.approved", "task.rejected",
	// "task.reopened", "task.deleted", "checklist.created", "checklist.completed",
	// "checklist.approved", "checklist.rejected", "checklist.deleted", "document.signed",
	// "document.rejected", "document.revoked", "document.annulled", "payslip.approved",
	// "payslip.deleted", "user_request.created", "user_request.approved", "user_request.rejected",
	// "user_request.cancelled".
	Events []WebhooksEvent `json:"events"`

	// Send deliveries with HTTP basic authentication. Not alongside `auth_token`.
	AuthBasic *WebhooksUpdateAuthBasic `json:"auth_basic,omitzero"`

	// Send deliveries carrying this bearer token. Not alongside `auth_basic`.
	AuthToken Opt[string] `json:"auth_token,omitzero"`

	// Whether the endpoint receives deliveries. False stops them without deleting it.
	Active bool `json:"active"`
}

// WebhooksUpdateAuthBasic send deliveries with HTTP basic authentication. Not alongside
// `auth_token`.
type WebhooksUpdateAuthBasic struct {
	// The user for `auth_basic`.
	Username Opt[string] `json:"username,omitzero"`

	// The password for `auth_basic`.
	Password Opt[string] `json:"password,omitzero"`
}

// WebhooksUpdateResponse is part of what PUT /company/v3/webhooks/{id} answers.
type WebhooksUpdateResponse struct {
	Data WebhookEndpoint `json:"data"`
}

// WebhooksDeliveriesGetResponse is part of what GET /company/v3/webhooks/deliveries/{id} answers.
type WebhooksDeliveriesGetResponse struct {
	Data WebhookDelivery `json:"data"`
}

// WebhookDelivery is a shape the API names: every operation that answers one shares this type.
type WebhookDelivery struct {
	ID             int64          `json:"id"`
	WebhookID      *int64         `json:"webhook_id"`
	Event          WebhooksEvent  `json:"event"`
	State          string         `json:"state"`
	Attempts       int64          `json:"attempts"`
	ResponseStatus *int64         `json:"response_status"`
	FailureReason  *string        `json:"failure_reason"`
	OccurredAt     string         `json:"occurred_at"`
	NextAttemptAt  *string        `json:"next_attempt_at"`
	ProcessedAt    *string        `json:"processed_at"`
	Payload        map[string]any `json:"payload"`
}

// WebhooksDeliveriesListParams is the query of GET /company/v3/webhooks/deliveries.
type WebhooksDeliveriesListParams struct {
	// How many rows one page holds. Defaults to 50.
	PerPage Opt[int64] `json:"per_page,omitzero"`

	// The `meta.next_cursor` of the previous page. Omit it for the first. A cursor is bound to the
	// filters it was issued under — change them and start again.
	Cursor Opt[string] `json:"cursor,omitzero"`

	// Only deliveries to these endpoints, by id.
	Webhooks []int64 `json:"webhooks,omitzero"`

	// Only deliveries of these events.
	// One of "user.created", "user.updated", "user.deleted", "user.restored", "user.purged",
	// "location.created", "location.updated", "location.deleted", "department.created",
	// "department.updated", "department.deleted", "position.created", "position.updated",
	// "position.deleted", "task.created", "task.completed", "task.approved", "task.rejected",
	// "task.reopened", "task.deleted", "checklist.created", "checklist.completed",
	// "checklist.approved", "checklist.rejected", "checklist.deleted", "document.signed",
	// "document.rejected", "document.revoked", "document.annulled", "payslip.approved",
	// "payslip.deleted", "user_request.created", "user_request.approved", "user_request.rejected",
	// "user_request.cancelled".
	Events []WebhooksEvent `json:"events,omitzero"`

	// Only deliveries that were accepted (`true`) or that were not (`false`).
	Successful Opt[bool] `json:"successful,omitzero"`

	// Only deliveries still waiting on a retry (`true`), or only those finished with (`false`).
	Pending Opt[bool] `json:"pending,omitzero"`

	// Only rows from this instant onward (ISO 8601).
	Since Opt[string] `json:"since,omitzero"`

	// Relations to load, comma-separated. Anything not named is absent from the answer rather than
	// null.
	// One of "payload".
	Include []string `json:"include,omitzero"`
}

// WebhooksDeliveriesListResponse is part of what GET /company/v3/webhooks/deliveries answers.
type WebhooksDeliveriesListResponse struct {
	Data  []WebhookDelivery `json:"data"`
	Links PageLinks         `json:"links"`
	Meta  PageMeta          `json:"meta"`
}

// WebhooksDeliveriesRedeliverResponse is part of what POST /company/v3/webhooks/deliveries/{id}/redeliver answers.
type WebhooksDeliveriesRedeliverResponse struct {
	Data DeleteOutcome `json:"data"`
}

// WebhooksEventsListResponse is part of what GET /company/v3/webhooks/events answers.
type WebhooksEventsListResponse struct {
	Data []WebhooksEvent `json:"data"`
}
