package declaration

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func mixedDeclarations() []Declaration {
	return []Declaration{
		{BatchID: "valid", HSCode: "720711", WeightTonnes: 10, OriginCountry: "CN", Importer: "IMP", DeclarationDate: "2026-01-15"},
		{BatchID: "no-importer", HSCode: "720711", WeightTonnes: 10, OriginCountry: "CN", DeclarationDate: "2026-01-15"},
		{BatchID: "bad-date", HSCode: "720711", WeightTonnes: 10, OriginCountry: "CN", Importer: "IMP", DeclarationDate: "not-a-date"},
		{BatchID: "zero-weight", HSCode: "720711", WeightTonnes: 0, OriginCountry: "CN", Importer: "IMP", DeclarationDate: "2026-01-15"},
		{BatchID: "negative-weight", HSCode: "720711", WeightTonnes: -1, OriginCountry: "CN", Importer: "IMP", DeclarationDate: "2026-01-15"},
	}
}

func writeDeclarations(t *testing.T, format string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "declarations."+format)
	var data []byte
	var err error
	if format == "json" {
		data, err = json.Marshal(mixedDeclarations())
	} else {
		var b strings.Builder
		b.WriteString("batch_id,hs_code,weight_tonnes,origin_country,importer,declaration_date\n")
		for _, d := range mixedDeclarations() {
			fmt.Fprintf(&b, "%s,%s,%g,%s,%s,%s\n", d.BatchID, d.HSCode, d.WeightTonnes, d.OriginCountry, d.Importer, d.DeclarationDate)
		}
		data = []byte(b.String())
	}
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func validationErrorCount(t *testing.T, result *ParseResult) int {
	t.Helper()
	field := reflect.ValueOf(result).Elem().FieldByName("ValidationErrors")
	if !field.IsValid() {
		t.Fatal("ParseResult must expose structured ValidationErrors")
	}
	if field.Kind() != reflect.Slice {
		t.Fatalf("ValidationErrors has kind %s, want slice", field.Kind())
	}
	return field.Len()
}

func TestLoadFromFileStrictReturnsStructuredValidationErrors(t *testing.T) {
	for _, format := range []string{"json", "csv"} {
		t.Run(format, func(t *testing.T) {
			result, err := LoadFromFile(writeDeclarations(t, format), true)
			if err == nil {
				t.Fatal("strict load succeeded for invalid declarations")
			}
			if result == nil {
				t.Fatal("strict load returned no ParseResult with the error")
			}
			if got := validationErrorCount(t, result); got != 4 {
				t.Fatalf("got %d structured validation errors, want 4", got)
			}
			if got := len(result.Declarations); got != 1 || result.Declarations[0].BatchID != "valid" {
				t.Fatalf("strict valid declarations = %#v, want only valid", result.Declarations)
			}
		})
	}
}

func TestLoadFromFileNonStrictKeepsDeclarationsAndWarns(t *testing.T) {
	for _, format := range []string{"json", "csv"} {
		t.Run(format, func(t *testing.T) {
			result, err := LoadFromFile(writeDeclarations(t, format), false)
			if err != nil {
				t.Fatalf("non-strict load returned error: %v", err)
			}
			if got := len(result.Declarations); got != 5 {
				t.Fatalf("got %d declarations, want 5", got)
			}
			if got := len(result.Warnings); got < 4 {
				t.Fatalf("got %d warnings, want at least 4", got)
			}
			if got := validationErrorCount(t, result); got != 0 {
				t.Fatalf("got %d non-strict validation errors, want 0", got)
			}
		})
	}
}
