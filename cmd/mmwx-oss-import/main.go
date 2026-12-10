package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	source := flag.String("source", "", "path to production mmwx.db")
	target := flag.String("target", "", "target data directory (creates/migrates mmwx.db inside)")
	tablesFlag := flag.String("tables", "", "optional comma-separated list of tables to import")
	flag.Parse()

	var tables []string
	if strings.TrimSpace(*tablesFlag) != "" {
		for _, part := range strings.Split(*tablesFlag, ",") {
			if t := strings.TrimSpace(part); t != "" {
				tables = append(tables, t)
			}
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	report, err := Run(ctx, Options{
		SourcePath: *source,
		TargetDir:  *target,
		Tables:     tables,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "import error: %v\n", err)
		os.Exit(1)
	}

	printReport(report)
}

func printReport(r *Report) {
	fmt.Printf("MMWX-OSS Import Report\n")
	fmt.Printf("Source: %s\n", r.SourcePath)
	fmt.Printf("Target: %s\n", r.TargetDBPath)
	fmt.Printf("Newly applied migrations: %v\n\n", r.NewlyAppliedMigrations)

	fmt.Printf("%-36s %8s %8s %8s  %s\n", "TABLE", "SOURCE", "IMPORTED", "TARGET", "NOTES / REDACTED")
	fmt.Println(strings.Repeat("-", 96))
	for _, t := range r.Tables {
		note := t.Note
		if t.RawSourceRows != t.SourceRows {
			filteredNote := fmt.Sprintf("raw=%d filtered=%d", t.RawSourceRows, t.SourceRows)
			if note != "" {
				note = filteredNote + "; " + note
			} else {
				note = filteredNote
			}
		}
		if len(t.RedactedCols) > 0 {
			red := "redacted=[" + strings.Join(t.RedactedCols, ",") + "]"
			if note != "" {
				note = red + "; " + note
			} else {
				note = red
			}
		}
		fmt.Printf("%-36s %8d %8d %8d  %s\n", t.Table, t.SourceRows, t.ImportedRows, t.TargetRows, note)
	}
	fmt.Println(strings.Repeat("-", 96))
	fmt.Printf("%-36s %8d %8d %8d\n\n", "TOTAL", r.TotalSourceRows, r.TotalImportedRows, r.TotalTargetRows)

	if len(r.Skipped) > 0 {
		fmt.Println("Security-Skipped Tables:")
		for _, s := range r.Skipped {
			fmt.Printf("  - %-24s (source_rows=%d): %s\n", s.Table, s.SourceRows, s.Reason)
		}
		fmt.Println()
	}

	fmt.Printf("PRAGMA foreign_key_check violations: %d\n", r.ForeignKeyViolations)
}
