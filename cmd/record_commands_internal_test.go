package cmd

import (
	"fmt"
	"testing"

	"github.com/alexhokl/cbt/database"
)

func TestMapOfWorryCommandsEndToEnd(t *testing.T) {
	service := startTestService(t)

	out := service.mustRun(t, "create", "map-of-worry", "my manager wants a word",
		"--at", "yesterday",
		"--thoughts", "I am about to be let go",
		"--meaning", "I am not good enough",
		"--sensations", "tight chest",
		"--behaviour", "rehearsed the conversation",
		"--feeling", "afraid=80")
	assertContains(t, out, "my manager wants a word (id 1, feelings 1)")

	out = service.mustRun(t, "create", "map-of-worry", "my manager wants a word",
		"--thoughts", "it is about the roadmap", "--alternative-to", "1")
	assertContains(t, out, "(id 2, alternative to 1)")

	out = service.mustRun(t, "list", "maps-of-worry", "--since", "7d", "--search", "manager")
	assertContains(t, out, "my manager wants a word")

	out = service.mustRun(t, "update", "map-of-worry", "1", "--event", "my manager asked for a word", "--clear-at", "--behaviour", "went for a walk")
	assertContains(t, out, "my manager asked for a word (id 1")

	stored, err := database.GetMapOfWorry(service.db, localUserID, 1)
	if err != nil {
		t.Fatalf("expected the map to be stored: %v", err)
	}
	if stored.OccurredAt != nil {
		t.Error("expected --clear-at to remove the event time")
	}
	if stored.WhatTheseThoughtsMean != "I am not good enough" {
		t.Errorf("expected an untyped column to keep its value but got %q", stored.WhatTheseThoughtsMean)
	}

	out = service.mustRun(t, "get", "map-of-worry", "1")
	assertContains(t, out, "my manager asked for a word", "I am about to be let go", "tight chest", "went for a walk", "afraid", "it is about the roadmap")

	// A reworking is shown against the map it reworks.
	out = service.mustRun(t, "get", "map-of-worry", "2")
	assertContains(t, out, "--- the map this reworks ---", "Map of worry 1", "--- the reworking ---", "Map of worry 2 (alternative to 1)")
	out = service.mustRun(t, "get", "map-of-worry", "1")
	assertContains(t, out, "--- an alternative reading of the same event ---", "Map of worry 2 (alternative to 1)")

	out = service.mustRun(t, "update", "map-of-worry", "2", "--at", "2026-09-22", "--meaning", "they want my view")
	assertContains(t, out, "(id 2, alternative to 1)")
	if _, err := service.run(t, "update", "map-of-worry", "2", "--at", "whenever"); err == nil {
		t.Error("expected an unreadable --at to be rejected")
	}

	if _, err := service.run(t, "delete", "map-of-worry", "1"); err == nil {
		t.Error("expected deleting a reworked map to fail while its alternative remains")
	}
	assertContains(t, service.mustRun(t, "delete", "map-of-worry", "2"), "deleted map of worry 2")
	assertContains(t, service.mustRun(t, "delete", "map-of-worry", "1"), "deleted map of worry 1")
	assertNotContains(t, service.mustRun(t, "list", "maps-of-worry"), "manager")
}

func TestBehaviouralExperimentCommandsEndToEnd(t *testing.T) {
	service := startTestService(t)

	out := service.mustRun(t, "create", "experiment", "speak up first in the standup",
		"--prediction", "everyone will think it is a stupid point",
		"--feeling", "nervous=75")
	assertContains(t, out, "speak up first in the standup (id 1, feelings 1)")

	out = service.mustRun(t, "list", "experiments", "--not-completed", "--search", "standup")
	assertContains(t, out, "speak up first")
	assertNotContains(t, service.mustRun(t, "list", "experiments", "--completed"), "speak up first")

	out = service.mustRun(t, "update", "experiment", "1", "--at", "2026-09-21", "--plan", "speak up first in the planning meeting")
	assertContains(t, out, "speak up first in the plannin… (id 1, feelings 1)")

	experiment, err := database.GetBehaviouralExperiment(service.db, localUserID, 1)
	if err != nil {
		t.Fatalf("expected the experiment to be stored: %v", err)
	}
	if len(experiment.Feelings) != 1 {
		t.Fatalf("expected one predicted feeling but got %d", len(experiment.Feelings))
	}

	out = service.mustRun(t, "complete", "1",
		"--outcome", "two people agreed",
		"--learned", "people listen",
		"--build-on", "speak up again on Friday",
		"--rerate", fmt.Sprintf("%d=30", experiment.Feelings[0].ID),
		"--feeling", "proud=60")
	assertContains(t, out, "two people agreed")

	out = service.mustRun(t, "get", "experiment", "1")
	assertContains(t, out, "speak up first in the planning meeting", "everyone will think", "two people agreed", "people listen", "speak up again on Friday", "nervous", "proud")
	assertContains(t, service.mustRun(t, "list", "experiments", "--completed"), "speak up first")

	assertContains(t, service.mustRun(t, "delete", "experiment", "1"), "deleted behavioural experiment 1")
	if _, err := database.GetBehaviouralExperiment(service.db, localUserID, 1); err == nil {
		t.Error("expected the experiment to be gone")
	}
}

func TestPositiveDataLogCommandsEndToEnd(t *testing.T) {
	service := startTestService(t)

	out := service.mustRun(t, "create", "data-log", "I am useless at my job",
		"--alternative", "I am competent at most of my job",
		"--believe", "80",
		"--believe-alternative", "20",
		"--evidence", "shipped the release on time")
	assertContains(t, out, "I am useless at my job (id 1, evidence 1, ratings 1)")

	out = service.mustRun(t, "create", "evidence", "1", "a colleague thanked me for the review", "--at", "yesterday")
	assertContains(t, out, "(id 1, evidence 2, ratings 1)")

	out = service.mustRun(t, "rerate", "1", "--believe", "60", "--believe-alternative", "45")
	assertContains(t, out, "ratings 2")

	out = service.mustRun(t, "update", "data-log", "1", "--alternative", "I do most of my job well")
	assertContains(t, out, "I am useless at my job (id 1")

	out = service.mustRun(t, "list", "data-logs", "--search", "useless")
	assertContains(t, out, "I am useless at my job")

	out = service.mustRun(t, "get", "data-log", "1")
	assertContains(t, out, "I am useless at my job", "I do most of my job well", "shipped the release on time", "a colleague thanked me", "80%", "60%", "45%")

	log, err := database.GetPositiveDataLog(service.db, localUserID, 1)
	if err != nil {
		t.Fatalf("expected the log to be stored: %v", err)
	}
	if len(log.Evidence) != 2 {
		t.Fatalf("expected two rows of evidence but got %d", len(log.Evidence))
	}
	assertContains(t, service.mustRun(t, "delete", "evidence", fmt.Sprint(log.Evidence[0].ID)), fmt.Sprintf("deleted evidence %d", log.Evidence[0].ID))

	assertContains(t, service.mustRun(t, "delete", "data-log", "1"), "deleted positive data log 1")
	assertNotContains(t, service.mustRun(t, "list", "data-logs"), "useless")
}

func TestFormulationCommandsEndToEnd(t *testing.T) {
	service := startTestService(t)

	out := service.mustRun(t, "create", "formulation",
		"--early-experiences", "praised only for top marks",
		"--beliefs", "I am only worth something when I achieve",
		"--rules-for-living", "never make a mistake")
	assertContains(t, out, "(id 1, columns 3 of 7)")

	out = service.mustRun(t, "update", "formulation", "1", "--behaviours", "overworking", "--events", "a performance review")
	assertContains(t, out, "(id 1, columns 5 of 7)")

	// The listing summarises a formulation by its beliefs.
	out = service.mustRun(t, "list", "formulations", "--search", "marks")
	assertContains(t, out, "I am only worth something when I achieve")

	out = service.mustRun(t, "get", "formulation", "1")
	assertContains(t, out, "praised only for top marks", "never make a mistake", "overworking", "a performance review")

	// Columns are cleared one at a time, but a formulation with every
	// column blank would record nothing.
	if _, err := service.run(t, "update", "formulation", "1",
		"--early-experiences", "", "--beliefs", "", "--rules-for-living", "", "--behaviours", "", "--events", ""); err == nil {
		t.Error("expected clearing every column to fail")
	}

	assertContains(t, service.mustRun(t, "delete", "formulation", "1"), "deleted formulation 1")
	assertNotContains(t, service.mustRun(t, "list", "formulations"), "praised")
}

func TestBiasCommandsEndToEnd(t *testing.T) {
	service := startTestService(t)

	out := service.mustRun(t, "list", "biases")
	assertContains(t, out, "mind-reading")

	out = service.mustRun(t, "create", "bias", "  Comparing Myself To Others ")
	assertContains(t, out, "comparing myself to others (id ")

	biases, err := database.ListBiases(service.db, localUserID)
	if err != nil {
		t.Fatal(err)
	}
	var created *database.CognitiveBias
	for i := range biases {
		if biases[i].Name == "comparing myself to others" {
			created = &biases[i]
		}
	}
	if created == nil {
		t.Fatalf("expected the bias to be stored with a normalised name")
	}
	assertContains(t, service.mustRun(t, "list", "biases"), "comparing myself to others")

	if _, err := service.run(t, "create", "bias", "comparing myself to others"); err == nil {
		t.Error("expected a duplicate bias to be rejected")
	}

	assertContains(t, service.mustRun(t, "delete", "bias", fmt.Sprint(created.ID)), fmt.Sprintf("deleted cognitive bias %d", created.ID))
	assertNotContains(t, service.mustRun(t, "list", "biases"), "comparing myself to others")
}

func TestRecordCommandsRejectBadInput(t *testing.T) {
	service := startTestService(t)
	service.mustRun(t, "create", "experiment", "a plan")
	service.mustRun(t, "create", "data-log", "a belief")

	tests := []struct {
		name string
		args []string
	}{
		{"map with a nameless feeling", []string{"create", "map-of-worry", "event", "--feeling", "=50"}},
		{"map reworking a missing map", []string{"create", "map-of-worry", "event", "--alternative-to", "99"}},
		{"maps with a bad since", []string{"list", "maps-of-worry", "--since", "soon"}},
		{"update a missing map", []string{"update", "map-of-worry", "99", "--event", "x"}},
		{"get a missing map", []string{"get", "map-of-worry", "99"}},
		{"delete a missing map", []string{"delete", "map-of-worry", "99"}},
		{"experiment with a bad time", []string{"create", "experiment", "plan", "--at", "someday"}},
		{"experiments with a bad since", []string{"list", "experiments", "--since", "soon"}},
		{"update a missing experiment", []string{"update", "experiment", "99", "--plan", "x"}},
		{"complete a missing experiment", []string{"complete", "99", "--outcome", "x"}},
		{"complete with a bad rerating", []string{"complete", "1", "--rerate", "1=lots"}},
		{"get a missing experiment", []string{"get", "experiment", "99"}},
		{"delete a missing experiment", []string{"delete", "experiment", "99"}},
		{"data log with a bad rating", []string{"create", "data-log", "belief", "--believe", "very"}},
		{"evidence for a missing log", []string{"create", "evidence", "99", "something"}},
		{"evidence with a bad log id", []string{"create", "evidence", "x", "something"}},
		{"rerate a missing log", []string{"rerate", "99", "--believe", "50"}},
		{"rerate with a bad rating", []string{"rerate", "1", "--believe", "150"}},
		{"update a missing log", []string{"update", "data-log", "99", "--belief", "x"}},
		{"get a missing log", []string{"get", "data-log", "99"}},
		{"delete missing evidence", []string{"delete", "evidence", "99"}},
		{"delete a missing log", []string{"delete", "data-log", "99"}},
		{"update a missing formulation", []string{"update", "formulation", "99", "--beliefs", "x"}},
		{"get a missing formulation", []string{"get", "formulation", "99"}},
		{"delete a missing formulation", []string{"delete", "formulation", "99"}},
		{"create an empty bias", []string{"create", "bias", "  "}},
		{"delete a builtin bias", []string{"delete", "bias", "1"}},
		{"delete a bias with a bad id", []string{"delete", "bias", "x"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if out, err := service.run(t, test.args...); err == nil {
				t.Errorf("expected an error but got:\n%s", out)
			}
		})
	}
}
