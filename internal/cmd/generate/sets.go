package main

import (
	"encoding/json"
	"sort"
	"strings"
)

// The closed sets of values, as constants a caller can reach for.
//
// The name of each is read rather than worked out: the document carries it as `x-clockster-set`, so
// this client and the other three call one set one thing without four generators each needing the
// same rule. What is decided here is only what Go does with a name it is given.
//
// Constants rather than a named type. A field stays a `string`, so nothing existing changes shape
// and a value the API starts answering with tomorrow still reaches the caller as itself — which is
// safe precisely because only what you send is ever a closed set: every one of these is on a query
// parameter or in a request body, and none is in an answer.
//
// A set a caller also reads, such as an event name, gets a type as well: an alias of string, so
// every field typed with it still takes and holds any string, and an added value reads as itself.

// Sets written with a type of their own, by the name the document gives each.
var typedSets = map[string]bool{
	"WebhooksEvent": true,
}

// Fields that hold a value of a typed set where the document says only `string`, by the Go type
// that holds the field and its JSON key.
var setFields = map[string]string{
	"WebhookDelivery.event":           "WebhooksEvent",
	"WebhookEndpoint.events":          "WebhooksEvent",
	"WebhooksEventsListResponse.data": "WebhooksEvent",
}

// setField types a field the document leaves a bare string with the set setFields names for it.
func (m *models) setField(parent, key string, held gotype) gotype {
	set, ok := setFields[parent+"."+key]
	if !ok {
		return held
	}

	m.setFieldsUsed[parent+"."+key] = true

	switch held.name {
	case "string":
		held.name = set
	case "[]string":
		held.name = "[]" + set
	default:
		fail("%s.%s is %s, which setFields cannot type as %s. If the document types it now, drop the entry.",
			parent, key, held.name, set)
	}

	return held
}

// rememberSet records a set met while walking, under the name the document gives it.
func (m *models) rememberSet(sch *schema) {
	if sch.Set == "" {
		return
	}

	values := make([]string, 0, len(sch.Enum))

	for _, value := range sch.Enum {
		held, ok := value.(string)
		if !ok {
			return
		}

		values = append(values, held)
	}

	held, seen := m.sets[sch.Set]
	if !seen {
		m.sets[sch.Set] = values

		return
	}

	// One name over two different sets would publish constants for one of them and a note about
	// the other. The document has a test against this; so does this.
	if strings.Join(held, "\x00") != strings.Join(values, "\x00") {
		fail("%s names two different sets of values.", sch.Set)
	}
}

func setsSource(m *models) string {
	head := "// Code generated from " + specPath + `; DO NOT EDIT.

// The closed sets of values the Company API accepts, named by the document.
//
// Constants rather than a named type of their own, so one goes wherever the string goes:
// ` + "`clockster.UsersRoleEmployee`" + ` is ` + "`\"employee\"`" + ` and drops into the field that takes it. The
// fields stay strings, so a value the API starts answering with tomorrow reaches you as itself.
//
// Only what you send is ever closed. A set that is also read, such as an event name, has a type
// too: an alias of string, so the fields typed with it take any string and hold a value added
// after this package was built.

package clockster

`

	for name := range typedSets {
		if _, ok := m.sets[name]; !ok {
			fail("%s is in typedSets, and the document names no such set.", name)
		}
	}

	for field := range setFields {
		if !m.setFieldsUsed[field] {
			fail("%s is in setFields, and the document has no such field.", field)
		}
	}

	names := make([]string, 0, len(m.sets))

	for name := range m.sets {
		names = append(names, name)
	}

	sort.Strings(names)

	var body strings.Builder

	for index, name := range names {
		if index > 0 {
			body.WriteString("\n")
		}

		body.WriteString(setSource(m, name, m.sets[name]))
	}

	return head + body.String()
}

func setSource(m *models, name string, values []string) string {
	written := make([]string, 0, len(values))
	constants := make([]string, 0, len(values))

	for _, value := range values {
		encoded, err := json.Marshal(value)
		if err != nil {
			fail("a value of %s cannot be written: %v", name, value)
		}

		written = append(written, string(encoded))

		constant := name + exported(value)

		if m.taken[constant] {
			fail("%s is a name this package already holds. Rename the set in the document's overlay.", constant)
		}

		constants = append(constants, constant)
	}

	var out strings.Builder

	listed, said := "[]string", name+" is what this field is allowed to be. One of "

	if typedSets[name] {
		out.WriteString(docComment(name+" is one of the values "+name+"Values answers, or one the API added after this "+
			"package was built. An alias of string, so any string is one and a switch on it keeps a default branch.", ""))
		out.WriteString("type " + name + " = string\n\n")

		listed, said = "[]"+name, "The values of "+name+" the document names: "
	}

	out.WriteString(docComment(said+strings.Join(written, ", ")+".", ""))
	out.WriteString("const (\n")

	for index, constant := range constants {
		out.WriteString("\t" + constant + " = " + written[index] + "\n")
	}

	out.WriteString(")\n\n")
	out.WriteString(docComment(name+"Values is every value of "+name+", in the order the document names them.", ""))
	out.WriteString("func " + name + "Values() " + listed + " {\n\treturn " + listed + "{\n")

	for _, constant := range constants {
		out.WriteString("\t\t" + constant + ",\n")
	}

	out.WriteString("\t}\n}\n")

	return out.String()
}
