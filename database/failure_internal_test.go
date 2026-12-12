package database

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gorm.io/gorm"
)

// notFoundSentinels are the errors that tell a caller a record does not
// exist. A broken database must never be reported as one of them: the caller
// would then tell the user their record is gone.
var notFoundSentinels = []error{
	ErrThoughtRecordNotFound,
	ErrMapOfWorryNotFound,
	ErrBehaviouralExperimentNotFound,
	ErrThoughtNotFound,
	ErrFeelingNotFound,
	ErrPositiveDataLogNotFound,
	ErrDataLogEvidenceNotFound,
	ErrFormulationNotFound,
	ErrBiasNotFound,
}

// closedTestDB returns a migrated database whose connection has been closed,
// so every statement fails.
func closedTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := setupTestDB(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestOperationsReportAFailingDatabase(t *testing.T) {
	db := closedTestDB(t)
	rating := 50

	operations := map[string]func() error{
		"SeedBuiltinBiases": func() error { return SeedBuiltinBiases(db, testUserID) },
		"EnsureUser":        func() error { _, err := EnsureUser(db, "someone"); return err },
		"ListBiases":        func() error { _, err := ListBiases(db, testUserID); return err },
		"CreateBias":        func() error { _, err := CreateBias(db, testUserID, "a bias"); return err },
		"RenameBias":        func() error { _, err := RenameBias(db, testUserID, 1, "a bias"); return err },
		"DeleteBias":        func() error { return DeleteBias(db, testUserID, 1) },
		"CreateThoughtRecord": func() error {
			_, err := CreateThoughtRecord(db, testUserID, CreateThoughtRecordInput{Event: "an event"})
			return err
		},
		"ListThoughtRecords": func() error { _, err := ListThoughtRecords(db, testUserID, ThoughtRecordFilter{}); return err },
		"GetThoughtRecord":   func() error { _, err := GetThoughtRecord(db, testUserID, 1); return err },
		"UpdateThoughtRecord": func() error {
			_, err := UpdateThoughtRecord(db, testUserID, 1, UpdateThoughtRecordInput{Event: stringPtr("x")})
			return err
		},
		"ChallengeThoughtRecord": func() error {
			_, err := ChallengeThoughtRecord(db, testUserID, 1, ChallengeInput{AlternativeView: "x"})
			return err
		},
		"DeleteThoughtRecord": func() error { return DeleteThoughtRecord(db, testUserID, 1) },
		"AddThought":          func() error { _, err := AddThought(db, testUserID, 1, ThoughtInput{Body: "x"}); return err },
		"UpdateThought":       func() error { _, err := UpdateThought(db, testUserID, 1, "x", nil); return err },
		"SetHotThought":       func() error { _, err := SetHotThought(db, testUserID, 1); return err },
		"DeleteThought":       func() error { return DeleteThought(db, testUserID, 1) },
		"GetThought":          func() error { _, err := GetThought(db, testUserID, 1); return err },
		"SetThoughtFactual":   func() error { _, err := SetThoughtFactual(db, testUserID, 1, true); return err },
		"SetThoughtEvidence":  func() error { _, err := SetThoughtEvidence(db, testUserID, 1, "x"); return err },
		"AddFeeling":          func() error { _, err := AddFeeling(db, testUserID, 1, FeelingInput{Name: "sad"}); return err },
		"AddMapFeeling":       func() error { _, err := AddMapFeeling(db, testUserID, 1, FeelingInput{Name: "sad"}); return err },
		"AddExperimentFeeling": func() error {
			_, err := AddExperimentFeeling(db, testUserID, 1, FeelingInput{Name: "sad"})
			return err
		},
		"DeleteFeeling": func() error { return DeleteFeeling(db, testUserID, 1) },
		"CreateMapOfWorry": func() error {
			_, err := CreateMapOfWorry(db, testUserID, CreateMapOfWorryInput{Event: "an event"})
			return err
		},
		"ListMapsOfWorry":  func() error { _, err := ListMapsOfWorry(db, testUserID, MapOfWorryFilter{}); return err },
		"GetMapOfWorry":    func() error { _, err := GetMapOfWorry(db, testUserID, 1); return err },
		"ListAlternatives": func() error { _, err := ListAlternatives(db, testUserID, 1); return err },
		"UpdateMapOfWorry": func() error {
			_, err := UpdateMapOfWorry(db, testUserID, 1, UpdateMapOfWorryInput{Event: stringPtr("x")})
			return err
		},
		"DeleteMapOfWorry": func() error { return DeleteMapOfWorry(db, testUserID, 1) },
		"CreateBehaviouralExperiment": func() error {
			_, err := CreateBehaviouralExperiment(db, testUserID, CreateBehaviouralExperimentInput{Plan: "a plan"})
			return err
		},
		"ListBehaviouralExperiments": func() error {
			_, err := ListBehaviouralExperiments(db, testUserID, BehaviouralExperimentFilter{})
			return err
		},
		"GetBehaviouralExperiment": func() error { _, err := GetBehaviouralExperiment(db, testUserID, 1); return err },
		"UpdateBehaviouralExperiment": func() error {
			_, err := UpdateBehaviouralExperiment(db, testUserID, 1, UpdateBehaviouralExperimentInput{Plan: stringPtr("x")})
			return err
		},
		"CompleteBehaviouralExperiment": func() error {
			_, err := CompleteBehaviouralExperiment(db, testUserID, 1, CompleteBehaviouralExperimentInput{Outcome: "x"})
			return err
		},
		"DeleteBehaviouralExperiment": func() error { return DeleteBehaviouralExperiment(db, testUserID, 1) },
		"CreatePositiveDataLog": func() error {
			_, err := CreatePositiveDataLog(db, testUserID, CreatePositiveDataLogInput{Belief: "a belief"})
			return err
		},
		"ListPositiveDataLogs": func() error { _, err := ListPositiveDataLogs(db, testUserID, PositiveDataLogFilter{}); return err },
		"GetPositiveDataLog":   func() error { _, err := GetPositiveDataLog(db, testUserID, 1); return err },
		"UpdatePositiveDataLog": func() error {
			_, err := UpdatePositiveDataLog(db, testUserID, 1, UpdatePositiveDataLogInput{Belief: stringPtr("x")})
			return err
		},
		"AddDataLogEvidence": func() error {
			_, err := AddDataLogEvidence(db, testUserID, 1, DataLogEvidenceInput{Body: "x"})
			return err
		},
		"DeleteDataLogEvidence": func() error { _, err := DeleteDataLogEvidence(db, testUserID, 1); return err },
		"RateBeliefs": func() error {
			_, err := RateBeliefs(db, testUserID, 1, BeliefRatingInput{BeliefPercent: &rating})
			return err
		},
		"DeletePositiveDataLog": func() error { return DeletePositiveDataLog(db, testUserID, 1) },
		"CreateFormulation": func() error {
			_, err := CreateFormulation(db, testUserID, FormulationInput{Beliefs: "a belief"})
			return err
		},
		"ListFormulations": func() error { _, err := ListFormulations(db, testUserID, FormulationFilter{}); return err },
		"GetFormulation":   func() error { _, err := GetFormulation(db, testUserID, 1); return err },
		"UpdateFormulation": func() error {
			_, err := UpdateFormulation(db, testUserID, 1, UpdateFormulationInput{Beliefs: stringPtr("x")})
			return err
		},
		"DeleteFormulation": func() error { return DeleteFormulation(db, testUserID, 1) },
	}

	for name, operation := range operations {
		t.Run(name, func(t *testing.T) {
			err := operation()
			if err == nil {
				t.Fatal("expected an error from a closed database")
			}
			for _, sentinel := range notFoundSentinels {
				if errors.Is(err, sentinel) {
					t.Errorf("expected a database failure but got the not found sentinel %v", err)
				}
			}
		})
	}
}

// failWritesTo makes every create of the named model fail, standing in for a
// constraint violation or a full disk part way through a transaction.
func failWritesTo(t *testing.T, db *gorm.DB, model string) {
	t.Helper()
	failStatements(t, db, "create", model)
}

// failStatements makes every statement of the given kind ("create", "update"
// or "delete") on the named model fail.
func failStatements(t *testing.T, db *gorm.DB, kind string, model string) {
	t.Helper()
	inject := func(tx *gorm.DB) {
		if tx.Statement.Schema != nil && tx.Statement.Schema.Name == model {
			_ = tx.AddError(errors.New("injected write failure"))
		}
	}
	name := "test:fail_" + kind + "_" + model

	var err error
	var remove func()
	switch kind {
	case "create":
		err = db.Callback().Create().Before("gorm:create").Register(name, inject)
		remove = func() { _ = db.Callback().Create().Remove(name) }
	case "update":
		err = db.Callback().Update().Before("gorm:update").Register(name, inject)
		remove = func() { _ = db.Callback().Update().Remove(name) }
	case "delete":
		err = db.Callback().Delete().Before("gorm:delete").Register(name, inject)
		remove = func() { _ = db.Callback().Delete().Remove(name) }
	default:
		t.Fatalf("unknown statement kind %q", kind)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(remove)
}

// countRows returns the number of rows of the model owned by the test user.
func countRows(t *testing.T, db *gorm.DB, model any) int64 {
	t.Helper()
	var count int64
	if err := db.Model(model).Where("user_id = ?", testUserID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	return count
}

func TestAFailedChildWriteLeavesNoHalfBuiltRecord(t *testing.T) {
	rating := 70

	tests := []struct {
		name      string
		failModel string
		create    func(db *gorm.DB) error
		parent    any
	}{
		{"thought record whose feeling fails", "Feeling", func(db *gorm.DB) error {
			_, err := CreateThoughtRecord(db, testUserID, CreateThoughtRecordInput{
				Event:    "an event",
				Thoughts: []ThoughtInput{{Body: "a thought", IsHot: true}},
				Feelings: []FeelingInput{{Name: "anxious", Intensity: &rating}},
			})
			return err
		}, &ThoughtRecord{}},
		{"thought record whose thought fails", "NegativeThought", func(db *gorm.DB) error {
			_, err := CreateThoughtRecord(db, testUserID, CreateThoughtRecordInput{
				Event:    "an event",
				Thoughts: []ThoughtInput{{Body: "a thought"}},
			})
			return err
		}, &ThoughtRecord{}},
		{"map of worry whose feeling fails", "Feeling", func(db *gorm.DB) error {
			_, err := CreateMapOfWorry(db, testUserID, CreateMapOfWorryInput{Event: "an event", Feelings: []FeelingInput{{Name: "afraid"}}})
			return err
		}, &MapOfWorry{}},
		{"experiment whose feeling fails", "Feeling", func(db *gorm.DB) error {
			_, err := CreateBehaviouralExperiment(db, testUserID, CreateBehaviouralExperimentInput{Plan: "a plan", Feelings: []FeelingInput{{Name: "nervous"}}})
			return err
		}, &BehaviouralExperiment{}},
		{"data log whose evidence fails", "PositiveDataLogEvidence", func(db *gorm.DB) error {
			_, err := CreatePositiveDataLog(db, testUserID, CreatePositiveDataLogInput{Belief: "a belief", Evidence: []DataLogEvidenceInput{{Body: "something"}}})
			return err
		}, &PositiveDataLog{}},
		{"data log whose rating fails", "BeliefRating", func(db *gorm.DB) error {
			_, err := CreatePositiveDataLog(db, testUserID, CreatePositiveDataLogInput{Belief: "a belief", Rating: BeliefRatingInput{BeliefPercent: &rating}})
			return err
		}, &PositiveDataLog{}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			db := setupTestDB(t)
			failWritesTo(t, db, test.failModel)

			if err := test.create(db); err == nil {
				t.Fatal("expected the create to fail")
			}
			if count := countRows(t, db, test.parent); count != 0 {
				t.Errorf("expected the parent to be rolled back but found %d rows", count)
			}
		})
	}
}

func TestAFailedChildWriteOnAnExistingRecordIsReported(t *testing.T) {
	db := setupTestDB(t)
	record, err := CreateThoughtRecord(db, testUserID, CreateThoughtRecordInput{Event: "an event"})
	if err != nil {
		t.Fatal(err)
	}
	mapOfWorry, err := CreateMapOfWorry(db, testUserID, CreateMapOfWorryInput{Event: "an event"})
	if err != nil {
		t.Fatal(err)
	}
	experiment, err := CreateBehaviouralExperiment(db, testUserID, CreateBehaviouralExperimentInput{Plan: "a plan"})
	if err != nil {
		t.Fatal(err)
	}
	log, err := CreatePositiveDataLog(db, testUserID, CreatePositiveDataLogInput{Belief: "a belief"})
	if err != nil {
		t.Fatal(err)
	}
	rating := 40

	failWritesTo(t, db, "Feeling")
	failWritesTo(t, db, "NegativeThought")
	failWritesTo(t, db, "PositiveDataLogEvidence")
	failWritesTo(t, db, "BeliefRating")
	failWritesTo(t, db, "CognitiveBias")

	operations := map[string]func() error{
		"AddFeeling": func() error { _, err := AddFeeling(db, testUserID, record.ID, FeelingInput{Name: "sad"}); return err },
		"AddMapFeeling": func() error {
			_, err := AddMapFeeling(db, testUserID, mapOfWorry.ID, FeelingInput{Name: "sad"})
			return err
		},
		"AddExperimentFeeling": func() error {
			_, err := AddExperimentFeeling(db, testUserID, experiment.ID, FeelingInput{Name: "sad"})
			return err
		},
		"AddThought": func() error { _, err := AddThought(db, testUserID, record.ID, ThoughtInput{Body: "x"}); return err },
		"AddDataLogEvidence": func() error {
			_, err := AddDataLogEvidence(db, testUserID, log.ID, DataLogEvidenceInput{Body: "x"})
			return err
		},
		"RateBeliefs": func() error {
			_, err := RateBeliefs(db, testUserID, log.ID, BeliefRatingInput{BeliefPercent: &rating})
			return err
		},
		"CreateBias": func() error { _, err := CreateBias(db, testUserID, "a new bias"); return err },
	}
	for name, operation := range operations {
		t.Run(name, func(t *testing.T) {
			if err := operation(); err == nil || !strings.Contains(err.Error(), "injected write failure") {
				t.Errorf("expected the write failure to be reported but got %v", err)
			}
		})
	}
}

func TestOpenCreatesAndMigratesTheDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "directory", "cbt.db")

	db, err := Open(path)
	if err != nil {
		t.Fatalf("failed to open the database: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("expected the database file to be created: %v", err)
	}
	if !db.Migrator().HasTable(&ThoughtRecord{}) || !db.Migrator().HasTable(&Formulation{}) {
		t.Error("expected the schema to be migrated")
	}

	// Opening again keeps what was written.
	if _, err := EnsureUser(db, LocalUsername); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatalf("failed to reopen the database: %v", err)
	}
	var users int64
	if err := reopened.Model(&User{}).Count(&users).Error; err != nil || users != 1 {
		t.Errorf("expected the user to survive a reopen but got %d users, %v", users, err)
	}
}

func TestOpenRejectsAnUnusablePath(t *testing.T) {
	if _, err := Open(""); err == nil {
		t.Error("expected an empty path to be rejected")
	}
	// A directory cannot be opened as a database file.
	if _, err := Open(t.TempDir()); err == nil {
		t.Error("expected a directory to be rejected")
	}
}

func TestEnsureUserIsIdempotentAndSeedsTheBiases(t *testing.T) {
	db := setupTestDB(t)

	first, err := EnsureUser(db, "alex@example.com")
	if err != nil {
		t.Fatal(err)
	}
	second, err := EnsureUser(db, "alex@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != second.ID {
		t.Errorf("expected the same user but got %d and %d", first.ID, second.ID)
	}

	biases, err := ListBiases(db, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(biases) != len(BuiltinBiasNames) {
		t.Errorf("expected the %d builtin biases exactly once but got %d", len(BuiltinBiasNames), len(biases))
	}
}

func TestGetThoughtIsScopedToTheUser(t *testing.T) {
	db := setupTestDB(t)
	record, err := CreateThoughtRecord(db, testUserID, CreateThoughtRecordInput{
		Event:    "an event",
		Thoughts: []ThoughtInput{{Body: "a thought"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	thoughtID := record.Thoughts[0].ID

	thought, err := GetThought(db, testUserID, thoughtID)
	if err != nil {
		t.Fatalf("expected the owner to get the thought: %v", err)
	}
	if thought.Body != "a thought" || thought.ThoughtRecordID != record.ID {
		t.Errorf("unexpected thought %+v", thought)
	}
	if _, err := GetThought(db, otherUserID, thoughtID); !errors.Is(err, ErrThoughtNotFound) {
		t.Errorf("expected another user to get ErrThoughtNotFound but got %v", err)
	}
}

func TestAddMapFeeling(t *testing.T) {
	db := setupTestDB(t)
	mapOfWorry, err := CreateMapOfWorry(db, testUserID, CreateMapOfWorryInput{Event: "an event"})
	if err != nil {
		t.Fatal(err)
	}

	updated, err := AddMapFeeling(db, testUserID, mapOfWorry.ID, FeelingInput{Name: "  Afraid ", Intensity: intPtr(80)})
	if err != nil {
		t.Fatalf("failed to add the feeling: %v", err)
	}
	if len(updated.Feelings) != 1 || updated.Feelings[0].Name != "afraid" || *updated.Feelings[0].IntensityBefore != 80 {
		t.Errorf("expected the normalised, rated feeling but got %+v", updated.Feelings)
	}

	if _, err := AddMapFeeling(db, otherUserID, mapOfWorry.ID, FeelingInput{Name: "afraid"}); !errors.Is(err, ErrMapOfWorryNotFound) {
		t.Errorf("expected another user to get ErrMapOfWorryNotFound but got %v", err)
	}
	if _, err := AddMapFeeling(db, testUserID, mapOfWorry.ID, FeelingInput{Name: " "}); !errors.Is(err, ErrFeelingNameEmpty) {
		t.Errorf("expected ErrFeelingNameEmpty but got %v", err)
	}
	if _, err := AddMapFeeling(db, testUserID, mapOfWorry.ID, FeelingInput{Name: "afraid", Intensity: intPtr(101)}); !errors.Is(err, ErrFeelingIntensityRange) {
		t.Errorf("expected ErrFeelingIntensityRange but got %v", err)
	}
}

func TestFeelingParentNamesTheRecord(t *testing.T) {
	id := uint(3)
	tests := []struct {
		parent feelingParent
		want   string
	}{
		{feelingParent{ThoughtRecordID: &id}, "thought record 3"},
		{feelingParent{MapOfWorryID: &id}, "map of worry 3"},
		{feelingParent{BehaviouralExperimentID: &id}, "behavioural experiment 3"},
		{feelingParent{}, "no record"},
	}
	for _, test := range tests {
		if got := test.parent.String(); got != test.want {
			t.Errorf("expected %q but got %q", test.want, got)
		}
	}
}

func TestReratingAFeelingOfAnotherRecordIsRejected(t *testing.T) {
	db := setupTestDB(t)
	first, err := CreateThoughtRecord(db, testUserID, CreateThoughtRecordInput{Event: "first", Feelings: []FeelingInput{{Name: "sad", Intensity: intPtr(60)}}})
	if err != nil {
		t.Fatal(err)
	}
	second, err := CreateThoughtRecord(db, testUserID, CreateThoughtRecordInput{Event: "second"})
	if err != nil {
		t.Fatal(err)
	}

	// A mistyped identifier must not quietly rewrite an unrelated entry.
	_, err = ChallengeThoughtRecord(db, testUserID, second.ID, ChallengeInput{
		AlternativeView:         "another view",
		FeelingIntensitiesAfter: map[uint]int{first.Feelings[0].ID: 20},
	})
	if !errors.Is(err, ErrFeelingNotFound) || !strings.Contains(err.Error(), "thought record") {
		t.Fatalf("expected ErrFeelingNotFound naming the record but got %v", err)
	}

	stored, err := GetThoughtRecord(db, testUserID, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Feelings[0].IntensityAfter != nil {
		t.Error("expected the other record's feeling to be untouched")
	}
}

func TestAFailedStatementPartWayThroughAChangeKeepsEverything(t *testing.T) {
	// The rows every case counts before and after the failed operation.
	models := map[string]any{
		"ThoughtRecord":           &ThoughtRecord{},
		"NegativeThought":         &NegativeThought{},
		"Feeling":                 &Feeling{},
		"MapOfWorry":              &MapOfWorry{},
		"BehaviouralExperiment":   &BehaviouralExperiment{},
		"PositiveDataLog":         &PositiveDataLog{},
		"PositiveDataLogEvidence": &PositiveDataLogEvidence{},
		"BeliefRating":            &BeliefRating{},
		"Formulation":             &Formulation{},
		"CognitiveBias":           &CognitiveBias{},
	}

	// fixture holds one of everything, with children, owned by the test user.
	type fixture struct {
		record     *ThoughtRecord
		mapOfWorry *MapOfWorry
		experiment *BehaviouralExperiment
		log        *PositiveDataLog
		formula    *Formulation
		bias       *CognitiveBias
	}
	build := func(t *testing.T, db *gorm.DB) fixture {
		t.Helper()
		var f fixture
		var err error
		if f.record, err = CreateThoughtRecord(db, testUserID, CreateThoughtRecordInput{
			Event:    "an event",
			Thoughts: []ThoughtInput{{Body: "a hot thought", IsHot: true}, {Body: "another thought"}},
			Feelings: []FeelingInput{{Name: "sad", Intensity: intPtr(50)}},
		}); err != nil {
			t.Fatal(err)
		}
		if f.mapOfWorry, err = CreateMapOfWorry(db, testUserID, CreateMapOfWorryInput{Event: "an event", Feelings: []FeelingInput{{Name: "afraid"}}}); err != nil {
			t.Fatal(err)
		}
		if f.experiment, err = CreateBehaviouralExperiment(db, testUserID, CreateBehaviouralExperimentInput{Plan: "a plan", Feelings: []FeelingInput{{Name: "nervous"}}}); err != nil {
			t.Fatal(err)
		}
		if f.log, err = CreatePositiveDataLog(db, testUserID, CreatePositiveDataLogInput{
			Belief: "a belief", Rating: BeliefRatingInput{BeliefPercent: intPtr(80)}, Evidence: []DataLogEvidenceInput{{Body: "something"}},
		}); err != nil {
			t.Fatal(err)
		}
		if f.formula, err = CreateFormulation(db, testUserID, FormulationInput{Beliefs: "a belief"}); err != nil {
			t.Fatal(err)
		}
		if f.bias, err = CreateBias(db, testUserID, "a user bias"); err != nil {
			t.Fatal(err)
		}
		return f
	}

	tests := []struct {
		name  string
		kind  string
		model string
		run   func(db *gorm.DB, f fixture) error
	}{
		{"delete a record whose thoughts fail", "delete", "NegativeThought", func(db *gorm.DB, f fixture) error { return DeleteThoughtRecord(db, testUserID, f.record.ID) }},
		{"delete a record whose feelings fail", "delete", "Feeling", func(db *gorm.DB, f fixture) error { return DeleteThoughtRecord(db, testUserID, f.record.ID) }},
		{"delete a record that fails itself", "delete", "ThoughtRecord", func(db *gorm.DB, f fixture) error { return DeleteThoughtRecord(db, testUserID, f.record.ID) }},
		{"delete a map whose feelings fail", "delete", "Feeling", func(db *gorm.DB, f fixture) error { return DeleteMapOfWorry(db, testUserID, f.mapOfWorry.ID) }},
		{"delete a map that fails itself", "delete", "MapOfWorry", func(db *gorm.DB, f fixture) error { return DeleteMapOfWorry(db, testUserID, f.mapOfWorry.ID) }},
		{"delete an experiment whose feelings fail", "delete", "Feeling", func(db *gorm.DB, f fixture) error {
			return DeleteBehaviouralExperiment(db, testUserID, f.experiment.ID)
		}},
		{"delete an experiment that fails itself", "delete", "BehaviouralExperiment", func(db *gorm.DB, f fixture) error {
			return DeleteBehaviouralExperiment(db, testUserID, f.experiment.ID)
		}},
		{"delete a log whose evidence fails", "delete", "PositiveDataLogEvidence", func(db *gorm.DB, f fixture) error { return DeletePositiveDataLog(db, testUserID, f.log.ID) }},
		{"delete a log whose ratings fail", "delete", "BeliefRating", func(db *gorm.DB, f fixture) error { return DeletePositiveDataLog(db, testUserID, f.log.ID) }},
		{"delete a log that fails itself", "delete", "PositiveDataLog", func(db *gorm.DB, f fixture) error { return DeletePositiveDataLog(db, testUserID, f.log.ID) }},
		{"delete evidence that fails", "delete", "PositiveDataLogEvidence", func(db *gorm.DB, f fixture) error {
			_, err := DeleteDataLogEvidence(db, testUserID, f.log.Evidence[0].ID)
			return err
		}},
		{"delete evidence whose log cannot be touched", "update", "PositiveDataLog", func(db *gorm.DB, f fixture) error {
			_, err := DeleteDataLogEvidence(db, testUserID, f.log.Evidence[0].ID)
			return err
		}},
		{"delete a formulation that fails", "delete", "Formulation", func(db *gorm.DB, f fixture) error { return DeleteFormulation(db, testUserID, f.formula.ID) }},
		{"delete a feeling that fails", "delete", "Feeling", func(db *gorm.DB, f fixture) error { return DeleteFeeling(db, testUserID, f.record.Feelings[0].ID) }},
		{"delete a thought that fails", "delete", "NegativeThought", func(db *gorm.DB, f fixture) error { return DeleteThought(db, testUserID, f.record.Thoughts[1].ID) }},
		{"delete a bias that fails", "delete", "CognitiveBias", func(db *gorm.DB, f fixture) error { return DeleteBias(db, testUserID, f.bias.ID) }},
		{"move the strongest thought when unmarking fails", "update", "NegativeThought", func(db *gorm.DB, f fixture) error {
			_, err := SetHotThought(db, testUserID, f.record.Thoughts[1].ID)
			return err
		}},
		{"update a record that fails", "update", "ThoughtRecord", func(db *gorm.DB, f fixture) error {
			_, err := UpdateThoughtRecord(db, testUserID, f.record.ID, UpdateThoughtRecordInput{Event: stringPtr("changed")})
			return err
		}},
		{"update a map that fails", "update", "MapOfWorry", func(db *gorm.DB, f fixture) error {
			_, err := UpdateMapOfWorry(db, testUserID, f.mapOfWorry.ID, UpdateMapOfWorryInput{Event: stringPtr("changed")})
			return err
		}},
		{"update an experiment that fails", "update", "BehaviouralExperiment", func(db *gorm.DB, f fixture) error {
			_, err := UpdateBehaviouralExperiment(db, testUserID, f.experiment.ID, UpdateBehaviouralExperimentInput{Plan: stringPtr("changed")})
			return err
		}},
		{"rename a bias that fails", "update", "CognitiveBias", func(db *gorm.DB, f fixture) error {
			_, err := RenameBias(db, testUserID, f.bias.ID, "a renamed bias")
			return err
		}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			db := setupTestDB(t)
			f := build(t, db)

			before := map[string]int64{}
			for name, model := range models {
				before[name] = countRows(t, db, model)
			}

			failStatements(t, db, test.kind, test.model)
			if err := test.run(db, f); err == nil || !strings.Contains(err.Error(), "injected write failure") {
				t.Fatalf("expected the failure to be reported but got %v", err)
			}

			for name, model := range models {
				if after := countRows(t, db, model); after != before[name] {
					t.Errorf("expected %d %s rows to survive the failed change but found %d", before[name], name, after)
				}
			}
		})
	}
}
