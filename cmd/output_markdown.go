package cmd

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/alexhokl/cbt/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// reportTimeLayout is how dates and times appear in a report, as in get.
const reportTimeLayout = "2006-01-02 15:04"

// writeReportMarkdown renders a report as one markdown document: a header
// saying what was selected, a list of contents, then one section per exercise
// with its records oldest first.
//
// What the user wrote is reproduced verbatim, column by column, under the
// exercise's own wording. Nothing is summarised or derived from it: the
// counts in the contents are the only numbers the report adds. Empty columns
// and empty sections are left out, as in get.
//
// The document is assembled in memory and written at once, so a failure
// leaves the caller with an error rather than half a report.
func writeReportMarkdown(out io.Writer, r *report, filter reportFilter, generatedAt time.Time) error {
	var b strings.Builder

	b.WriteString("# CBT journal\n\n")
	fmt.Fprintf(&b, "- Generated: %s\n", generatedAt.Local().Format(reportTimeLayout))
	fmt.Fprintf(&b, "- Period: %s\n", reportPeriod(filter))
	titles := make([]string, 0, len(filter.sections))
	for _, s := range reportSections {
		if filter.includes(s.section) {
			titles = append(titles, strings.ToLower(s.title))
		}
	}
	fmt.Fprintf(&b, "- Exercises: %s\n", strings.Join(titles, ", "))
	if filter.search != "" {
		fmt.Fprintf(&b, "- Containing: \"%s\"\n", inlineMarkdown(filter.search))
	}
	b.WriteString("\n")

	counts := map[reportSection]int{
		sectionThoughtRecords: len(r.thoughtRecords),
		sectionMapsOfWorry:    len(r.mapsOfWorry),
		sectionExperiments:    len(r.experiments),
		sectionDataLogs:       len(r.dataLogs),
		sectionFormulations:   len(r.formulations),
	}
	total := 0
	for _, count := range counts {
		total += count
	}

	if total == 0 {
		b.WriteString("No records match.\n")
	} else {
		b.WriteString("## Contents\n\n")
		for _, s := range reportSections {
			if counts[s.section] > 0 {
				fmt.Fprintf(&b, "- [%s](#%s) (%d)\n", s.title, strings.ReplaceAll(strings.ToLower(s.title), " ", "-"), counts[s.section])
			}
		}
		b.WriteString("\n")
	}

	if len(r.thoughtRecords) > 0 {
		b.WriteString("## Thought records\n\n")
		for i, record := range r.thoughtRecords {
			// A rule between records keeps each one visibly apart; a record
			// has several labelled blocks and they would otherwise run on
			// into the next record's heading.
			if i > 0 {
				b.WriteString("---\n\n")
			}
			writeThoughtRecordMarkdown(&b, record)
		}
	}
	if len(r.mapsOfWorry) > 0 {
		b.WriteString("## Maps of worry\n\n")
		for _, mapOfWorry := range r.mapsOfWorry {
			writeMapOfWorryMarkdown(&b, mapOfWorry)
		}
	}
	if len(r.experiments) > 0 {
		b.WriteString("## Behavioural experiments\n\n")
		for _, experiment := range r.experiments {
			writeBehaviouralExperimentMarkdown(&b, experiment)
		}
	}
	if len(r.dataLogs) > 0 {
		b.WriteString("## Positive data logs\n\n")
		for _, log := range r.dataLogs {
			writePositiveDataLogMarkdown(&b, log)
		}
	}
	if len(r.formulations) > 0 {
		b.WriteString("## Formulations\n\n")
		for _, formulation := range r.formulations {
			writeFormulationMarkdown(&b, formulation)
		}
	}

	if _, err := io.WriteString(out, b.String()); err != nil {
		return fmt.Errorf("failed to write output: %w", err)
	}
	return nil
}

// reportPeriod describes the date window of a report.
func reportPeriod(filter reportFilter) string {
	switch {
	case filter.since != nil && filter.until != nil:
		return fmt.Sprintf("%s to %s", filter.since.Local().Format(reportTimeLayout), filter.until.Local().Format(reportTimeLayout))
	case filter.since != nil:
		return fmt.Sprintf("from %s", filter.since.Local().Format(reportTimeLayout))
	case filter.until != nil:
		return fmt.Sprintf("up to %s", filter.until.Local().Format(reportTimeLayout))
	default:
		return "all records"
	}
}

// recordHeadingTime is the time shown in a record's heading: when the event
// happened, or when the record was written where the user did not say,
// formatted with the given layout.
func recordHeadingTime(occurredAt, createdAt *timestamppb.Timestamp, layout string) string {
	if occurredAt != nil {
		return occurredAt.AsTime().Local().Format(layout)
	}
	return "written " + createdAt.AsTime().Local().Format(layout)
}

func writeThoughtRecordMarkdown(b *strings.Builder, record *proto.ThoughtRecord) {
	status := "not yet challenged"
	if record.ChallengedAt != nil {
		status = "challenged " + record.GetChallengedAt().AsTime().Local().Format(time.DateOnly)
	}
	// A thought record is dated by its day only.
	fmt.Fprintf(b, "### Thought record %d · %s (%s)\n\n", record.GetId(), recordHeadingTime(record.GetOccurredAt(), record.GetCreatedAt(), time.DateOnly), status)

	writeMarkdownQuote(b, "Event", record.GetEvent())

	if len(record.GetThoughts()) > 0 {
		b.WriteString("**Negative thoughts**\n\n")
		for _, thought := range record.GetThoughts() {
			line := inlineMarkdown(thought.GetBody())
			if thought.GetIsHot() {
				line += " **(hot thought)**"
			}
			fmt.Fprintf(b, "- %s\n", line)
			if evidence := strings.TrimSpace(thought.GetEvidence()); evidence != "" {
				fmt.Fprintf(b, "  - What evidence do you have that supports this thought? %s\n", inlineMarkdown(evidence))
			}
			// A thought is never both distorted and accurate.
			switch {
			case len(thought.GetBiases()) > 0:
				names := make([]string, 0, len(thought.GetBiases()))
				for _, bias := range thought.GetBiases() {
					names = append(names, inlineMarkdown(bias.GetName()))
				}
				fmt.Fprintf(b, "  - Cognitive biases: %s\n", strings.Join(names, ", "))
			case thought.GetIsFactual():
				b.WriteString("  - Judged factual\n")
			}
			if thought.BeliefAfter != nil {
				fmt.Fprintf(b, "  - Still believe: %d%%\n", thought.GetBeliefAfter())
			}
		}
		b.WriteString("\n")
	}

	writeFeelingTable(b, "Negative feelings", "Before", "After", record.GetFeelings())

	writeMarkdownField(b, "Is there any other way I can look at this?", record.GetAlternativeView())
	writeMarkdownField(b, "What evidence do you have to support this alternative view?", record.GetEvidenceForAlternative())
	writeMarkdownField(b, "How much do you still believe your initial thoughts? How do you feel now?", record.GetFeelingsNow())
}

func writeMapOfWorryMarkdown(b *strings.Builder, mapOfWorry *proto.MapOfWorry) {
	heading := fmt.Sprintf("### Map of worry %d · %s", mapOfWorry.GetId(), recordHeadingTime(mapOfWorry.GetOccurredAt(), mapOfWorry.GetCreatedAt(), reportTimeLayout))
	if mapOfWorry.DerivedFromId != nil {
		heading += fmt.Sprintf(" (alternative to map of worry %d)", mapOfWorry.GetDerivedFromId())
	}
	b.WriteString(heading)
	b.WriteString("\n\n")

	writeMarkdownField(b, "Event", mapOfWorry.GetEvent())
	writeMarkdownField(b, "Thoughts", mapOfWorry.GetThoughts())
	writeMarkdownField(b, "What these thoughts mean", mapOfWorry.GetWhatTheseThoughtsMean())
	writeMarkdownField(b, "Physical sensations", mapOfWorry.GetPhysicalSensations())
	writeFeelingTable(b, "Feelings", "Intensity", "", mapOfWorry.GetFeelings())
	writeMarkdownField(b, "Resultant behaviour", mapOfWorry.GetResultantBehaviour())
}

func writeBehaviouralExperimentMarkdown(b *strings.Builder, experiment *proto.BehaviouralExperiment) {
	status := "not yet completed"
	if experiment.CompletedAt != nil {
		status = "completed " + experiment.GetCompletedAt().AsTime().Local().Format(time.DateOnly)
	}
	fmt.Fprintf(b, "### Behavioural experiment %d · %s (%s)\n\n", experiment.GetId(), recordHeadingTime(experiment.GetOccurredAt(), experiment.GetCreatedAt(), reportTimeLayout), status)

	writeMarkdownField(b, "What are you going to try?", experiment.GetPlan())
	writeMarkdownField(b, "What do you predict will happen and how will you feel?", experiment.GetPrediction())
	writeFeelingTable(b, "Feelings", "Predicted", "Actually felt", experiment.GetFeelings())
	writeMarkdownField(b, "What actually happened?", experiment.GetOutcome())
	writeMarkdownField(b, "What have you learned from this?", experiment.GetLearned())
	writeMarkdownField(b, "How can you build on this?", experiment.GetBuildOn())
}

func writePositiveDataLogMarkdown(b *strings.Builder, log *proto.PositiveDataLog) {
	fmt.Fprintf(b, "### Positive data log %d · started %s\n\n", log.GetId(), log.GetCreatedAt().AsTime().Local().Format(reportTimeLayout))

	writeMarkdownField(b, "Self-critical belief", log.GetBelief())
	writeMarkdownField(b, "Alternative belief", log.GetAlternativeBelief())

	if len(log.GetRatings()) > 0 {
		b.WriteString("**How strongly I believe this**\n\n")
		b.WriteString("| Date | Self-critical belief | Alternative belief |\n")
		b.WriteString("| --- | --- | --- |\n")
		for _, rating := range log.GetRatings() {
			// A belief left unrated at a sitting is shown as "-", not zero.
			belief, alternative := "-", "-"
			if rating.BeliefPercent != nil {
				belief = fmt.Sprintf("%d%%", rating.GetBeliefPercent())
			}
			if rating.AlternativePercent != nil {
				alternative = fmt.Sprintf("%d%%", rating.GetAlternativePercent())
			}
			fmt.Fprintf(b, "| %s | %s | %s |\n", rating.GetRatedAt().AsTime().Local().Format(reportTimeLayout), belief, alternative)
		}
		b.WriteString("\n")
	}

	if len(log.GetEvidence()) > 0 {
		b.WriteString("**Evidence to support the alternative belief and weaken the old belief**\n\n")
		for _, evidence := range log.GetEvidence() {
			when := "written " + evidence.GetCreatedAt().AsTime().Local().Format(time.DateOnly)
			if evidence.NotedAt != nil {
				when = evidence.GetNotedAt().AsTime().Local().Format(time.DateOnly)
			}
			fmt.Fprintf(b, "- %s: %s\n", when, inlineMarkdown(evidence.GetBody()))
		}
		b.WriteString("\n")
	}
}

func writeFormulationMarkdown(b *strings.Builder, formulation *proto.Formulation) {
	heading := fmt.Sprintf("### Formulation %d · written %s", formulation.GetId(), formulation.GetCreatedAt().AsTime().Local().Format(reportTimeLayout))
	if updated := formulation.GetUpdatedAt().AsTime(); updated.After(formulation.GetCreatedAt().AsTime().Add(time.Minute)) {
		heading += fmt.Sprintf(" (last changed %s)", updated.Local().Format(reportTimeLayout))
	}
	b.WriteString(heading)
	b.WriteString("\n\n")

	for _, column := range formulationColumns {
		writeMarkdownField(b, column.usage, column.value(formulation))
	}
}

// writeFeelingTable renders feelings with their ratings. afterHeader is empty
// where the exercise rates a feeling once. An absent rating is shown as "-",
// not as zero.
func writeFeelingTable(b *strings.Builder, title, beforeHeader, afterHeader string, feelings []*proto.Feeling) {
	if len(feelings) == 0 {
		return
	}

	fmt.Fprintf(b, "**%s**\n\n", title)
	if afterHeader == "" {
		fmt.Fprintf(b, "| Feeling | %s |\n| --- | --- |\n", beforeHeader)
	} else {
		fmt.Fprintf(b, "| Feeling | %s | %s |\n| --- | --- | --- |\n", beforeHeader, afterHeader)
	}

	for _, feeling := range feelings {
		before, after := "-", "-"
		if feeling.IntensityBefore != nil {
			before = fmt.Sprintf("%d%%", feeling.GetIntensityBefore())
		}
		if feeling.IntensityAfter != nil {
			after = fmt.Sprintf("%d%%", feeling.GetIntensityAfter())
		}
		name := tableCellMarkdown(feeling.GetName())
		if afterHeader == "" {
			fmt.Fprintf(b, "| %s | %s |\n", name, before)
		} else {
			fmt.Fprintf(b, "| %s | %s | %s |\n", name, before, after)
		}
	}
	b.WriteString("\n")
}

// writeMarkdownField renders one labelled column as a bold label followed by
// the text as written. An empty column produces nothing.
func writeMarkdownField(b *strings.Builder, label, value string) {
	prose := proseMarkdown(value)
	if prose == "" {
		return
	}
	fmt.Fprintf(b, "**%s**\n\n%s\n\n", label, prose)
}

// writeMarkdownQuote renders one labelled column like writeMarkdownField, but
// as a block quote, so the text stands apart from the labels around it. Every
// paragraph is quoted, with a quoted blank line between them, so a column
// written over several lines stays one quote.
func writeMarkdownQuote(b *strings.Builder, label, value string) {
	prose := proseMarkdown(value)
	if prose == "" {
		return
	}
	quoted := "> " + strings.ReplaceAll(prose, "\n\n", "\n>\n> ")
	fmt.Fprintf(b, "**%s**\n\n%s\n\n", label, quoted)
}

// proseMarkdown keeps what the user wrote, line by line, as paragraphs. Each
// line is escaped only as far as needed for it to read as text rather than
// as markdown structure.
func proseMarkdown(value string) string {
	var paragraphs []string
	for line := range strings.SplitSeq(value, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		paragraphs = append(paragraphs, escapeMarkdownLine(escapeMarkdownHTML(line)))
	}
	return strings.Join(paragraphs, "\n\n")
}

// inlineMarkdown renders text that sits on one line, such as a list item,
// collapsing its line breaks.
func inlineMarkdown(value string) string {
	collapsed := strings.Join(strings.Fields(value), " ")
	return escapeMarkdownLine(escapeMarkdownHTML(collapsed))
}

// tableCellMarkdown renders text inside a table cell, where a pipe would end
// the cell.
func tableCellMarkdown(value string) string {
	return strings.ReplaceAll(inlineMarkdown(value), "|", `\|`)
}

// escapeMarkdownHTML stops an angle bracket in the text being read as an HTML
// tag, which a renderer would hide.
func escapeMarkdownHTML(value string) string {
	return strings.ReplaceAll(value, "<", `\<`)
}

// escapeMarkdownLine stops a line that happens to begin like markdown
// structure — a heading, a quote, a list item, a rule, a table row or a code
// fence — from being rendered as one. Anything else is left as written.
func escapeMarkdownLine(line string) string {
	if line == "" {
		return line
	}

	switch line[0] {
	case '#', '>', '|', '`', '~':
		return `\` + line
	case '-', '+', '*', '=', '_':
		if len(line) == 1 || line[1] == ' ' || strings.Trim(line, string(line[0])+" ") == "" {
			return `\` + line
		}
		return line
	}

	digits := 0
	for digits < len(line) && line[digits] >= '0' && line[digits] <= '9' {
		digits++
	}
	if digits > 0 && digits < len(line) && (line[digits] == '.' || line[digits] == ')') {
		return line[:digits] + `\` + line[digits:]
	}

	return line
}
