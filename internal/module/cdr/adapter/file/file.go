package file

import (
	"fmt"
	"log/slog"
	"os"

	"cdr_parser_go/internal/command"
	"cdr_parser_go/internal/config"
	"cdr_parser_go/internal/module/cdr/core/service"
)

// A file that is cut short still gets its SQL file and its skip report,
// and then counts as failed.
func Convert(job command.Conversion, cfg config.Report) error {
	report := cfg.File
	if report == "" {
		report = job.Output + ".skipped.txt"
	}

	slog.Info("reading input", "input", job.Input, "output", job.Output)

	input, err := os.ReadFile(job.Input)
	if err != nil {
		return fmt.Errorf("cannot read %s: %w", job.Input, err)
	}

	parsed := service.ParseCdrFile(input, []byte(job.Input), job.Table)

	if err := os.WriteFile(job.Output, parsed.SQL, 0o644); err != nil {
		return fmt.Errorf("cannot write %s: %w", job.Output, err)
	}

	if err := os.WriteFile(report, []byte(parsed.Report.Render(job.Input, parsed.Records)), 0o644); err != nil {
		return fmt.Errorf("cannot write %s: %w", report, err)
	}

	slog.Info("skip report written", "report", report)

	fmt.Printf("%d records written to %s, %d problems listed in %s\n",
		parsed.Records, job.Output, parsed.Report.ProblemCount(), report)

	if parsed.Report.FileIsCutShort() {
		return fmt.Errorf("%s is cut short or damaged, only part of it was read, see %s", job.Input, report)
	}

	return nil
}
