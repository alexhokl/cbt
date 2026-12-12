import 'package:cbt/proto/record.pbgrpc.dart';
import 'package:cbt/services/record_service.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:grpc/grpc.dart';
import 'package:protobuf/protobuf.dart';
import 'package:protobuf/well_known_types/google/protobuf/empty.pb.dart';

/// FakeRecordServer is an in-process cbt server. Each call is recorded with
/// its request and answered by the handler registered for the method; a
/// method with no handler fails with UNIMPLEMENTED.
///
/// The generated base class declares one abstract method per RPC; they are
/// all answered by [noSuchMethod] so a test only spells out the methods it
/// uses.
class FakeRecordServer extends RecordServiceBase {
  final Map<Symbol, Object Function(GeneratedMessage request)> _handlers = {};
  final List<(Symbol, GeneratedMessage)> calls = [];

  /// Answers [method] with what [respond] returns for the request. [Res] must
  /// be the response type of the method, so the returned future has the type
  /// the generated server expects.
  void on<Req extends GeneratedMessage, Res extends GeneratedMessage>(
    Symbol method,
    Res Function(Req request) respond,
  ) {
    _handlers[method] = (request) =>
        Future<Res>.sync(() => respond(request as Req));
  }

  /// Fails [method] with [error].
  void fail(Symbol method, GrpcError error) {
    _handlers[method] = (_) => throw error;
  }

  /// The request of the last call to [method].
  T lastRequest<T extends GeneratedMessage>(Symbol method) =>
      calls.lastWhere((c) => c.$1 == method).$2 as T;

  @override
  dynamic noSuchMethod(Invocation invocation) {
    final request = invocation.positionalArguments[1] as GeneratedMessage;
    calls.add((invocation.memberName, request));
    final handler = _handlers[invocation.memberName];
    if (handler == null) {
      throw GrpcError.unimplemented('${invocation.memberName}');
    }
    return handler(request);
  }
}

ThoughtRecord record(int id) => ThoughtRecord()..id = id;

void main() {
  late Server server;
  late FakeRecordServer fake;
  late RecordService service;

  setUp(() async {
    fake = FakeRecordServer();
    server = Server.create(services: [fake]);
    await server.serve(address: 'localhost', port: 0);
    service = RecordService(host: 'localhost', port: server.port!);
  });

  tearDown(() async {
    await service.shutdown();
    await server.shutdown();
  });

  test('defaults to a local server and dials loopback in the clear', () {
    final local = RecordService();
    expect(local.host, 'localhost');
    expect(local.port, 8080);
    expect(local.requireSecureConnection(), isFalse);
    expect(
      RecordService(
        host: 'cbt.some-name.ts.net',
        port: 443,
      ).requireSecureConnection(),
      isTrue,
    );
  });

  group('thought records', () {
    test('lists records, passing the filters only when given', () async {
      fake.on<ListThoughtRecordsRequest, ListThoughtRecordsResponse>(
        #listThoughtRecords,
        (_) => ListThoughtRecordsResponse()..records.addAll([record(1)]),
      );

      final all = await service.listThoughtRecords();
      expect(all.map((r) => r.id), [1]);
      final unfiltered = fake.lastRequest<ListThoughtRecordsRequest>(
        #listThoughtRecords,
      );
      expect(unfiltered.hasChallenged(), isFalse);
      expect(unfiltered.search, '');

      await service.listThoughtRecords(challenged: false, search: 'train');
      final filtered = fake.lastRequest<ListThoughtRecordsRequest>(
        #listThoughtRecords,
      );
      expect(filtered.hasChallenged(), isTrue);
      expect(filtered.challenged, isFalse);
      expect(filtered.search, 'train');
    });

    test('gets, creates, updates, challenges and deletes a record', () async {
      fake
        ..on<GetThoughtRecordRequest, ThoughtRecord>(
          #getThoughtRecord,
          (r) => record(r.id),
        )
        ..on<CreateThoughtRecordRequest, ThoughtRecord>(
          #createThoughtRecord,
          (r) => record(10)..event = r.event,
        )
        ..on<UpdateThoughtRecordRequest, ThoughtRecord>(
          #updateThoughtRecord,
          (r) => record(r.id)..event = r.event,
        )
        ..on<ChallengeThoughtRecordRequest, ThoughtRecord>(
          #challengeThoughtRecord,
          (r) => record(r.id)..alternativeView = r.alternativeView,
        )
        ..on<DeleteThoughtRecordRequest, Empty>(
          #deleteThoughtRecord,
          (_) => Empty(),
        );

      expect((await service.getThoughtRecord(3)).id, 3);
      expect(
        (await service.createThoughtRecord(
          CreateThoughtRecordRequest()..event = 'a meeting',
        )).event,
        'a meeting',
      );
      expect(
        (await service.updateThoughtRecord(
          UpdateThoughtRecordRequest()
            ..id = 3
            ..event = 'moved',
        )).event,
        'moved',
      );
      expect(
        (await service.challengeThoughtRecord(
          ChallengeThoughtRecordRequest()
            ..id = 3
            ..alternativeView = 'maybe not',
        )).alternativeView,
        'maybe not',
      );
      await service.deleteThoughtRecord(3);
      expect(
        fake.lastRequest<DeleteThoughtRecordRequest>(#deleteThoughtRecord).id,
        3,
      );
    });

    test('adds, marks and deletes thoughts and feelings', () async {
      fake
        ..on<AddThoughtRequest, ThoughtRecord>(
          #addThought,
          (r) => record(r.recordId),
        )
        ..on<DeleteThoughtRequest, ThoughtRecord>(
          #deleteThought,
          (_) => record(3),
        )
        ..on<SetHotThoughtRequest, ThoughtRecord>(
          #setHotThought,
          (_) => record(3),
        )
        ..on<SetThoughtEvidenceRequest, ThoughtRecord>(
          #setThoughtEvidence,
          (_) => record(3),
        )
        ..on<AddFeelingRequest, ThoughtRecord>(
          #addFeeling,
          (r) => record(r.recordId),
        )
        ..on<DeleteFeelingRequest, Empty>(#deleteFeeling, (_) => Empty());

      await service.addThought(3, ThoughtInput()..body = 'they forgot me');
      final add = fake.lastRequest<AddThoughtRequest>(#addThought);
      expect(add.recordId, 3);
      expect(add.thought.body, 'they forgot me');

      await service.deleteThought(7);
      expect(fake.lastRequest<DeleteThoughtRequest>(#deleteThought).id, 7);

      await service.setHotThought(7);
      expect(fake.lastRequest<SetHotThoughtRequest>(#setHotThought).id, 7);

      await service.setThoughtEvidence(7, 'the invite went to everyone');
      final evidence = fake.lastRequest<SetThoughtEvidenceRequest>(
        #setThoughtEvidence,
      );
      expect(evidence.id, 7);
      expect(evidence.evidence, 'the invite went to everyone');

      await service.addFeeling(
        3,
        FeelingInput()
          ..name = 'anxious'
          ..intensity = 80,
      );
      final feeling = fake.lastRequest<AddFeelingRequest>(#addFeeling);
      expect(feeling.recordId, 3);
      expect(feeling.feeling.name, 'anxious');

      await service.deleteFeeling(4);
      expect(fake.lastRequest<DeleteFeelingRequest>(#deleteFeeling).id, 4);
    });
  });

  test('lists, gets, creates, updates and deletes maps of worry', () async {
    fake
      ..on<ListMapsOfWorryRequest, ListMapsOfWorryResponse>(
        #listMapsOfWorry,
        (_) => ListMapsOfWorryResponse()..maps.add(MapOfWorry()..id = 2),
      )
      ..on<GetMapOfWorryRequest, GetMapOfWorryResponse>(
        #getMapOfWorry,
        (r) => GetMapOfWorryResponse()..map = (MapOfWorry()..id = r.id),
      )
      ..on<CreateMapOfWorryRequest, MapOfWorry>(
        #createMapOfWorry,
        (r) => MapOfWorry()
          ..id = 5
          ..event = r.event,
      )
      ..on<UpdateMapOfWorryRequest, MapOfWorry>(
        #updateMapOfWorry,
        (r) => MapOfWorry()..id = r.id,
      )
      ..on<DeleteMapOfWorryRequest, Empty>(#deleteMapOfWorry, (_) => Empty());

    expect((await service.listMapsOfWorry(search: 'exam')).single.id, 2);
    expect(
      fake.lastRequest<ListMapsOfWorryRequest>(#listMapsOfWorry).search,
      'exam',
    );
    expect((await service.getMapOfWorry(2)).map.id, 2);
    expect(
      (await service.createMapOfWorry(
        CreateMapOfWorryRequest()..event = 'exam',
      )).event,
      'exam',
    );
    expect(
      (await service.updateMapOfWorry(UpdateMapOfWorryRequest()..id = 2)).id,
      2,
    );
    await service.deleteMapOfWorry(2);
    expect(fake.lastRequest<DeleteMapOfWorryRequest>(#deleteMapOfWorry).id, 2);
  });

  test('handles the behavioural experiment calls', () async {
    BehaviouralExperiment experiment(int id) =>
        BehaviouralExperiment()..id = id;
    fake
      ..on<
        ListBehaviouralExperimentsRequest,
        ListBehaviouralExperimentsResponse
      >(
        #listBehaviouralExperiments,
        (_) =>
            ListBehaviouralExperimentsResponse()
              ..experiments.add(experiment(1)),
      )
      ..on<GetBehaviouralExperimentRequest, BehaviouralExperiment>(
        #getBehaviouralExperiment,
        (r) => experiment(r.id),
      )
      ..on<CreateBehaviouralExperimentRequest, BehaviouralExperiment>(
        #createBehaviouralExperiment,
        (_) => experiment(2),
      )
      ..on<UpdateBehaviouralExperimentRequest, BehaviouralExperiment>(
        #updateBehaviouralExperiment,
        (r) => experiment(r.id),
      )
      ..on<CompleteBehaviouralExperimentRequest, BehaviouralExperiment>(
        #completeBehaviouralExperiment,
        (r) => experiment(r.id),
      )
      ..on<DeleteBehaviouralExperimentRequest, Empty>(
        #deleteBehaviouralExperiment,
        (_) => Empty(),
      )
      ..on<AddExperimentFeelingRequest, BehaviouralExperiment>(
        #addExperimentFeeling,
        (r) => experiment(r.experimentId),
      );

    expect((await service.listBehaviouralExperiments()).single.id, 1);
    expect(
      fake
          .lastRequest<ListBehaviouralExperimentsRequest>(
            #listBehaviouralExperiments,
          )
          .hasCompleted(),
      isFalse,
    );
    await service.listBehaviouralExperiments(completed: true, search: 'call');
    final filtered = fake.lastRequest<ListBehaviouralExperimentsRequest>(
      #listBehaviouralExperiments,
    );
    expect(filtered.completed, isTrue);
    expect(filtered.search, 'call');

    expect((await service.getBehaviouralExperiment(4)).id, 4);
    expect(
      (await service.createBehaviouralExperiment(
        CreateBehaviouralExperimentRequest(),
      )).id,
      2,
    );
    expect(
      (await service.updateBehaviouralExperiment(
        UpdateBehaviouralExperimentRequest()..id = 4,
      )).id,
      4,
    );
    expect(
      (await service.completeBehaviouralExperiment(
        CompleteBehaviouralExperimentRequest()..id = 4,
      )).id,
      4,
    );
    expect(
      (await service.addExperimentFeeling(4, FeelingInput()..name = 'calm')).id,
      4,
    );
    expect(
      fake
          .lastRequest<AddExperimentFeelingRequest>(#addExperimentFeeling)
          .feeling
          .name,
      'calm',
    );
    await service.deleteBehaviouralExperiment(4);
    expect(
      fake
          .lastRequest<DeleteBehaviouralExperimentRequest>(
            #deleteBehaviouralExperiment,
          )
          .id,
      4,
    );
  });

  test('handles the positive data log calls', () async {
    PositiveDataLog log(int id) => PositiveDataLog()..id = id;
    fake
      ..on<ListPositiveDataLogsRequest, ListPositiveDataLogsResponse>(
        #listPositiveDataLogs,
        (_) => ListPositiveDataLogsResponse()..logs.add(log(1)),
      )
      ..on<GetPositiveDataLogRequest, PositiveDataLog>(
        #getPositiveDataLog,
        (r) => log(r.id),
      )
      ..on<CreatePositiveDataLogRequest, PositiveDataLog>(
        #createPositiveDataLog,
        (_) => log(2),
      )
      ..on<UpdatePositiveDataLogRequest, PositiveDataLog>(
        #updatePositiveDataLog,
        (r) => log(r.id),
      )
      ..on<DeletePositiveDataLogRequest, Empty>(
        #deletePositiveDataLog,
        (_) => Empty(),
      )
      ..on<AddDataLogEvidenceRequest, PositiveDataLog>(
        #addDataLogEvidence,
        (r) => log(r.logId),
      )
      ..on<DeleteDataLogEvidenceRequest, PositiveDataLog>(
        #deleteDataLogEvidence,
        (_) => log(1),
      )
      ..on<RateBeliefsRequest, PositiveDataLog>(#rateBeliefs, (_) => log(1));

    expect((await service.listPositiveDataLogs(search: 'work')).single.id, 1);
    expect(
      fake
          .lastRequest<ListPositiveDataLogsRequest>(#listPositiveDataLogs)
          .search,
      'work',
    );
    expect((await service.getPositiveDataLog(1)).id, 1);
    expect(
      (await service.createPositiveDataLog(CreatePositiveDataLogRequest())).id,
      2,
    );
    expect(
      (await service.updatePositiveDataLog(
        UpdatePositiveDataLogRequest()..id = 1,
      )).id,
      1,
    );
    expect(
      (await service.addDataLogEvidence(
        1,
        DataLogEvidenceInput()..body = 'finished the report early',
      )).id,
      1,
    );
    expect(
      fake
          .lastRequest<AddDataLogEvidenceRequest>(#addDataLogEvidence)
          .evidence
          .body,
      'finished the report early',
    );
    expect((await service.deleteDataLogEvidence(6)).id, 1);
    expect(
      fake.lastRequest<DeleteDataLogEvidenceRequest>(#deleteDataLogEvidence).id,
      6,
    );
    expect((await service.rateBeliefs(RateBeliefsRequest()..logId = 1)).id, 1);
    await service.deletePositiveDataLog(1);
    expect(
      fake.lastRequest<DeletePositiveDataLogRequest>(#deletePositiveDataLog).id,
      1,
    );
  });

  test('handles the formulation calls', () async {
    Formulation formulation(int id) => Formulation()..id = id;
    fake
      ..on<ListFormulationsRequest, ListFormulationsResponse>(
        #listFormulations,
        (_) => ListFormulationsResponse()..formulations.add(formulation(1)),
      )
      ..on<GetFormulationRequest, Formulation>(
        #getFormulation,
        (r) => formulation(r.id),
      )
      ..on<CreateFormulationRequest, Formulation>(
        #createFormulation,
        (_) => formulation(2),
      )
      ..on<UpdateFormulationRequest, Formulation>(
        #updateFormulation,
        (r) => formulation(r.id),
      )
      ..on<DeleteFormulationRequest, Empty>(#deleteFormulation, (_) => Empty());

    expect((await service.listFormulations(search: 'school')).single.id, 1);
    expect(
      fake.lastRequest<ListFormulationsRequest>(#listFormulations).search,
      'school',
    );
    expect((await service.getFormulation(1)).id, 1);
    expect((await service.createFormulation(CreateFormulationRequest())).id, 2);
    expect(
      (await service.updateFormulation(UpdateFormulationRequest()..id = 1)).id,
      1,
    );
    await service.deleteFormulation(1);
    expect(
      fake.lastRequest<DeleteFormulationRequest>(#deleteFormulation).id,
      1,
    );
  });

  test('lists, creates and deletes cognitive biases', () async {
    fake
      ..on<ListBiasesRequest, ListBiasesResponse>(
        #listBiases,
        (_) => ListBiasesResponse()
          ..biases.add(
            CognitiveBias()
              ..id = 1
              ..name = 'catastrophising',
          ),
      )
      ..on<CreateBiasRequest, CognitiveBias>(
        #createBias,
        (r) => CognitiveBias()
          ..id = 9
          ..name = r.name,
      )
      ..on<DeleteBiasRequest, Empty>(#deleteBias, (_) => Empty());

    expect((await service.listBiases()).single.name, 'catastrophising');
    expect((await service.createBias('fortune telling')).id, 9);
    await service.deleteBias(9);
    expect(fake.lastRequest<DeleteBiasRequest>(#deleteBias).id, 9);
  });

  group('failures', () {
    test('turn a status into a RecordException with its message', () async {
      fake.fail(#getThoughtRecord, GrpcError.notFound('record not found'));

      await expectLater(
        service.getThoughtRecord(3),
        throwsA(
          isA<RecordException>()
              .having((e) => e.message, 'message', 'record not found')
              .having((e) => e.grpcError?.code, 'code', StatusCode.notFound),
        ),
      );
    });

    test('use the code name when the server sends no message', () async {
      // A method with no handler is answered with UNIMPLEMENTED.
      await expectLater(
        service.deleteBias(1),
        throwsA(
          isA<RecordException>().having(
            (e) => e.grpcError?.code,
            'code',
            StatusCode.unimplemented,
          ),
        ),
      );
    });

    test('reconnect after a shutdown', () async {
      fake.on<GetThoughtRecordRequest, ThoughtRecord>(
        #getThoughtRecord,
        (r) => record(r.id),
      );

      expect((await service.getThoughtRecord(1)).id, 1);
      await service.shutdown();
      expect((await service.getThoughtRecord(2)).id, 2);
    });

    test('report an unreachable server', () async {
      final port = server.port!;
      await server.shutdown();
      final unreachable = RecordService(host: 'localhost', port: port);
      addTearDown(unreachable.shutdown);

      await expectLater(
        unreachable.listBiases(),
        throwsA(isA<RecordException>()),
      );
    });
  });
}
