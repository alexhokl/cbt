package cmd

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alexhokl/cbt/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestBuildReportFilterResolvesTypes(t *testing.T) {
	all := []reportSection{sectionThoughtRecords, sectionMapsOfWorry, sectionExperiments, sectionDataLogs, sectionFormulations}

	tests := []struct {
		name  string
		types []string
		want  []reportSection
	}{
		{"none means every exercise", nil, all},
		{"canonical names", []string{"formulation", "thought-record"}, []reportSection{sectionThoughtRecords, sectionFormulations}},
		{"aliases and plurals", []string{"trs", "map", "be", "pdl", "fms"}, all},
		{"case and spaces", []string{" Data-Logs "}, []reportSection{sectionDataLogs}},
		{"duplicates collapse", []string{"tr", "thought-record", "records"}, []reportSection{sectionThoughtRecords}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			filter, err := buildReportFilter(reportOptions{Types: test.types}, referenceNow)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(filter.sections, test.want) {
				t.Errorf("expected %v but got %v", test.want, filter.sections)
			}
		})
	}
}

func TestBuildReportFilterRejectsBadValues(t *testing.T) {
	tests := []struct {
		name string
		opts reportOptions
		want string
	}{
		{"unknown type", reportOptions{Types: []string{"diary"}}, "unknown --type \"diary\""},
		{"empty type", reportOptions{Types: []string{" "}}, "without a value"},
		{"bad since", reportOptions{Since: "last tuesday"}, "invalid --since"},
		{"bad until", reportOptions{Until: "soon"}, "invalid --until"},
		{"until before since", reportOptions{Since: "2026-09-20", Until: "2026-09-10"}, "is before --since"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := buildReportFilter(test.opts, referenceNow)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("expected an error containing %q but got %v", test.want, err)
			}
		})
	}
}

func TestBuildReportFilterDatesAndOutput(t *testing.T) {
	filter, err := buildReportFilter(reportOptions{Since: "7d", Until: "2026-09-27", Search: " train "}, referenceNow)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantSince := referenceNow.AddDate(0, 0, -7)
	if filter.since == nil || !filter.since.Equal(wantSince) {
		t.Errorf("expected since %v but got %v", wantSince, filter.since)
	}
	// A bare date includes the whole of that day.
	wantUntil := time.Date(2026, 9, 28, 0, 0, 0, 0, time.Local).Add(-time.Nanosecond)
	if filter.until == nil || !filter.until.Equal(wantUntil) {
		t.Errorf("expected until %v but got %v", wantUntil, filter.until)
	}
	if filter.search != "train" {
		t.Errorf("expected the search to be trimmed but got %q", filter.search)
	}
	if filter.output != "cbt_report_2026-09-27.md" {
		t.Errorf("expected the default file name but got %q", filter.output)
	}

	// An instant is kept as it is.
	filter, err = buildReportFilter(reportOptions{Until: "2026-09-27 09:00", Output: "-"}, referenceNow)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := time.Date(2026, 9, 27, 9, 0, 0, 0, time.Local); !filter.until.Equal(want) {
		t.Errorf("expected until %v but got %v", want, filter.until)
	}
	if filter.output != "-" {
		t.Errorf("expected standard output but got %q", filter.output)
	}

	filter, err = buildReportFilter(reportOptions{Until: "yesterday"}, referenceNow)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := time.Date(2026, 9, 27, 0, 0, 0, 0, time.Local).Add(-time.Nanosecond); !filter.until.Equal(want) {
		t.Errorf("expected until the end of yesterday but got %v", filter.until)
	}
}

func TestSelectReportAppliesTheWindowAndOrdersOldestFirst(t *testing.T) {
	day := func(d int) *timestamppb.Timestamp {
		return timestamppb.New(time.Date(2026, 9, d, 12, 0, 0, 0, time.Local))
	}
	since := time.Date(2026, 9, 10, 0, 0, 0, 0, time.Local)
	until := time.Date(2026, 9, 20, 0, 0, 0, 0, time.Local)
	filter := reportFilter{sections: []reportSection{sectionThoughtRecords}, since: &since, until: &until}

	fetched := &report{
		// The server returns newest first and has already applied since.
		thoughtRecords: []*proto.ThoughtRecord{
			{Id: 3, Event: "after the window", OccurredAt: day(25), CreatedAt: day(25)},
			{Id: 2, Event: "written in the window", CreatedAt: day(15)},
			{Id: 1, Event: "happened in the window", OccurredAt: day(12), CreatedAt: day(26)},
		},
		dataLogs: []*proto.PositiveDataLog{
			{Id: 1, Belief: "rated in the window", CreatedAt: day(1), UpdatedAt: day(1),
				Ratings: []*proto.BeliefRating{{Id: 1, RatedAt: day(1)}, {Id: 2, RatedAt: day(14)}}},
			{Id: 2, Belief: "evidence noted in the window", CreatedAt: day(1), UpdatedAt: day(1),
				Evidence: []*proto.DataLogEvidence{{Id: 1, Body: "a row", NotedAt: day(11), CreatedAt: day(1)}}},
			{Id: 3, Belief: "untouched in the window", CreatedAt: day(1), UpdatedAt: day(2),
				Ratings: []*proto.BeliefRating{{Id: 3, RatedAt: day(25)}}},
		},
		formulations: []*proto.Formulation{
			{Id: 2, Beliefs: "changed in the window", CreatedAt: day(1), UpdatedAt: day(18)},
			{Id: 1, Beliefs: "written before", CreatedAt: day(1), UpdatedAt: day(2)},
		},
	}

	selected := selectReport(fetched, filter)

	var ids []uint32
	for _, record := range selected.thoughtRecords {
		ids = append(ids, record.GetId())
	}
	if !reflect.DeepEqual(ids, []uint32{1, 2}) {
		t.Errorf("expected thought records 1 then 2 but got %v", ids)
	}

	ids = nil
	for _, log := range selected.dataLogs {
		ids = append(ids, log.GetId())
	}
	if !reflect.DeepEqual(ids, []uint32{1, 2}) {
		t.Errorf("expected data logs 1 and 2 but got %v", ids)
	}
	// A selected log is reported in full, including ratings outside the
	// window.
	if len(selected.dataLogs[0].GetRatings()) != 2 {
		t.Errorf("expected every rating to be kept but got %d", len(selected.dataLogs[0].GetRatings()))
	}

	if len(selected.formulations) != 1 || selected.formulations[0].GetId() != 2 {
		t.Errorf("expected only formulation 2 but got %v", selected.formulations)
	}
}

func TestWriteReportMarkdown(t *testing.T) {
	filter := reportFilter{
		sections: []reportSection{sectionThoughtRecords, sectionMapsOfWorry, sectionExperiments, sectionDataLogs, sectionFormulations},
	}
	r := &report{
		thoughtRecords: []*proto.ThoughtRecord{sampleThoughtRecord()},
		mapsOfWorry:    []*proto.MapOfWorry{sampleMapOfWorry(2, uint32Ptr(1))},
		experiments:    []*proto.BehaviouralExperiment{sampleExperiment()},
		dataLogs:       []*proto.PositiveDataLog{sampleDataLog()},
		formulations:   []*proto.Formulation{sampleFormulation()},
	}

	var out bytes.Buffer
	if err := writeReportMarkdown(&out, r, filter, referenceNow); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := out.String()

	assertContains(t, got,
		"# CBT journal",
		"- Period: all records",
		"- [Thought records](#thought-records) (1)",
		"- [Formulations](#formulations) (1)",
		"### Thought record 1 · 2026-09-27 (challenged 2026-09-27)",
		"**Event**\n\n> a meeting was moved without telling me\n\n",
		"- they do not think my input matters **(hot thought)**",
		"  - What evidence do you have that supports this thought? nobody asked me",
		"  - Cognitive biases: mind-reading",
		"  - Still believe: 30%",
		"  - Judged factual",
		"| Feeling | Before | After |",
		"| anxious | 70% | 40% |",
		"**Is there any other way I can look at this?**\n\nthe organiser was rushed",
		"### Map of worry 2 · 2026-09-27 14:30 (alternative to map of worry 1)",
		"| afraid | 80% |",
		"**Resultant behaviour**\n\nrehearsed the conversation",
		"### Behavioural experiment 1 · 2026-09-27 14:30 (completed 2026-09-27)",
		"| Feeling | Predicted | Actually felt |",
		"| nervous | 75% | 30% |",
		"**How can you build on this?**\n\nspeak up again on Friday",
		"### Positive data log 1 · started 2026-09-27 14:30",
		"| 2026-09-27 14:30 | 80% | 20% |",
		"| 2026-09-27 14:30 | 60% | - |",
		"- 2026-09-27: shipped the release on time",
		"### Formulation 1 · written 2026-09-27 14:30",
		"**Rules for living**\n\nnever make a mistake",
	)
	// The order of the document follows the exercises.
	if strings.Index(got, "## Thought records") > strings.Index(got, "## Formulations") {
		t.Error("expected thought records before formulations")
	}
}

func TestWriteReportMarkdownOmitsEmptyColumnsAndSections(t *testing.T) {
	since := time.Date(2026, 9, 1, 0, 0, 0, 0, time.Local)
	filter := reportFilter{sections: []reportSection{sectionThoughtRecords, sectionDataLogs}, since: &since, search: "train"}
	r := &report{thoughtRecords: []*proto.ThoughtRecord{
		{Id: 4, Event: "the train was cancelled", CreatedAt: timestamppb.New(referenceNow)},
	}}

	var out bytes.Buffer
	if err := writeReportMarkdown(&out, r, filter, referenceNow); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := out.String()

	assertContains(t, got,
		"- Period: from 2026-09-01 00:00",
		"- Exercises: thought records, positive data logs",
		"- Containing: \"train\"",
		"### Thought record 4 · written 2026-09-27 (not yet challenged)",
	)
	assertNotContains(t, got, "Negative thoughts", "Negative feelings", "alternative view", "## Positive data logs", "(#positive-data-logs)")

	out.Reset()
	if err := writeReportMarkdown(&out, &report{}, filter, referenceNow); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertContains(t, out.String(), "No records match.")
	assertNotContains(t, out.String(), "## Contents")
}

func TestWriteReportMarkdownSeparatesThoughtRecords(t *testing.T) {
	filter := reportFilter{sections: []reportSection{sectionThoughtRecords}}
	r := &report{thoughtRecords: []*proto.ThoughtRecord{
		{Id: 1, Event: "a meeting was moved without telling me", CreatedAt: timestamppb.New(referenceNow)},
		{Id: 2, Event: "the train was cancelled", CreatedAt: timestamppb.New(referenceNow)},
	}}

	var out bytes.Buffer
	if err := writeReportMarkdown(&out, r, filter, referenceNow); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := out.String()

	assertContains(t, got, "> a meeting was moved without telling me\n\n---\n\n### Thought record 2")
	// The rule separates records; it does not open the section.
	if strings.Count(got, "\n---\n") != 1 {
		t.Errorf("expected exactly one rule between two records but got:\n%s", got)
	}
	assertNotContains(t, got, "## Thought records\n\n---")
}

func TestWriteMarkdownQuote(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{"one line", "the train was cancelled", "**Event**\n\n> the train was cancelled\n\n"},
		{"several paragraphs stay one quote", "the train was cancelled\n\nthe next one was full",
			"**Event**\n\n> the train was cancelled\n>\n> the next one was full\n\n"},
		{"a leading marker is still escaped", "> not nested", "**Event**\n\n> \\> not nested\n\n"},
		{"empty is omitted", "  ", ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var b strings.Builder
			writeMarkdownQuote(&b, "Event", test.value)
			if got := b.String(); got != test.want {
				t.Errorf("expected %q but got %q", test.want, got)
			}
		})
	}
}

func TestMarkdownEscaping(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"an ordinary sentence", "an ordinary sentence"},
		{"# not a heading", `\# not a heading`},
		{"> not a quote", `\> not a quote`},
		{"- not a list", `\- not a list`},
		{"---", `\---`},
		{"-5 degrees outside", "-5 degrees outside"},
		{"*really* late", "*really* late"},
		{"1. not a numbered list", `1\. not a numbered list`},
		{"10) not either", `10\) not either`},
		{"3 trains late", "3 trains late"},
		{"| not a table", `\| not a table`},
		{"```", "\\```"},
		{"a <b> tag", `a \<b> tag`},
	}
	for _, test := range tests {
		if got := inlineMarkdown(test.in); got != test.want {
			t.Errorf("inlineMarkdown(%q) = %q, want %q", test.in, got, test.want)
		}
	}

	if got := proseMarkdown("  first line\n\n# second line  \n"); got != "first line\n\n\\# second line" {
		t.Errorf("unexpected prose %q", got)
	}
	if got := tableCellMarkdown("calm | tired"); got != `calm \| tired` {
		t.Errorf("unexpected cell %q", got)
	}
}

func TestWriteReportFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "report.md")
	write := func(content string) func(w io.Writer) error {
		return func(w io.Writer) error {
			_, err := io.WriteString(w, content)
			return err
		}
	}

	if err := writeReportFile(path, false, write("first")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertFile(t, path, "first")

	if err := writeReportFile(path, false, write("second")); err == nil || !strings.Contains(err.Error(), "--force") {
		t.Errorf("expected an existing file to be refused but got %v", err)
	}
	assertFile(t, path, "first")

	// A forced overwrite still leaves the file readable by its owner only.
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeReportFile(path, true, write("second")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertFile(t, path, "second")

	failed := filepath.Join(dir, "failed.md")
	if err := writeReportFile(failed, false, func(io.Writer) error { return errWriteFailed }); err == nil {
		t.Error("expected the write failure to be reported")
	}
	if _, err := os.Stat(failed); !os.IsNotExist(err) {
		t.Errorf("expected a failed report to be removed but got %v", err)
	}
}

// assertFile checks the content of a report file and that only its owner can
// read it.
func assertFile(t *testing.T, path, want string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("expected %s to exist: %v", path, err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Errorf("expected mode 0600 but got %o", mode)
	}
	content, err := os.ReadFile(path) // #nosec G304 -- a path in the test's temporary directory
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != want {
		t.Errorf("expected %q but got %q", want, content)
	}
}

func TestReportCommandEndToEnd(t *testing.T) {
	service := startTestService(t)

	service.mustRun(t, "create", "thought-record", "a meeting was moved without telling me",
		"--at", "2026-09-20",
		"--hot-thought", "they do not think my input matters",
		"--bias", "mind-reading",
		"--feeling", "anxious=70")
	service.mustRun(t, "create", "thought-record", "the train was cancelled", "--at", "2026-09-25")
	service.mustRun(t, "create", "map-of-worry", "my manager wants a word", "--at", "2026-09-21", "--behaviour", "rehearsed the conversation")
	service.mustRun(t, "create", "experiment", "speak up first in the standup", "--at", "2026-09-22")
	service.mustRun(t, "create", "data-log", "I am useless at my job", "--believe", "80", "--evidence", "shipped the release on time")
	service.mustRun(t, "create", "formulation", "--rules-for-living", "never make a mistake")

	path := filepath.Join(t.TempDir(), "report.md")
	out := service.mustRun(t, "report", "--output", path)
	assertContains(t, out, "wrote the report to "+path)

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("expected the report to be written: %v", err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Errorf("expected mode 0600 but got %o", mode)
	}
	content, err := os.ReadFile(path) // #nosec G304 -- a path in the test's temporary directory
	if err != nil {
		t.Fatal(err)
	}
	document := string(content)
	assertContains(t, document,
		"a meeting was moved without telling me",
		"they do not think my input matters **(hot thought)**",
		"the train was cancelled",
		"rehearsed the conversation",
		"speak up first in the standup",
		"I am useless at my job",
		"never make a mistake",
	)
	if strings.Index(document, "a meeting was moved") > strings.Index(document, "the train was cancelled") {
		t.Error("expected the records oldest first")
	}

	if _, err := service.run(t, "report", "--output", path); err == nil {
		t.Error("expected an existing report not to be overwritten without --force")
	}
	service.mustRun(t, "report", "--output", path, "--force", "--type", "formulation")
	content, err = os.ReadFile(path) // #nosec G304 -- a path in the test's temporary directory
	if err != nil {
		t.Fatal(err)
	}
	assertNotContains(t, string(content), "the train was cancelled")

	out = service.mustRun(t, "report", "--output", "-", "--type", "tr", "--since", "2026-09-19", "--until", "2026-09-20")
	assertContains(t, out, "## Thought records", "a meeting was moved without telling me")
	assertNotContains(t, out, "the train was cancelled", "## Maps of worry", "wrote the report")

	out = service.mustRun(t, "report", "-o", "-", "--search", "manager")
	assertContains(t, out, "my manager wants a word")
	assertNotContains(t, out, "a meeting was moved")

	if _, err := service.run(t, "report", "--type", "diary", "-o", "-"); err == nil {
		t.Error("expected an unknown type to be rejected")
	}
}
