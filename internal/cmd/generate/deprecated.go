package main

import (
	"regexp"
	"slices"
	"sort"
	"strings"
)

const deprecatedPath = "deprecated.gen.go"

// A name an earlier release exported and the type it stands for now. Each becomes a deprecated
// alias, so code written against the old name compiles until 2.0.
type rename struct {
	was string
	now string
	// What the alias says where "an earlier name of" would not be true.
	note string
}

// Reviewed by hand: a generated name that disappears is added here before the release that drops
// it, and removed only in 2.0.
var renamed = []rename{
	// 1.0.0: shapes the document now names.
	{was: "AttendanceListRow", now: "AttendanceRecord"},
	{was: "AttendanceRecordRow", now: "AttendanceOutcome"},
	{was: "EmployeeDismissal", now: "DismissalReason"},
	{was: "FilesUploadData", now: "UploadedFile"},
	{was: "MeData", now: "Company"},
	{was: "PayrollPayslipsListRow", now: "Payslip"},
	{was: "PayrollPayslipsListRowPeriod", now: "PayslipPeriod"},
	{was: "PayrollPayslipsListRowSalary", now: "PayslipSalary"},
	{was: "PayrollPayslipsListRowUser", now: "EmployeeRef"},
	{was: "ScheduleUser", now: "EmployeeRef"},
	{was: "SingleAdjustmentUser", now: "EmployeeRef"},
	{was: "TimesheetsListMeta", now: "TimesheetPageMeta"},
	{was: "TimesheetsListRow", now: "TimesheetDay"},
	{was: "TimesheetsListRowActual", now: "TimesheetActual"},
	{was: "TimesheetsListRowActualShift", now: "TimesheetActualShift"},
	{was: "TimesheetsListRowPlanned", now: "TimesheetPlan"},
	{was: "TimesheetsListRowPlannedShift", now: "TimesheetPlanShift"},
	{was: "TimesheetsListRowVariance", now: "TimesheetVariance"},
	{was: "WebhookEndpointAuth", now: "WebhookAuth"},

	// 1.0.0: objects the document now describes as having any keys.
	{was: "UserRequestContent", now: "map[string]any", note: "UserRequestContent was the type of UserRequest.Content, which is now an object with any keys."},
	{was: "UserRequestContentClockin", now: "map[string]any", note: "UserRequestContentClockin was the type of a clock-in inside UserRequest.Content, which is now an object with any keys."},
	{was: "WebhookDeliveryPayload", now: "map[string]any", note: "WebhookDeliveryPayload was the type of WebhookDelivery.Payload, which is now an object with any keys."},
}

var identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// deprecatedNames are reserved before anything is generated, so no shape takes one of them.
func deprecatedNames() []string {
	names := make([]string, 0, len(renamed))

	for _, held := range renamed {
		names = append(names, held.was)
	}

	return names
}

func deprecatedSource(m *models) string {
	ordered := slices.Clone(renamed)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].was < ordered[j].was })

	seen := map[string]bool{}

	var body strings.Builder

	for _, held := range ordered {
		if seen[held.was] {
			fail("%s is listed twice in renamed.", held.was)
		}

		seen[held.was] = true

		// A target this package does not declare would compile into a broken package.
		if identifier.MatchString(held.now) && !slices.Contains(m.order, held.now) && !slices.Contains(handWritten, held.now) {
			fail("%s is renamed to %s, which this package does not declare. Correct renamed in deprecated.go.", held.was, held.now)
		}

		comment := held.note

		if comment == "" {
			comment = held.was + " is an earlier name of " + held.now + "."
		}

		body.WriteString("\n" + docComment(comment, ""))
		body.WriteString("//\n// Deprecated: Use " + held.now + ".\n")
		body.WriteString("type " + held.was + " = " + held.now + "\n")
	}

	head := "// Code generated from " + specPath + `; DO NOT EDIT.

// Names earlier releases exported, as aliases of the types they stand for now. An alias is the
// same type under a second name, so code written against the old one compiles until 2.0.

package clockster
`

	return head + body.String()
}
