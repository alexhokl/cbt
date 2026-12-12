package internal

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/alexhokl/cbt/database"
	"github.com/alexhokl/cbt/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func stringPtr(value string) *string {
	return &value
}

func TestMoreHandlersRejectAnUnauthenticatedContext(t *testing.T) {
	server := newTestServer(t)
	ctx := context.Background()

	// The handlers not covered by TestHandlersRejectAnUnauthenticatedContext.
	tests := []struct {
		name string
		run  func() error
	}{
		{"UpdateThoughtRecord", func() error {
			_, err := server.UpdateThoughtRecord(ctx, &proto.UpdateThoughtRecordRequest{Id: 1})
			return err
		}},
		{"GetMapOfWorry", func() error {
			_, err := server.GetMapOfWorry(ctx, &proto.GetMapOfWorryRequest{Id: 1})
			return err
		}},
		{"UpdateMapOfWorry", func() error {
			_, err := server.UpdateMapOfWorry(ctx, &proto.UpdateMapOfWorryRequest{Id: 1})
			return err
		}},
		{"DeleteMapOfWorry", func() error {
			_, err := server.DeleteMapOfWorry(ctx, &proto.DeleteMapOfWorryRequest{Id: 1})
			return err
		}},
		{"GetBehaviouralExperiment", func() error {
			_, err := server.GetBehaviouralExperiment(ctx, &proto.GetBehaviouralExperimentRequest{Id: 1})
			return err
		}},
		{"UpdateBehaviouralExperiment", func() error {
			_, err := server.UpdateBehaviouralExperiment(ctx, &proto.UpdateBehaviouralExperimentRequest{Id: 1})
			return err
		}},
		{"DeleteBehaviouralExperiment", func() error {
			_, err := server.DeleteBehaviouralExperiment(ctx, &proto.DeleteBehaviouralExperimentRequest{Id: 1})
			return err
		}},
		{"GetPositiveDataLog", func() error {
			_, err := server.GetPositiveDataLog(ctx, &proto.GetPositiveDataLogRequest{Id: 1})
			return err
		}},
		{"UpdatePositiveDataLog", func() error {
			_, err := server.UpdatePositiveDataLog(ctx, &proto.UpdatePositiveDataLogRequest{Id: 1})
			return err
		}},
		{"DeletePositiveDataLog", func() error {
			_, err := server.DeletePositiveDataLog(ctx, &proto.DeletePositiveDataLogRequest{Id: 1})
			return err
		}},
		{"DeleteDataLogEvidence", func() error {
			_, err := server.DeleteDataLogEvidence(ctx, &proto.DeleteDataLogEvidenceRequest{Id: 1})
			return err
		}},
		{"GetFormulation", func() error {
			_, err := server.GetFormulation(ctx, &proto.GetFormulationRequest{Id: 1})
			return err
		}},
		{"UpdateFormulation", func() error {
			_, err := server.UpdateFormulation(ctx, &proto.UpdateFormulationRequest{Id: 1})
			return err
		}},
		{"DeleteFormulation", func() error {
			_, err := server.DeleteFormulation(ctx, &proto.DeleteFormulationRequest{Id: 1})
			return err
		}},
		{"CreateBias", func() error {
			_, err := server.CreateBias(ctx, &proto.CreateBiasRequest{Name: "a bias"})
			return err
		}},
		{"RenameBias", func() error {
			_, err := server.RenameBias(ctx, &proto.RenameBiasRequest{Id: 1, Name: "a bias"})
			return err
		}},
		{"DeleteBias", func() error {
			_, err := server.DeleteBias(ctx, &proto.DeleteBiasRequest{Id: 1})
			return err
		}},
		{"AddThought", func() error {
			_, err := server.AddThought(ctx, &proto.AddThoughtRequest{RecordId: 1, Thought: &proto.ThoughtInput{Body: "a thought"}})
			return err
		}},
		{"UpdateThought", func() error {
			_, err := server.UpdateThought(ctx, &proto.UpdateThoughtRequest{Id: 1, Body: "a thought"})
			return err
		}},
		{"SetHotThought", func() error {
			_, err := server.SetHotThought(ctx, &proto.SetHotThoughtRequest{Id: 1})
			return err
		}},
		{"SetThoughtEvidence", func() error {
			_, err := server.SetThoughtEvidence(ctx, &proto.SetThoughtEvidenceRequest{Id: 1})
			return err
		}},
		{"DeleteThought", func() error {
			_, err := server.DeleteThought(ctx, &proto.DeleteThoughtRequest{Id: 1})
			return err
		}},
		{"AddFeeling", func() error {
			_, err := server.AddFeeling(ctx, &proto.AddFeelingRequest{RecordId: 1, Feeling: &proto.FeelingInput{Name: "sad"}})
			return err
		}},
		{"AddMapFeeling", func() error {
			_, err := server.AddMapFeeling(ctx, &proto.AddMapFeelingRequest{MapId: 1, Feeling: &proto.FeelingInput{Name: "sad"}})
			return err
		}},
		{"AddExperimentFeeling", func() error {
			_, err := server.AddExperimentFeeling(ctx, &proto.AddExperimentFeelingRequest{ExperimentId: 1, Feeling: &proto.FeelingInput{Name: "sad"}})
			return err
		}},
		{"DeleteFeeling", func() error {
			_, err := server.DeleteFeeling(ctx, &proto.DeleteFeelingRequest{Id: 1})
			return err
		}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if code := statusCode(test.run()); code != codes.Unauthenticated {
				t.Errorf("expected Unauthenticated but got %v", code)
			}
		})
	}
}

func TestMissingRecordsAreReportedAsNotFound(t *testing.T) {
	server := newTestServer(t)
	ctx := authenticatedContext()

	tests := []struct {
		name string
		run  func() error
	}{
		{"UpdateThoughtRecord", func() error {
			_, err := server.UpdateThoughtRecord(ctx, &proto.UpdateThoughtRecordRequest{Id: 99, Event: stringPtr("x")})
			return err
		}},
		{"DeleteThoughtRecord", func() error {
			_, err := server.DeleteThoughtRecord(ctx, &proto.DeleteThoughtRecordRequest{Id: 99})
			return err
		}},
		{"GetMapOfWorry", func() error {
			_, err := server.GetMapOfWorry(ctx, &proto.GetMapOfWorryRequest{Id: 99})
			return err
		}},
		{"UpdateMapOfWorry", func() error {
			_, err := server.UpdateMapOfWorry(ctx, &proto.UpdateMapOfWorryRequest{Id: 99, Event: stringPtr("x")})
			return err
		}},
		{"DeleteMapOfWorry", func() error {
			_, err := server.DeleteMapOfWorry(ctx, &proto.DeleteMapOfWorryRequest{Id: 99})
			return err
		}},
		{"GetBehaviouralExperiment", func() error {
			_, err := server.GetBehaviouralExperiment(ctx, &proto.GetBehaviouralExperimentRequest{Id: 99})
			return err
		}},
		{"UpdateBehaviouralExperiment", func() error {
			_, err := server.UpdateBehaviouralExperiment(ctx, &proto.UpdateBehaviouralExperimentRequest{Id: 99, Plan: stringPtr("x")})
			return err
		}},
		{"DeleteBehaviouralExperiment", func() error {
			_, err := server.DeleteBehaviouralExperiment(ctx, &proto.DeleteBehaviouralExperimentRequest{Id: 99})
			return err
		}},
		{"UpdatePositiveDataLog", func() error {
			_, err := server.UpdatePositiveDataLog(ctx, &proto.UpdatePositiveDataLogRequest{Id: 99, Belief: stringPtr("x")})
			return err
		}},
		{"DeletePositiveDataLog", func() error {
			_, err := server.DeletePositiveDataLog(ctx, &proto.DeletePositiveDataLogRequest{Id: 99})
			return err
		}},
		{"DeleteDataLogEvidence", func() error {
			_, err := server.DeleteDataLogEvidence(ctx, &proto.DeleteDataLogEvidenceRequest{Id: 99})
			return err
		}},
		{"UpdateFormulation", func() error {
			_, err := server.UpdateFormulation(ctx, &proto.UpdateFormulationRequest{Id: 99, Beliefs: stringPtr("x")})
			return err
		}},
		{"DeleteFormulation", func() error {
			_, err := server.DeleteFormulation(ctx, &proto.DeleteFormulationRequest{Id: 99})
			return err
		}},
		{"RenameBias", func() error {
			_, err := server.RenameBias(ctx, &proto.RenameBiasRequest{Id: 99, Name: "x"})
			return err
		}},
		{"DeleteBias", func() error {
			_, err := server.DeleteBias(ctx, &proto.DeleteBiasRequest{Id: 99})
			return err
		}},
		{"AddThought", func() error {
			_, err := server.AddThought(ctx, &proto.AddThoughtRequest{RecordId: 99, Thought: &proto.ThoughtInput{Body: "x"}})
			return err
		}},
		{"SetHotThought", func() error {
			_, err := server.SetHotThought(ctx, &proto.SetHotThoughtRequest{Id: 99})
			return err
		}},
		{"SetThoughtEvidence", func() error {
			_, err := server.SetThoughtEvidence(ctx, &proto.SetThoughtEvidenceRequest{Id: 99, Evidence: "x"})
			return err
		}},
		{"DeleteThought", func() error {
			_, err := server.DeleteThought(ctx, &proto.DeleteThoughtRequest{Id: 99})
			return err
		}},
		{"AddFeeling", func() error {
			_, err := server.AddFeeling(ctx, &proto.AddFeelingRequest{RecordId: 99, Feeling: &proto.FeelingInput{Name: "sad"}})
			return err
		}},
		{"AddMapFeeling", func() error {
			_, err := server.AddMapFeeling(ctx, &proto.AddMapFeelingRequest{MapId: 99, Feeling: &proto.FeelingInput{Name: "sad"}})
			return err
		}},
		{"AddExperimentFeeling", func() error {
			_, err := server.AddExperimentFeeling(ctx, &proto.AddExperimentFeelingRequest{ExperimentId: 99, Feeling: &proto.FeelingInput{Name: "sad"}})
			return err
		}},
		{"DeleteFeeling", func() error {
			_, err := server.DeleteFeeling(ctx, &proto.DeleteFeelingRequest{Id: 99})
			return err
		}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if code := statusCode(test.run()); code != codes.NotFound {
				t.Errorf("expected NotFound but got %v", code)
			}
		})
	}
}

func TestFeelingHandlersRoundTrip(t *testing.T) {
	server := newTestServer(t)
	ctx := authenticatedContext()

	record, err := server.CreateThoughtRecord(ctx, &proto.CreateThoughtRecordRequest{Event: "an event"})
	if err != nil {
		t.Fatal(err)
	}
	mapOfWorry, err := server.CreateMapOfWorry(ctx, &proto.CreateMapOfWorryRequest{Event: "an event"})
	if err != nil {
		t.Fatal(err)
	}
	experiment, err := server.CreateBehaviouralExperiment(ctx, &proto.CreateBehaviouralExperimentRequest{Plan: "a plan"})
	if err != nil {
		t.Fatal(err)
	}

	intensity := int32(60)
	updatedRecord, err := server.AddFeeling(ctx, &proto.AddFeelingRequest{RecordId: record.GetId(), Feeling: &proto.FeelingInput{Name: "  Anxious ", Intensity: &intensity}})
	if err != nil {
		t.Fatalf("AddFeeling failed: %v", err)
	}
	if len(updatedRecord.GetFeelings()) != 1 || updatedRecord.GetFeelings()[0].GetName() != "anxious" || updatedRecord.GetFeelings()[0].GetIntensityBefore() != 60 {
		t.Errorf("expected the normalised, rated feeling on the record but got %v", updatedRecord.GetFeelings())
	}

	updatedMap, err := server.AddMapFeeling(ctx, &proto.AddMapFeelingRequest{MapId: mapOfWorry.GetId(), Feeling: &proto.FeelingInput{Name: "afraid"}})
	if err != nil {
		t.Fatalf("AddMapFeeling failed: %v", err)
	}
	if len(updatedMap.GetFeelings()) != 1 || updatedMap.GetFeelings()[0].IntensityBefore != nil {
		t.Errorf("expected an unrated feeling on the map but got %v", updatedMap.GetFeelings())
	}

	updatedExperiment, err := server.AddExperimentFeeling(ctx, &proto.AddExperimentFeelingRequest{ExperimentId: experiment.GetId(), Feeling: &proto.FeelingInput{Name: "nervous", Intensity: &intensity}})
	if err != nil {
		t.Fatalf("AddExperimentFeeling failed: %v", err)
	}
	if len(updatedExperiment.GetFeelings()) != 1 {
		t.Errorf("expected a feeling on the experiment but got %v", updatedExperiment.GetFeelings())
	}

	tooStrong := int32(101)
	if _, err := server.AddFeeling(ctx, &proto.AddFeelingRequest{RecordId: record.GetId(), Feeling: &proto.FeelingInput{Name: "sad", Intensity: &tooStrong}}); statusCode(err) != codes.InvalidArgument {
		t.Errorf("expected an out of range rating to be InvalidArgument but got %v", err)
	}

	for _, feeling := range []*proto.Feeling{updatedRecord.GetFeelings()[0], updatedMap.GetFeelings()[0], updatedExperiment.GetFeelings()[0]} {
		if _, err := server.DeleteFeeling(ctx, &proto.DeleteFeelingRequest{Id: feeling.GetId()}); err != nil {
			t.Errorf("DeleteFeeling(%d) failed: %v", feeling.GetId(), err)
		}
	}
	got, err := server.GetThoughtRecord(ctx, &proto.GetThoughtRecordRequest{Id: record.GetId()})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.GetFeelings()) != 0 {
		t.Errorf("expected the feeling to be deleted but got %v", got.GetFeelings())
	}
}

func TestAddThoughtAndSetHotThoughtRoundTrip(t *testing.T) {
	server := newTestServer(t)
	ctx := authenticatedContext()

	record, err := server.CreateThoughtRecord(ctx, &proto.CreateThoughtRecordRequest{
		Event:    "an event",
		Thoughts: []*proto.ThoughtInput{{Body: "the first thought", IsHot: true}},
	})
	if err != nil {
		t.Fatal(err)
	}

	updated, err := server.AddThought(ctx, &proto.AddThoughtRequest{RecordId: record.GetId(), Thought: &proto.ThoughtInput{Body: "a second thought", Biases: []string{"catastrophising"}}})
	if err != nil {
		t.Fatalf("AddThought failed: %v", err)
	}
	if len(updated.GetThoughts()) != 2 {
		t.Fatalf("expected two thoughts but got %d", len(updated.GetThoughts()))
	}
	var second *proto.NegativeThought
	for _, thought := range updated.GetThoughts() {
		if thought.GetBody() == "a second thought" {
			second = thought
		}
	}
	if second == nil || len(second.GetBiases()) != 1 || second.GetBiases()[0].GetName() != "catastrophising" {
		t.Fatalf("expected the added thought with its bias but got %v", updated.GetThoughts())
	}

	if _, err := server.AddThought(ctx, &proto.AddThoughtRequest{RecordId: record.GetId(), Thought: &proto.ThoughtInput{Body: "  "}}); statusCode(err) != codes.InvalidArgument {
		t.Errorf("expected an empty thought to be InvalidArgument but got %v", err)
	}

	hot, err := server.SetHotThought(ctx, &proto.SetHotThoughtRequest{Id: second.GetId()})
	if err != nil {
		t.Fatalf("SetHotThought failed: %v", err)
	}
	hotCount := 0
	for _, thought := range hot.GetThoughts() {
		if thought.GetIsHot() {
			hotCount++
			if thought.GetId() != second.GetId() {
				t.Errorf("expected thought %d to be the strongest but got %d", second.GetId(), thought.GetId())
			}
		}
	}
	if hotCount != 1 {
		t.Errorf("expected exactly one strongest thought but got %d", hotCount)
	}
}

func TestUpdateHandlersChangeOnlyTheGivenColumns(t *testing.T) {
	server := newTestServer(t)
	ctx := authenticatedContext()
	occurredAt := timestamppb.New(time.Date(2026, 9, 20, 9, 0, 0, 0, time.UTC))

	t.Run("thought record", func(t *testing.T) {
		record, err := server.CreateThoughtRecord(ctx, &proto.CreateThoughtRecordRequest{Event: "an event", FeelingsNow: "flat"})
		if err != nil {
			t.Fatal(err)
		}
		updated, err := server.UpdateThoughtRecord(ctx, &proto.UpdateThoughtRecordRequest{
			Id: record.GetId(), Event: stringPtr("an edited event"), OccurredAt: occurredAt,
			AlternativeView: stringPtr("another view"), EvidenceForAlternative: stringPtr("a reason"),
		})
		if err != nil {
			t.Fatalf("UpdateThoughtRecord failed: %v", err)
		}
		if updated.GetEvent() != "an edited event" || updated.GetAlternativeView() != "another view" || updated.GetEvidenceForAlternative() != "a reason" {
			t.Errorf("unexpected record %v", updated)
		}
		if updated.GetFeelingsNow() != "flat" {
			t.Errorf("expected an untouched column to be kept but got %q", updated.GetFeelingsNow())
		}
		if !updated.GetOccurredAt().AsTime().Equal(occurredAt.AsTime()) {
			t.Errorf("expected the event time to be set but got %v", updated.GetOccurredAt())
		}

		cleared, err := server.UpdateThoughtRecord(ctx, &proto.UpdateThoughtRecordRequest{Id: record.GetId(), ClearOccurredAt: true})
		if err != nil {
			t.Fatal(err)
		}
		if cleared.OccurredAt != nil {
			t.Error("expected the event time to be cleared")
		}

		if _, err := server.UpdateThoughtRecord(ctx, &proto.UpdateThoughtRecordRequest{Id: record.GetId(), Event: stringPtr(" ")}); statusCode(err) != codes.InvalidArgument {
			t.Errorf("expected an empty event to be InvalidArgument but got %v", err)
		}
	})

	t.Run("map of worry", func(t *testing.T) {
		mapOfWorry, err := server.CreateMapOfWorry(ctx, &proto.CreateMapOfWorryRequest{Event: "an event", PhysicalSensations: "tight chest"})
		if err != nil {
			t.Fatal(err)
		}
		updated, err := server.UpdateMapOfWorry(ctx, &proto.UpdateMapOfWorryRequest{
			Id: mapOfWorry.GetId(), Event: stringPtr("an edited event"), OccurredAt: occurredAt,
			Thoughts: stringPtr("thoughts"), WhatTheseThoughtsMean: stringPtr("meaning"), ResultantBehaviour: stringPtr("behaviour"),
		})
		if err != nil {
			t.Fatalf("UpdateMapOfWorry failed: %v", err)
		}
		if updated.GetEvent() != "an edited event" || updated.GetThoughts() != "thoughts" || updated.GetWhatTheseThoughtsMean() != "meaning" || updated.GetResultantBehaviour() != "behaviour" {
			t.Errorf("unexpected map %v", updated)
		}
		if updated.GetPhysicalSensations() != "tight chest" {
			t.Errorf("expected an untouched column to be kept but got %q", updated.GetPhysicalSensations())
		}
		if _, err := server.UpdateMapOfWorry(ctx, &proto.UpdateMapOfWorryRequest{Id: mapOfWorry.GetId(), Event: stringPtr("")}); statusCode(err) != codes.InvalidArgument {
			t.Errorf("expected an empty event to be InvalidArgument but got %v", err)
		}
	})

	t.Run("behavioural experiment", func(t *testing.T) {
		experiment, err := server.CreateBehaviouralExperiment(ctx, &proto.CreateBehaviouralExperimentRequest{Plan: "a plan", Prediction: "a prediction"})
		if err != nil {
			t.Fatal(err)
		}
		updated, err := server.UpdateBehaviouralExperiment(ctx, &proto.UpdateBehaviouralExperimentRequest{
			Id: experiment.GetId(), Plan: stringPtr("a new plan"), OccurredAt: occurredAt,
			Outcome: stringPtr("an outcome"), Learned: stringPtr("a lesson"), BuildOn: stringPtr("next time"),
		})
		if err != nil {
			t.Fatalf("UpdateBehaviouralExperiment failed: %v", err)
		}
		if updated.GetPlan() != "a new plan" || updated.GetOutcome() != "an outcome" || updated.GetLearned() != "a lesson" || updated.GetBuildOn() != "next time" {
			t.Errorf("unexpected experiment %v", updated)
		}
		if updated.GetPrediction() != "a prediction" {
			t.Errorf("expected an untouched column to be kept but got %q", updated.GetPrediction())
		}
		if _, err := server.UpdateBehaviouralExperiment(ctx, &proto.UpdateBehaviouralExperimentRequest{Id: experiment.GetId(), Plan: stringPtr(" ")}); statusCode(err) != codes.InvalidArgument {
			t.Errorf("expected an empty plan to be InvalidArgument but got %v", err)
		}

		if _, err := server.DeleteBehaviouralExperiment(ctx, &proto.DeleteBehaviouralExperimentRequest{Id: experiment.GetId()}); err != nil {
			t.Fatalf("DeleteBehaviouralExperiment failed: %v", err)
		}
		if _, err := server.GetBehaviouralExperiment(ctx, &proto.GetBehaviouralExperimentRequest{Id: experiment.GetId()}); statusCode(err) != codes.NotFound {
			t.Errorf("expected the deleted experiment to be NotFound but got %v", err)
		}
	})

	t.Run("positive data log", func(t *testing.T) {
		log, err := server.CreatePositiveDataLog(ctx, &proto.CreatePositiveDataLogRequest{Belief: "a belief", AlternativeBelief: "an alternative"})
		if err != nil {
			t.Fatal(err)
		}
		updated, err := server.UpdatePositiveDataLog(ctx, &proto.UpdatePositiveDataLogRequest{Id: log.GetId(), Belief: stringPtr("an edited belief")})
		if err != nil {
			t.Fatalf("UpdatePositiveDataLog failed: %v", err)
		}
		if updated.GetBelief() != "an edited belief" || updated.GetAlternativeBelief() != "an alternative" {
			t.Errorf("unexpected log %v", updated)
		}
		if _, err := server.UpdatePositiveDataLog(ctx, &proto.UpdatePositiveDataLogRequest{Id: log.GetId(), Belief: stringPtr("")}); statusCode(err) != codes.InvalidArgument {
			t.Errorf("expected an empty belief to be InvalidArgument but got %v", err)
		}
	})
}

func TestListMapsOfWorryFilters(t *testing.T) {
	server := newTestServer(t)
	ctx := authenticatedContext()

	for _, event := range []string{"my manager wants a word", "the train was late"} {
		if _, err := server.CreateMapOfWorry(ctx, &proto.CreateMapOfWorryRequest{Event: event}); err != nil {
			t.Fatal(err)
		}
	}

	all, err := server.ListMapsOfWorry(ctx, &proto.ListMapsOfWorryRequest{})
	if err != nil {
		t.Fatalf("ListMapsOfWorry failed: %v", err)
	}
	if len(all.GetMaps()) != 2 {
		t.Errorf("expected two maps but got %d", len(all.GetMaps()))
	}

	searched, err := server.ListMapsOfWorry(ctx, &proto.ListMapsOfWorryRequest{Search: "manager"})
	if err != nil {
		t.Fatal(err)
	}
	if len(searched.GetMaps()) != 1 || searched.GetMaps()[0].GetEvent() != "my manager wants a word" {
		t.Errorf("expected only the matching map but got %v", searched.GetMaps())
	}

	future, err := server.ListMapsOfWorry(ctx, &proto.ListMapsOfWorryRequest{Since: timestamppb.New(time.Now().Add(24 * time.Hour))})
	if err != nil {
		t.Fatal(err)
	}
	if len(future.GetMaps()) != 0 {
		t.Errorf("expected no maps since tomorrow but got %d", len(future.GetMaps()))
	}
}

func TestMapDatabaseErrorTranslatesEverySentinel(t *testing.T) {
	tests := []struct {
		err  error
		code codes.Code
	}{
		{database.ErrThoughtRecordNotFound, codes.NotFound},
		{database.ErrMapOfWorryNotFound, codes.NotFound},
		{database.ErrBehaviouralExperimentNotFound, codes.NotFound},
		{database.ErrThoughtNotFound, codes.NotFound},
		{database.ErrFeelingNotFound, codes.NotFound},
		{database.ErrPositiveDataLogNotFound, codes.NotFound},
		{database.ErrDataLogEvidenceNotFound, codes.NotFound},
		{database.ErrFormulationNotFound, codes.NotFound},
		{database.ErrBiasNotFound, codes.NotFound},
		{database.ErrBiasExists, codes.AlreadyExists},
		{database.ErrEventEmpty, codes.InvalidArgument},
		{database.ErrPlanEmpty, codes.InvalidArgument},
		{database.ErrThoughtBodyEmpty, codes.InvalidArgument},
		{database.ErrFeelingNameEmpty, codes.InvalidArgument},
		{database.ErrFeelingIntensityRange, codes.InvalidArgument},
		{database.ErrThoughtBeliefRange, codes.InvalidArgument},
		{database.ErrBiasNameEmpty, codes.InvalidArgument},
		{database.ErrMultipleHotThoughts, codes.InvalidArgument},
		{database.ErrMapDerivedFromSelf, codes.InvalidArgument},
		{database.ErrBeliefEmpty, codes.InvalidArgument},
		{database.ErrDataLogEvidenceEmpty, codes.InvalidArgument},
		{database.ErrBeliefRatingEmpty, codes.InvalidArgument},
		{database.ErrBeliefRatingRange, codes.InvalidArgument},
		{database.ErrFormulationEmpty, codes.InvalidArgument},
		{database.ErrBiasBuiltin, codes.FailedPrecondition},
		{database.ErrBiasInUse, codes.FailedPrecondition},
		{database.ErrThoughtFactualWithBias, codes.FailedPrecondition},
		{database.ErrMapHasAlternatives, codes.FailedPrecondition},
		{database.ErrFeelingNotOnRecord, codes.FailedPrecondition},
		{errors.New("disk I/O error"), codes.Internal},
	}

	for _, test := range tests {
		t.Run(test.err.Error(), func(t *testing.T) {
			// The sentinels arrive wrapped with the identifier involved.
			wrapped := fmt.Errorf("%w: 7", test.err)
			if code := statusCode(mapDatabaseError(wrapped)); code != test.code {
				t.Errorf("expected %v but got %v", test.code, code)
			}
		})
	}

	if err := mapDatabaseError(nil); err != nil {
		t.Errorf("expected nil to stay nil but got %v", err)
	}
}
