package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type cliDeclaration struct {
	BatchID         string  `json:"batch_id"`
	HSCode          string  `json:"hs_code"`
	WeightTonnes    float64 `json:"weight_tonnes"`
	OriginCountry   string  `json:"origin_country"`
	Importer        string  `json:"importer"`
	DeclarationDate string  `json:"declaration_date"`
}

func writeCLIInput(t *testing.T, format string) string {
	t.Helper()
	rows := []cliDeclaration{
		{"valid", "720711", 200, "CN", "IMP", "2026-01-15"},
		{"no-importer", "720711", 10, "CN", "", "2026-01-15"},
		{"bad-date", "720711", 10, "CN", "IMP", "invalid"},
		{"zero-weight", "720711", 0, "CN", "IMP", "2026-01-15"},
	}
	path := filepath.Join(t.TempDir(), "declarations."+format)
	var data []byte
	if format == "json" {
		var err error
		data, err = json.Marshal(rows)
		if err != nil {
			t.Fatal(err)
		}
	} else {
		var b strings.Builder
		b.WriteString("batch_id,hs_code,weight_tonnes,origin_country,importer,declaration_date\n")
		for _, row := range rows {
			fmt.Fprintf(&b, "%s,%s,%g,%s,%s,%s\n", row.BatchID, row.HSCode, row.WeightTonnes, row.OriginCountry, row.Importer, row.DeclarationDate)
		}
		data = []byte(b.String())
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRunStrictRejectsInvalidDeclarationsWithoutReport(t *testing.T) {
	for _, format := range []string{"json", "csv"} {
		t.Run(format, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			exitCode := run([]string{
				"--config", filepath.Join("examples", "config.json"),
				"--declarations", writeCLIInput(t, format),
				"--strict",
			}, &stdout, &stderr)
			if exitCode == 0 {
				t.Fatal("strict CLI returned success for invalid declarations")
			}
			if strings.Contains(stdout.String(), "报告结束") {
				t.Fatalf("strict CLI rendered a successful report:\n%s", stdout.String())
			}
			if !strings.Contains(stderr.String(), "申报清单加载失败") {
				t.Fatalf("strict CLI stderr did not explain the load failure: %s", stderr.String())
			}
		})
	}
}

func TestRunNonStrictWarnsAndCompletes(t *testing.T) {
	for _, format := range []string{"json", "csv"} {
		t.Run(format, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			exitCode := run([]string{
				"--config", filepath.Join("examples", "config.json"),
				"--declarations", writeCLIInput(t, format),
			}, &stdout, &stderr)
			if exitCode != 0 {
				t.Fatalf("non-strict CLI exit code = %d, stderr: %s", exitCode, stderr.String())
			}
			if !strings.Contains(stdout.String(), "数据警告") || !strings.Contains(stdout.String(), "报告结束") {
				t.Fatalf("non-strict CLI did not warn and complete:\n%s", stdout.String())
			}
		})
	}
}
