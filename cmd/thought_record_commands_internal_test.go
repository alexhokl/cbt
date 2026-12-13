package cmd

import (
	"fmt"
	"testing"

	"github.com/alexhokl/cbt/database"
)

// localUserID is the user the dummy authentication interceptor injects, and
// so the owner of every record the commands create in these tests.
const localUserID = uint(1)

func TestThoughtRecordCommandsEndToEnd(t *testing.T) {
	service := startTestService(t)

	out := service.mustRun(t, "create", "thought-record", "a meeting was moved without telling me",
		"--at", "2026-09-20",
		"--hot-thought", "they do not think my input matters",
		"--hot-thought-evidence", "nobody asked me",
		"--bias", "mind-reading",
		"--thought", "I will be left out of the next one",
		"--feeling", "anxious=70")
	assertContains(t, out, "a meeting was moved without t… (id 1, thoughts 2, feelings 1)")

	record, err := database.GetThoughtRecord(service.db, localUserID, 1)
	if err != nil {
		t.Fatalf("expected the record to be stored: %v", err)
	}
	if len(record.Thoughts) != 2 || len(record.Feelings) != 1 {
		t.Fatalf("expected 2 thoughts and 1 feeling but got %d and %d", len(record.Thoughts), len(record.Feelings))
	}
	hot, other := record.Thoughts[0], record.Thoughts[1]
	if !hot.IsHot {
		hot, other = other, hot
	}
	feeling := record.Feelings[0]

	out = service.mustRun(t, "list", "thought-records", "--unchallenged", "--since", "2026-01-01", "--search", "meeting")
	assertContains(t, out, "a meeting was moved", "anxious 70%")
	out = service.mustRun(t, "list", "thought-records", "--challenged")
	assertNotContains(t, out, "a meeting was moved")

	out = service.mustRun(t, "update", "thought-record", "1", "--event", "a meeting was moved again", "--feelings-now", "calmer")
	assertContains(t, out, "a meeting was moved again (id 1")

	out = service.mustRun(t, "update", "thought-record", "1", "--at", "3h ago", "--alternative", "a first try", "--evidence", "a first reason")
	assertContains(t, out, "(id 1")
	out = service.mustRun(t, "update", "thought-record", "1", "--clear-at")
	assertContains(t, out, "(id 1")
	stored, err := database.GetThoughtRecord(service.db, localUserID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if stored.OccurredAt != nil {
		t.Error("expected --clear-at to remove the event time")
	}
	if stored.Event != "a meeting was moved again" || stored.FeelingsNow != "calmer" {
		t.Errorf("expected untyped columns to be kept but got %q and %q", stored.Event, stored.FeelingsNow)
	}
	if _, err := service.run(t, "update", "thought-record", "1", "--at", "whenever"); err == nil {
		t.Error("expected an unreadable --at to be rejected")
	}

	out = service.mustRun(t, "update", "thought", fmt.Sprint(other.ID), "--evidence", "it happened before")
	assertContains(t, out, "I will be left out of the next one")

	out = service.mustRun(t, "challenge", "1",
		"--alternative", "the organiser was rushed",
		"--evidence", "the invite went out at midnight",
		"--believe", fmt.Sprintf("%d=30", hot.ID),
		"--rerate", fmt.Sprintf("%d=40", feeling.ID),
		"--factual", fmt.Sprint(other.ID))
	assertContains(t, out, "Thought record 1 (challenged", "[1] anxious 70% -> 40%", "(still believe 30%)", "(factual)")

	out = service.mustRun(t, "get", "thought-record", "1")
	assertContains(t, out,
		"a meeting was moved again",
		"they do not think my input matters",
		"nobody asked me",
		"mind-reading",
		"it happened before",
		"the organiser was rushed",
		"the invite went out at midnight",
		"calmer",
		"anxious")

	out = service.mustRun(t, "list", "thought-records", "--challenged")
	assertContains(t, out, "a meeting was moved again")

	out = service.mustRun(t, "delete", "thought-record", "1")
	assertContains(t, out, "deleted thought record 1")
	if _, err := database.GetThoughtRecord(service.db, localUserID, 1); err == nil {
		t.Error("expected the record to be gone")
	}
	if _, err := service.run(t, "get", "thought-record", "1"); err == nil {
		t.Error("expected getting a deleted record to fail")
	}
}

func TestThoughtRecordCommandsRejectBadInput(t *testing.T) {
	service := startTestService(t)
	service.mustRun(t, "create", "thought-record", "an event")

	tests := []struct {
		name string
		args []string
	}{
		{"create with a bad feeling", []string{"create", "thought-record", "event", "--feeling", "anxious=lots"}},
		{"create with a bad time", []string{"create", "thought-record", "event", "--at", "the other day"}},
		{"create with a bias but no hot thought", []string{"create", "thought-record", "event", "--bias", "labelling"}},
		{"list with a bad since", []string{"list", "thought-records", "--since", "a while ago"}},
		{"get with a bad id", []string{"get", "thought-record", "one"}},
		{"get a missing record", []string{"get", "thought-record", "99"}},
		{"update a missing record", []string{"update", "thought-record", "99", "--event", "x"}},
		{"update a missing thought", []string{"update", "thought", "99", "--evidence", "x"}},
		{"update a thought with a bad id", []string{"update", "thought", "x", "--evidence", "x"}},
		{"challenge a missing record", []string{"challenge", "99", "--alternative", "x"}},
		{"challenge with a bad rating", []string{"challenge", "1", "--believe", "1=lots"}},
		{"delete a missing record", []string{"delete", "thought-record", "99"}},
		{"delete with a bad id", []string{"delete", "thought-record", "x"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if out, err := service.run(t, test.args...); err == nil {
				t.Errorf("expected an error but got:\n%s", out)
			}
		})
	}
}
