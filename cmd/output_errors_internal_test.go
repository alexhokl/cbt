package cmd

import (
	"errors"
	"io"
	"testing"

	"github.com/alexhokl/cbt/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// errWriteFailed is returned by failingWriter once its budget is spent.
var errWriteFailed = errors.New("write failed")

// failingWriter accepts a number of writes and fails every write after them,
// standing in for a closed pipe or a full disk.
type failingWriter struct {
	remaining int
	failed    bool
}

func (w *failingWriter) Write(p []byte) (int, error) {
	if w.remaining == 0 {
		w.failed = true
		return 0, errWriteFailed
	}
	w.remaining--
	return len(p), nil
}

func uint32Ptr(value uint32) *uint32 {
	return &value
}

// sampleThoughtRecord returns a challenged record with every column written,
// so the writers take every branch.
func sampleThoughtRecord() *proto.ThoughtRecord {
	return &proto.ThoughtRecord{
		Id:                     1,
		Event:                  "a meeting was moved without telling me",
		OccurredAt:             timestamppb.New(referenceNow),
		AlternativeView:        "the organiser was rushed",
		EvidenceForAlternative: "the invite went out at midnight",
		FeelingsNow:            "calmer",
		ChallengedAt:           timestamppb.New(referenceNow),
		CreatedAt:              timestamppb.New(referenceNow),
		Thoughts: []*proto.NegativeThought{
			{Id: 1, Body: "they do not think my input matters", IsHot: true, Evidence: "nobody asked me",
				Biases: []*proto.CognitiveBias{{Id: 1, Name: "mind-reading"}}, BeliefAfter: int32Ptr(30)},
			{Id: 2, Body: "I will be left out", ParentId: uint32Ptr(1), IsFactual: true},
		},
		Feelings: []*proto.Feeling{{Id: 1, Name: "anxious", IntensityBefore: int32Ptr(70), IntensityAfter: int32Ptr(40)}},
	}
}

func sampleMapOfWorry(id uint32, derivedFrom *uint32) *proto.MapOfWorry {
	return &proto.MapOfWorry{
		Id:                    id,
		Event:                 "my manager wants a word",
		OccurredAt:            timestamppb.New(referenceNow),
		Thoughts:              "I am about to be let go",
		WhatTheseThoughtsMean: "I am not good enough",
		PhysicalSensations:    "tight chest",
		ResultantBehaviour:    "rehearsed the conversation",
		DerivedFromId:         derivedFrom,
		CreatedAt:             timestamppb.New(referenceNow),
		Feelings:              []*proto.Feeling{{Id: 1, Name: "afraid", IntensityBefore: int32Ptr(80)}},
	}
}

func sampleExperiment() *proto.BehaviouralExperiment {
	return &proto.BehaviouralExperiment{
		Id:          1,
		Plan:        "speak up first in the standup",
		OccurredAt:  timestamppb.New(referenceNow),
		Prediction:  "everyone will think it is a stupid point",
		Outcome:     "two people agreed",
		Learned:     "people listen",
		BuildOn:     "speak up again on Friday",
		CompletedAt: timestamppb.New(referenceNow),
		CreatedAt:   timestamppb.New(referenceNow),
		Feelings:    []*proto.Feeling{{Id: 1, Name: "nervous", IntensityBefore: int32Ptr(75), IntensityAfter: int32Ptr(30)}},
	}
}

func sampleDataLog() *proto.PositiveDataLog {
	return &proto.PositiveDataLog{
		Id:                1,
		Belief:            "I am useless at my job",
		AlternativeBelief: "I do most of my job well",
		CreatedAt:         timestamppb.New(referenceNow),
		UpdatedAt:         timestamppb.New(referenceNow),
		Evidence: []*proto.DataLogEvidence{
			{Id: 1, Body: "shipped the release on time", NotedAt: timestamppb.New(referenceNow), CreatedAt: timestamppb.New(referenceNow)},
		},
		Ratings: []*proto.BeliefRating{
			{Id: 1, RatedAt: timestamppb.New(referenceNow), BeliefPercent: int32Ptr(80), AlternativePercent: int32Ptr(20)},
			{Id: 2, RatedAt: timestamppb.New(referenceNow), BeliefPercent: int32Ptr(60)},
		},
	}
}

func sampleFormulation() *proto.Formulation {
	return &proto.Formulation{
		Id:               1,
		EarlyExperiences: "praised only for top marks",
		Beliefs:          "I am only worth something when I achieve",
		Assumptions:      "if I fail people will leave",
		RulesForLiving:   "never make a mistake",
		Events:           "a performance review",
		Thoughts:         "I am a fraud",
		Behaviours:       "overworking",
		CreatedAt:        timestamppb.New(referenceNow),
		UpdatedAt:        timestamppb.New(referenceNow),
	}
}

func TestWritersReportEveryWriteFailure(t *testing.T) {
	writers := []struct {
		name  string
		write func(io.Writer) error
	}{
		{"thought record table", func(w io.Writer) error {
			return writeThoughtRecordTable(w, []*proto.ThoughtRecord{sampleThoughtRecord()})
		}},
		{"map of worry table", func(w io.Writer) error {
			return writeMapOfWorryTable(w, []*proto.MapOfWorry{sampleMapOfWorry(1, nil)})
		}},
		{"experiment table", func(w io.Writer) error {
			return writeBehaviouralExperimentTable(w, []*proto.BehaviouralExperiment{sampleExperiment()})
		}},
		{"data log table", func(w io.Writer) error {
			return writePositiveDataLogTable(w, []*proto.PositiveDataLog{sampleDataLog()})
		}},
		{"formulation table", func(w io.Writer) error {
			return writeFormulationTable(w, []*proto.Formulation{sampleFormulation()})
		}},
		{"bias table", func(w io.Writer) error {
			return writeBiasTable(w, []*proto.CognitiveBias{{Id: 1, Name: "mind-reading", IsBuiltin: true}, {Id: 10, Name: "comparing"}})
		}},
		{"thought record line", func(w io.Writer) error { return writeThoughtRecordLine(w, sampleThoughtRecord()) }},
		{"map of worry line", func(w io.Writer) error { return writeMapOfWorryLine(w, sampleMapOfWorry(2, uint32Ptr(1))) }},
		{"experiment line", func(w io.Writer) error { return writeBehaviouralExperimentLine(w, sampleExperiment()) }},
		{"data log line", func(w io.Writer) error { return writePositiveDataLogLine(w, sampleDataLog()) }},
		{"formulation line", func(w io.Writer) error { return writeFormulationLine(w, sampleFormulation()) }},
		{"deleted", func(w io.Writer) error { return writeDeleted(w, "thought record", 1) }},
		{"thought record detail", func(w io.Writer) error { return writeThoughtRecordDetail(w, sampleThoughtRecord()) }},
		{"map contrast", func(w io.Writer) error {
			return writeMapContrast(w, &proto.GetMapOfWorryResponse{
				Map:          sampleMapOfWorry(2, uint32Ptr(1)),
				DerivedFrom:  sampleMapOfWorry(1, nil),
				Alternatives: []*proto.MapOfWorry{sampleMapOfWorry(3, uint32Ptr(2))},
			})
		}},
		{"experiment detail", func(w io.Writer) error { return writeBehaviouralExperimentDetail(w, sampleExperiment()) }},
		{"data log detail", func(w io.Writer) error { return writePositiveDataLogDetail(w, sampleDataLog()) }},
		{"formulation detail", func(w io.Writer) error { return writeFormulationDetail(w, sampleFormulation()) }},
		{"report markdown", func(w io.Writer) error {
			return writeReportMarkdown(w, &report{
				thoughtRecords: []*proto.ThoughtRecord{sampleThoughtRecord()},
				mapsOfWorry:    []*proto.MapOfWorry{sampleMapOfWorry(1, nil)},
				experiments:    []*proto.BehaviouralExperiment{sampleExperiment()},
				dataLogs:       []*proto.PositiveDataLog{sampleDataLog()},
				formulations:   []*proto.Formulation{sampleFormulation()},
			}, reportFilter{sections: []reportSection{sectionThoughtRecords}}, referenceNow)
		}},
	}

	for _, writer := range writers {
		t.Run(writer.name, func(t *testing.T) {
			// Fail the first write, then the second, and so on until the
			// writer gets through: every failure along the way must reach
			// the caller, or a command would report success with its output
			// cut short.
			for budget := 0; budget < 1000; budget++ {
				w := &failingWriter{remaining: budget}
				err := writer.write(w)
				if !w.failed {
					if err != nil {
						t.Fatalf("expected success once every write succeeds but got %v", err)
					}
					return
				}
				if !errors.Is(err, errWriteFailed) {
					t.Fatalf("write %d failed but the writer returned %v", budget+1, err)
				}
			}
			t.Fatal("the writer never completed")
		})
	}
}
