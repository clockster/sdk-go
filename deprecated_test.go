// The names earlier releases exported, kept as aliases until 2.0.

package clockster

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"reflect"
	"strings"
	"testing"
)

func TestAnEarlierNameIsTheTypeItStandsForNow(t *testing.T) {
	// Assigned both ways without a conversion, which compiles only for one and the same type.
	var row TimesheetsListRow = TimesheetDay{Date: "2026-12-01"}
	var day TimesheetDay = row

	if day.Date != "2026-12-01" {
		t.Fatalf("the day read back as %+v", day)
	}

	cases := map[string][2]reflect.Type{
		"TimesheetsListRow":  {reflect.TypeFor[TimesheetsListRow](), reflect.TypeFor[TimesheetDay]()},
		"ScheduleUser":       {reflect.TypeFor[ScheduleUser](), reflect.TypeFor[EmployeeRef]()},
		"UserRequestContent": {reflect.TypeFor[UserRequestContent](), reflect.TypeFor[map[string]any]()},
	}

	for was, pair := range cases {
		if pair[0] != pair[1] {
			t.Errorf("%s is %v, not %v", was, pair[0], pair[1])
		}
	}
}

func TestEveryEarlierNameSaysWhatToUseInstead(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "deprecated.gen.go", nil, parser.ParseComments)
	if err != nil {
		t.Fatalf("deprecated.gen.go cannot be read: %v", err)
	}

	aliases := 0

	for _, declaration := range file.Decls {
		held, ok := declaration.(*ast.GenDecl)
		if !ok || held.Tok != token.TYPE {
			continue
		}

		for _, spec := range held.Specs {
			alias := spec.(*ast.TypeSpec)
			aliases++

			// A defined type would be a second type, and code holding the old one would not compile.
			if !alias.Assign.IsValid() {
				t.Errorf("%s is a type of its own rather than an alias", alias.Name.Name)
			}

			// The paragraph gopls and staticcheck read to mark a use of the name.
			marker := "Deprecated: Use " + types.ExprString(alias.Type) + "."

			if held.Doc == nil || !strings.Contains(held.Doc.Text(), marker) {
				t.Errorf("%s does not say %q", alias.Name.Name, marker)
			}
		}
	}

	if aliases == 0 {
		t.Fatal("deprecated.gen.go declares no alias")
	}
}
