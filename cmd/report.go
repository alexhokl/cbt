package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/alexhokl/cbt/proto"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type reportOptions struct {
	Types  []string
	Since  string
	Until  string
	Search string
	Output string
	Force  bool
}

var reportOpts reportOptions

// reportCmd writes the journal out as one markdown document, to be shared
// with a clinical psychologist.
var reportCmd = &cobra.Command{
	Use:     "report",
	Aliases: []string{"export"},
	Short:   "Write the journal to a markdown file, to share with a psychologist",
	Long: `Write every record of the journal to one markdown document, oldest first,
grouped by exercise.

The document is written to cbt_report_<date>.md in the current directory unless
--output says otherwise; "--output -" prints it instead. An existing file is
not overwritten without --force. The file is plain text and not encrypted, and
is created readable by you only.

What was written is reproduced as written: the report adds no summary and
draws no conclusion from it.

--since and --until select records by when the event happened (or, where that
was not given, when the record was written). A positive data log or a
formulation is included, in full, when it was written or added to within the
period.`,
	Example: `  cbt report
  cbt report --since 2026-11-01 --until 2026-11-30
  cbt report --type thought-record,data-log --since 30d
  cbt report --type experiment --search standup --output -`,
	Args:        cobra.NoArgs,
	Annotations: map[string]string{annotationRequiresService: "true"},
	RunE:        runReport,
}

func init() {
	rootCmd.AddCommand(reportCmd)

	flags := reportCmd.Flags()
	flags.StringSliceVar(&reportOpts.Types, "type", nil, "Only these exercises: thought-record, map-of-worry, experiment, data-log, formulation (repeatable or comma separated; default all)")
	flags.StringVar(&reportOpts.Since, "since", "", "Only records on or after this time (YYYY-MM-DD, \"30d\", \"yesterday\")")
	flags.StringVar(&reportOpts.Until, "until", "", "Only records on or before this time; a date includes the whole day")
	flags.StringVar(&reportOpts.Search, "search", "", "Only records containing this text")
	flags.StringVarP(&reportOpts.Output, "output", "o", "", "File to write, or - for standard output (default cbt_report_<YYYY-MM-DD>.md)")
	flags.BoolVar(&reportOpts.Force, "force", false, "Overwrite the output file if it exists")

	_ = reportCmd.RegisterFlagCompletionFunc("type", func(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
		names := make([]string, 0, len(reportSections))
		for _, section := range reportSections {
			names = append(names, section.name)
		}
		return names, cobra.ShellCompDirectiveNoFileComp
	})
}

// reportSection is one exercise as it appears in a report. The order of
// reportSections is the order of the document.
type reportSection int

const (
	sectionThoughtRecords reportSection = iota
	sectionMapsOfWorry
	sectionExperiments
	sectionDataLogs
	sectionFormulations
)

var reportSections = []struct {
	section reportSection
	name    string
	title   string
	aliases []string
}{
	{
		sectionThoughtRecords, "thought-record", "Thought records",
		[]string{"thought-records", "record", "records", "tr", "trs"},
	},
	{
		sectionMapsOfWorry, "map-of-worry", "Maps of worry",
		[]string{"maps-of-worry", "map", "maps"},
	},
	{
		sectionExperiments, "experiment", "Behavioural experiments",
		[]string{"experiments", "behavioural-experiment", "behavioural-experiments", "be", "bes"},
	},
	{
		sectionDataLogs, "data-log", "Positive data logs",
		[]string{"data-logs", "positive-data-log", "positive-data-logs", "pdl", "pdls"},
	},
	{
		sectionFormulations, "formulation", "Formulations",
		[]string{"formulations", "fm", "fms"},
	},
}

// reportFilter is the parsed form of the report flags.
type reportFilter struct {
	sections []reportSection
	since    *time.Time
	until    *time.Time
	search   string
	// output is a file path, or "-" for standard output.
	output string
	force  bool
}

func (f reportFilter) includes(section reportSection) bool {
	return slices.Contains(f.sections, section)
}

// inWindow reports whether an instant lies within --since and --until, both
// inclusive.
func (f reportFilter) inWindow(value time.Time) bool {
	if f.since != nil && value.Before(*f.since) {
		return false
	}
	if f.until != nil && value.After(*f.until) {
		return false
	}
	return true
}

// buildReportFilter resolves the flags into a filter. It is pure, so the
// rules for types, dates and the default file name are testable without a
// server.
func buildReportFilter(opts reportOptions, now time.Time) (reportFilter, error) {
	filter := reportFilter{
		search: strings.TrimSpace(opts.Search),
		output: strings.TrimSpace(opts.Output),
		force:  opts.Force,
	}

	sections, err := parseReportSections(opts.Types)
	if err != nil {
		return reportFilter{}, err
	}
	filter.sections = sections

	filter.since, err = parseSince(opts.Since, now)
	if err != nil {
		return reportFilter{}, fmt.Errorf("invalid --since: %w", err)
	}
	filter.until, err = parseUntil(opts.Until, now)
	if err != nil {
		return reportFilter{}, fmt.Errorf("invalid --until: %w", err)
	}
	if filter.since != nil && filter.until != nil && filter.until.Before(*filter.since) {
		return reportFilter{}, fmt.Errorf("--until (%s) is before --since (%s)",
			filter.until.Format("2006-01-02 15:04"), filter.since.Format("2006-01-02 15:04"))
	}

	if filter.output == "" {
		filter.output = fmt.Sprintf("cbt_report_%s.md", now.Format(time.DateOnly))
	}

	return filter, nil
}

// parseReportSections resolves --type values, accepting the names and
// aliases the get and list commands use. No value means every exercise.
func parseReportSections(values []string) ([]reportSection, error) {
	if len(values) == 0 {
		all := make([]reportSection, 0, len(reportSections))
		for _, s := range reportSections {
			all = append(all, s.section)
		}
		return all, nil
	}

	wanted := map[reportSection]bool{}
	for _, value := range values {
		name := strings.ToLower(strings.TrimSpace(value))
		if name == "" {
			continue
		}
		found := false
		for _, s := range reportSections {
			if name == s.name || slices.Contains(s.aliases, name) {
				wanted[s.section] = true
				found = true
				break
			}
		}
		if !found {
			names := make([]string, 0, len(reportSections))
			for _, s := range reportSections {
				names = append(names, s.name)
			}
			return nil, fmt.Errorf("unknown --type %q: expected one of %s", value, strings.Join(names, ", "))
		}
	}
	if len(wanted) == 0 {
		return nil, errors.New("--type was given without a value")
	}

	// The document order is fixed, whatever order the flags were typed in.
	sections := make([]reportSection, 0, len(wanted))
	for _, s := range reportSections {
		if wanted[s.section] {
			sections = append(sections, s.section)
		}
	}
	return sections, nil
}

// parseUntil interprets --until. A value naming a day rather than an instant
// ("2026-11-30", "today", "yesterday") means the end of that day, so that the
// day itself is included.
func parseUntil(value string, now time.Time) (*time.Time, error) {
	trimmed := strings.TrimSpace(value)
	parsed, err := parseSince(trimmed, now)
	if err != nil || parsed == nil {
		return parsed, err
	}

	lowered := strings.ToLower(trimmed)
	_, dateErr := time.ParseInLocation(time.DateOnly, trimmed, time.Local)
	if lowered == "today" || lowered == "yesterday" || dateErr == nil {
		end := parsed.AddDate(0, 0, 1).Add(-time.Nanosecond)
		return &end, nil
	}
	return parsed, nil
}

// report holds the records selected for a report, each list oldest first.
type report struct {
	thoughtRecords []*proto.ThoughtRecord
	mapsOfWorry    []*proto.MapOfWorry
	experiments    []*proto.BehaviouralExperiment
	dataLogs       []*proto.PositiveDataLog
	formulations   []*proto.Formulation
}

func runReport(cmd *cobra.Command, _ []string) error {
	now := time.Now()
	filter, err := buildReportFilter(reportOpts, now)
	if err != nil {
		return err
	}

	conn, err := dial()
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()

	fetched, err := fetchReport(cmd.Context(), proto.NewRecordServiceClient(conn), filter)
	if err != nil {
		return err
	}
	selected := selectReport(fetched, filter)

	if filter.output == "-" {
		return writeReportMarkdown(cmd.OutOrStdout(), selected, filter, now)
	}

	if err := writeReportFile(filter.output, filter.force, func(out io.Writer) error {
		return writeReportMarkdown(out, selected, filter, now)
	}); err != nil {
		return err
	}

	if _, err := fmt.Fprintf(cmd.OutOrStdout(), "wrote the report to %s\n", filter.output); err != nil {
		return fmt.Errorf("failed to write output: %w", err)
	}
	return nil
}

// fetchReport lists the selected exercises from the server. The date window
// is passed on where the server supports it; selectReport applies the rest.
func fetchReport(ctx context.Context, client proto.RecordServiceClient, filter reportFilter) (*report, error) {
	var since *timestamppb.Timestamp
	if filter.since != nil {
		since = timestamppb.New(*filter.since)
	}

	result := &report{}

	if filter.includes(sectionThoughtRecords) {
		response, err := client.ListThoughtRecords(ctx, &proto.ListThoughtRecordsRequest{Since: since, Search: filter.search})
		if err != nil {
			return nil, fmt.Errorf("failed to list the thought records: %w", err)
		}
		result.thoughtRecords = response.GetRecords()
	}
	if filter.includes(sectionMapsOfWorry) {
		response, err := client.ListMapsOfWorry(ctx, &proto.ListMapsOfWorryRequest{Since: since, Search: filter.search})
		if err != nil {
			return nil, fmt.Errorf("failed to list the maps of worry: %w", err)
		}
		result.mapsOfWorry = response.GetMaps()
	}
	if filter.includes(sectionExperiments) {
		response, err := client.ListBehaviouralExperiments(ctx, &proto.ListBehaviouralExperimentsRequest{Since: since, Search: filter.search})
		if err != nil {
			return nil, fmt.Errorf("failed to list the behavioural experiments: %w", err)
		}
		result.experiments = response.GetExperiments()
	}
	if filter.includes(sectionDataLogs) {
		response, err := client.ListPositiveDataLogs(ctx, &proto.ListPositiveDataLogsRequest{Search: filter.search})
		if err != nil {
			return nil, fmt.Errorf("failed to list the positive data logs: %w", err)
		}
		result.dataLogs = response.GetLogs()
	}
	if filter.includes(sectionFormulations) {
		response, err := client.ListFormulations(ctx, &proto.ListFormulationsRequest{Search: filter.search})
		if err != nil {
			return nil, fmt.Errorf("failed to list the formulations: %w", err)
		}
		result.formulations = response.GetFormulations()
	}

	return result, nil
}

// selectReport applies the date window and puts every list oldest first, so
// the document reads as a chronology.
//
// A record tied to an event is selected by when the event happened, or when
// it was written where that was not given. A positive data log or a
// formulation is returned to over time, so it is selected when anything was
// written to it within the window, and is then reported in full.
func selectReport(fetched *report, filter reportFilter) *report {
	selected := &report{}

	for _, record := range fetched.thoughtRecords {
		if filter.inWindow(eventTime(record.GetOccurredAt(), record.GetCreatedAt())) {
			selected.thoughtRecords = append(selected.thoughtRecords, record)
		}
	}
	sort.SliceStable(selected.thoughtRecords, func(i, j int) bool {
		left, right := selected.thoughtRecords[i], selected.thoughtRecords[j]
		return earlier(eventTime(left.GetOccurredAt(), left.GetCreatedAt()), left.GetId(),
			eventTime(right.GetOccurredAt(), right.GetCreatedAt()), right.GetId())
	})

	for _, mapOfWorry := range fetched.mapsOfWorry {
		if filter.inWindow(eventTime(mapOfWorry.GetOccurredAt(), mapOfWorry.GetCreatedAt())) {
			selected.mapsOfWorry = append(selected.mapsOfWorry, mapOfWorry)
		}
	}
	sort.SliceStable(selected.mapsOfWorry, func(i, j int) bool {
		left, right := selected.mapsOfWorry[i], selected.mapsOfWorry[j]
		return earlier(eventTime(left.GetOccurredAt(), left.GetCreatedAt()), left.GetId(),
			eventTime(right.GetOccurredAt(), right.GetCreatedAt()), right.GetId())
	})

	for _, experiment := range fetched.experiments {
		if filter.inWindow(eventTime(experiment.GetOccurredAt(), experiment.GetCreatedAt())) {
			selected.experiments = append(selected.experiments, experiment)
		}
	}
	sort.SliceStable(selected.experiments, func(i, j int) bool {
		left, right := selected.experiments[i], selected.experiments[j]
		return earlier(eventTime(left.GetOccurredAt(), left.GetCreatedAt()), left.GetId(),
			eventTime(right.GetOccurredAt(), right.GetCreatedAt()), right.GetId())
	})

	for _, log := range fetched.dataLogs {
		if dataLogActiveIn(log, filter) {
			selected.dataLogs = append(selected.dataLogs, log)
		}
	}
	sort.SliceStable(selected.dataLogs, func(i, j int) bool {
		left, right := selected.dataLogs[i], selected.dataLogs[j]
		return earlier(left.GetCreatedAt().AsTime(), left.GetId(), right.GetCreatedAt().AsTime(), right.GetId())
	})

	for _, formulation := range fetched.formulations {
		if filter.inWindow(formulation.GetCreatedAt().AsTime()) || filter.inWindow(formulation.GetUpdatedAt().AsTime()) {
			selected.formulations = append(selected.formulations, formulation)
		}
	}
	sort.SliceStable(selected.formulations, func(i, j int) bool {
		left, right := selected.formulations[i], selected.formulations[j]
		return earlier(left.GetCreatedAt().AsTime(), left.GetId(), right.GetCreatedAt().AsTime(), right.GetId())
	})

	return selected
}

// dataLogActiveIn reports whether the log was written, edited, given
// evidence or rated within the window.
func dataLogActiveIn(log *proto.PositiveDataLog, filter reportFilter) bool {
	if filter.inWindow(log.GetCreatedAt().AsTime()) || filter.inWindow(log.GetUpdatedAt().AsTime()) {
		return true
	}
	for _, evidence := range log.GetEvidence() {
		if filter.inWindow(evidence.GetCreatedAt().AsTime()) {
			return true
		}
		if evidence.NotedAt != nil && filter.inWindow(evidence.GetNotedAt().AsTime()) {
			return true
		}
	}
	for _, rating := range log.GetRatings() {
		if filter.inWindow(rating.GetRatedAt().AsTime()) {
			return true
		}
	}
	return false
}

// eventTime is when an event happened, or when its record was written where
// the user did not say, matching how the server orders and filters them.
func eventTime(occurredAt, createdAt *timestamppb.Timestamp) time.Time {
	if occurredAt != nil {
		return occurredAt.AsTime()
	}
	return createdAt.AsTime()
}

func earlier(left time.Time, leftID uint32, right time.Time, rightID uint32) bool {
	if !left.Equal(right) {
		return left.Before(right)
	}
	return leftID < rightID
}

// writeReportFile creates the output file readable by its owner only, since
// it holds the whole journal in plain text, and refuses to replace an
// existing file unless forced. A file left behind by a failed write is
// removed rather than mistaken for a complete report.
func writeReportFile(path string, force bool, write func(io.Writer) error) error {
	flags := os.O_WRONLY | os.O_CREATE | os.O_EXCL
	if force {
		flags = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	}

	file, err := os.OpenFile(path, flags, 0o600) // #nosec G304 -- the path is the user's own --output
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%s already exists: use --force to overwrite it, or --output to choose another file", path)
		}
		return fmt.Errorf("failed to create %s: %w", path, err)
	}

	writeErr := write(file)
	closeErr := file.Close()
	if writeErr == nil && closeErr != nil {
		writeErr = fmt.Errorf("failed to write %s: %w", path, closeErr)
	}
	if writeErr != nil {
		_ = os.Remove(path)
		return writeErr
	}

	// O_TRUNC keeps the mode of a file that already existed, so a forced
	// overwrite still ends up readable by its owner only.
	if err := os.Chmod(path, 0o600); err != nil {
		return fmt.Errorf("failed to restrict the permissions of %s: %w", path, err)
	}
	return nil
}
