package internal

import (
	"math"
	"testing"

	"github.com/alexhokl/cbt/database"
	"github.com/alexhokl/cbt/proto"
	"google.golang.org/grpc/codes"
	"gorm.io/gorm"
)

// tooLarge is an identifier that does not fit the 32 bit wire width.
const tooLarge = uint(math.MaxUint32) + 1

func withID(id uint) gorm.Model {
	return gorm.Model{ID: id}
}

func TestToProtoIDRefusesToTruncate(t *testing.T) {
	if got, err := toProtoID(math.MaxUint32); err != nil || got != math.MaxUint32 {
		t.Errorf("expected the largest wire identifier to pass but got %d, %v", got, err)
	}
	// Truncating would hand the client a valid looking identifier pointing at
	// the wrong record.
	if _, err := toProtoID(tooLarge); statusCode(err) != codes.Internal {
		t.Errorf("expected Internal but got %v", err)
	}
}

func TestConvertersReportAnIdentifierBeyondTheWireWidth(t *testing.T) {
	big := tooLarge
	tests := map[string]func() error{
		"bias": func() error {
			_, err := toProtoBiases([]database.CognitiveBias{{Model: withID(tooLarge)}})
			return err
		},
		"thought": func() error {
			_, err := toProtoThought(database.NegativeThought{Model: withID(tooLarge)})
			return err
		},
		"bias of a thought": func() error {
			_, err := toProtoThought(database.NegativeThought{Model: withID(1), Biases: []database.CognitiveBias{{Model: withID(tooLarge)}}})
			return err
		},
		"parent of a thought": func() error {
			_, err := toProtoThought(database.NegativeThought{Model: withID(1), ParentID: &big})
			return err
		},
		"feeling": func() error {
			_, err := toProtoFeelings([]database.Feeling{{Model: withID(tooLarge)}})
			return err
		},
		"thought record": func() error {
			_, err := toProtoThoughtRecords([]database.ThoughtRecord{{Model: withID(tooLarge)}})
			return err
		},
		"thought of a record": func() error {
			_, err := toProtoThoughtRecord(&database.ThoughtRecord{Model: withID(1), Thoughts: []database.NegativeThought{{Model: withID(tooLarge)}}})
			return err
		},
		"feeling of a record": func() error {
			_, err := toProtoThoughtRecord(&database.ThoughtRecord{Model: withID(1), Feelings: []database.Feeling{{Model: withID(tooLarge)}}})
			return err
		},
		"map of worry": func() error {
			_, err := toProtoMapsOfWorry([]database.MapOfWorry{{Model: withID(tooLarge)}})
			return err
		},
		"feeling of a map": func() error {
			_, err := toProtoMapOfWorry(&database.MapOfWorry{Model: withID(1), Feelings: []database.Feeling{{Model: withID(tooLarge)}}})
			return err
		},
		"map a map reworks": func() error {
			_, err := toProtoMapOfWorry(&database.MapOfWorry{Model: withID(1), DerivedFromID: &big})
			return err
		},
		"experiment": func() error {
			_, err := toProtoBehaviouralExperiments([]database.BehaviouralExperiment{{Model: withID(tooLarge)}})
			return err
		},
		"feeling of an experiment": func() error {
			_, err := toProtoBehaviouralExperiment(&database.BehaviouralExperiment{Model: withID(1), Feelings: []database.Feeling{{Model: withID(tooLarge)}}})
			return err
		},
		"data log": func() error {
			_, err := toProtoPositiveDataLogs([]database.PositiveDataLog{{Model: withID(tooLarge)}})
			return err
		},
		"evidence of a log": func() error {
			_, err := toProtoPositiveDataLog(&database.PositiveDataLog{Model: withID(1), Evidence: []database.PositiveDataLogEvidence{{Model: withID(tooLarge)}}})
			return err
		},
		"rating of a log": func() error {
			_, err := toProtoPositiveDataLog(&database.PositiveDataLog{Model: withID(1), Ratings: []database.BeliefRating{{Model: withID(tooLarge)}}})
			return err
		},
		"formulation": func() error {
			_, err := toProtoFormulations([]database.Formulation{{Model: withID(tooLarge)}})
			return err
		},
	}

	for name, convert := range tests {
		t.Run(name, func(t *testing.T) {
			if code := statusCode(convert()); code != codes.Internal {
				t.Errorf("expected Internal but got %v", code)
			}
		})
	}
}

func TestHandlersReportAStoredIdentifierBeyondTheWireWidth(t *testing.T) {
	server := newTestServer(t)
	ctx := authenticatedContext()

	// SQLite assigns 64 bit identifiers, so a row can exist that the wire
	// cannot carry. The handler must fail the request rather than truncate.
	if err := server.DB.Create(&database.CognitiveBias{Model: withID(tooLarge), Name: "a big bias", UserID: testUserID}).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := server.ListBiases(ctx, &proto.ListBiasesRequest{}); statusCode(err) != codes.Internal {
		t.Errorf("expected Internal but got %v", err)
	}
}

func TestBiasHandlersRoundTrip(t *testing.T) {
	server := newTestServer(t)
	ctx := authenticatedContext()

	created, err := server.CreateBias(ctx, &proto.CreateBiasRequest{Name: "  Comparing Myself "})
	if err != nil {
		t.Fatalf("CreateBias failed: %v", err)
	}
	if created.GetName() != "comparing myself" || created.GetIsBuiltin() {
		t.Errorf("expected a normalised user bias but got %v", created)
	}

	renamed, err := server.RenameBias(ctx, &proto.RenameBiasRequest{Id: created.GetId(), Name: "Comparing Myself To Others"})
	if err != nil {
		t.Fatalf("RenameBias failed: %v", err)
	}
	if renamed.GetName() != "comparing myself to others" || renamed.GetId() != created.GetId() {
		t.Errorf("unexpected renamed bias %v", renamed)
	}

	if _, err := server.CreateBias(ctx, &proto.CreateBiasRequest{Name: " "}); statusCode(err) != codes.InvalidArgument {
		t.Errorf("expected an empty name to be InvalidArgument but got %v", err)
	}
	if _, err := server.RenameBias(ctx, &proto.RenameBiasRequest{Id: created.GetId(), Name: ""}); statusCode(err) != codes.InvalidArgument {
		t.Errorf("expected an empty name to be InvalidArgument but got %v", err)
	}

	if _, err := server.DeleteBias(ctx, &proto.DeleteBiasRequest{Id: created.GetId()}); err != nil {
		t.Fatalf("DeleteBias failed: %v", err)
	}
	if _, err := server.DeleteBias(ctx, &proto.DeleteBiasRequest{Id: created.GetId()}); statusCode(err) != codes.NotFound {
		t.Errorf("expected deleting twice to be NotFound but got %v", err)
	}
}

func TestDeleteHandlersRemoveTheRecord(t *testing.T) {
	server := newTestServer(t)
	ctx := authenticatedContext()

	record, err := server.CreateThoughtRecord(ctx, &proto.CreateThoughtRecordRequest{Event: "an event"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := server.DeleteThoughtRecord(ctx, &proto.DeleteThoughtRecordRequest{Id: record.GetId()}); err != nil {
		t.Fatalf("DeleteThoughtRecord failed: %v", err)
	}
	if _, err := server.GetThoughtRecord(ctx, &proto.GetThoughtRecordRequest{Id: record.GetId()}); statusCode(err) != codes.NotFound {
		t.Errorf("expected the deleted record to be NotFound but got %v", err)
	}

	mapOfWorry, err := server.CreateMapOfWorry(ctx, &proto.CreateMapOfWorryRequest{Event: "an event"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := server.DeleteMapOfWorry(ctx, &proto.DeleteMapOfWorryRequest{Id: mapOfWorry.GetId()}); err != nil {
		t.Fatalf("DeleteMapOfWorry failed: %v", err)
	}
	if _, err := server.GetMapOfWorry(ctx, &proto.GetMapOfWorryRequest{Id: mapOfWorry.GetId()}); statusCode(err) != codes.NotFound {
		t.Errorf("expected the deleted map to be NotFound but got %v", err)
	}

	log, err := server.CreatePositiveDataLog(ctx, &proto.CreatePositiveDataLogRequest{Belief: "a belief"})
	if err != nil {
		t.Fatal(err)
	}
	withEvidence, err := server.AddDataLogEvidence(ctx, &proto.AddDataLogEvidenceRequest{LogId: log.GetId(), Evidence: &proto.DataLogEvidenceInput{Body: "something"}})
	if err != nil {
		t.Fatal(err)
	}
	afterDelete, err := server.DeleteDataLogEvidence(ctx, &proto.DeleteDataLogEvidenceRequest{Id: withEvidence.GetEvidence()[0].GetId()})
	if err != nil {
		t.Fatalf("DeleteDataLogEvidence failed: %v", err)
	}
	if afterDelete.GetId() != log.GetId() || len(afterDelete.GetEvidence()) != 0 {
		t.Errorf("expected the log without its evidence but got %v", afterDelete)
	}
}

func TestListHandlersReportAFailingDatabase(t *testing.T) {
	server := newTestServer(t)
	ctx := authenticatedContext()
	sqlDB, err := server.DB.DB()
	if err != nil {
		t.Fatal(err)
	}
	_ = sqlDB.Close()

	tests := map[string]func() error{
		"ListThoughtRecords": func() error {
			_, err := server.ListThoughtRecords(ctx, &proto.ListThoughtRecordsRequest{})
			return err
		},
		"ListMapsOfWorry": func() error {
			_, err := server.ListMapsOfWorry(ctx, &proto.ListMapsOfWorryRequest{})
			return err
		},
		"ListBehaviouralExperiments": func() error {
			_, err := server.ListBehaviouralExperiments(ctx, &proto.ListBehaviouralExperimentsRequest{})
			return err
		},
		"ListPositiveDataLogs": func() error {
			_, err := server.ListPositiveDataLogs(ctx, &proto.ListPositiveDataLogsRequest{})
			return err
		},
		"ListFormulations": func() error {
			_, err := server.ListFormulations(ctx, &proto.ListFormulationsRequest{})
			return err
		},
		"ListBiases": func() error {
			_, err := server.ListBiases(ctx, &proto.ListBiasesRequest{})
			return err
		},
	}
	for name, list := range tests {
		t.Run(name, func(t *testing.T) {
			if code := statusCode(list()); code != codes.Internal {
				t.Errorf("expected Internal but got %v", code)
			}
		})
	}
}
