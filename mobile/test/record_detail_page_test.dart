import 'package:cbt/proto/record.pb.dart';
import 'package:cbt/services/record_service.dart';
import 'package:cbt/widgets/record_detail_page.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart';

import 'challenge_page_test.dart'
    show FakeChallengeRequest, MockRecordService, wrap;
import 'page_test_helpers.dart';

ThoughtRecord buildDetail({
  bool isFactual = false,
  List<CognitiveBias> biases = const <CognitiveBias>[],
}) {
  return ThoughtRecord()
    ..id = 3
    ..event = 'the last train was cancelled'
    ..createdAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 25))
    ..updatedAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 25))
    ..thoughts.add(
      NegativeThought()
        ..id = 7
        ..body = 'I will not get home before midnight'
        ..isFactual = isFactual
        ..biases.addAll(biases),
    );
}

void main() {
  setUpAll(() {
    registerFallbackValue(FakeChallengeRequest());
  });

  late MockRecordService service;

  setUp(() {
    service = MockRecordService();
  });

  testWidgets('shows nothing against a thought that has not been judged', (
    tester,
  ) async {
    when(
      () => service.getThoughtRecord(3),
    ).thenAnswer((_) async => buildDetail());

    await tester.pumpWidget(
      wrap(RecordDetailPage(recordId: 3, service: service)),
    );
    await tester.pumpAndSettle();

    // Carrying no biases is the state every thought starts in, so a freshly
    // written thought must not read as though it had been judged accurate.
    expect(find.text('accurate'), findsNothing);
    expect(find.byType(Chip), findsNothing);
    expect(find.textContaining('Still believe'), findsNothing);
  });

  testWidgets('shows the evidence and how much a thought is still believed', (
    tester,
  ) async {
    final record = buildDetail()
      ..evidenceForAlternative = 'the timetable lists a signal fault'
      ..thoughts.first.beliefAfter = 40;
    when(() => service.getThoughtRecord(3)).thenAnswer((_) async => record);

    await tester.pumpWidget(
      wrap(RecordDetailPage(recordId: 3, service: service)),
    );
    await tester.pumpAndSettle();

    expect(find.text('Evidence for it'), findsOneWidget);
    expect(find.text('the timetable lists a signal fault'), findsOneWidget);
    expect(find.text('Still believe 40%'), findsOneWidget);
  });

  testWidgets('marks a thought that was judged accurate', (tester) async {
    when(
      () => service.getThoughtRecord(3),
    ).thenAnswer((_) async => buildDetail(isFactual: true));

    await tester.pumpWidget(
      wrap(RecordDetailPage(recordId: 3, service: service)),
    );
    await tester.pumpAndSettle();

    expect(find.text('accurate'), findsOneWidget);
  });

  testWidgets('shows the biases instead when the thought was distorted', (
    tester,
  ) async {
    when(() => service.getThoughtRecord(3)).thenAnswer(
      (_) async => buildDetail(
        biases: [
          CognitiveBias()
            ..id = 2
            ..name = 'mind-reading'
            ..isBuiltin = true,
        ],
      ),
    );

    await tester.pumpWidget(
      wrap(RecordDetailPage(recordId: 3, service: service)),
    );
    await tester.pumpAndSettle();

    expect(find.text('mind-reading'), findsOneWidget);
    expect(find.text('accurate'), findsNothing);
  });

  testWidgets('shows the evidence for a thought', (tester) async {
    final record = buildDetail()
      ..thoughts.first.evidence = 'two of the last five trains ran late';
    when(() => service.getThoughtRecord(3)).thenAnswer((_) async => record);

    await tester.pumpWidget(
      wrap(RecordDetailPage(recordId: 3, service: service)),
    );
    await tester.pumpAndSettle();

    expect(
      find.text('Evidence: two of the last five trains ran late'),
      findsOneWidget,
    );
  });

  testWidgets('adds evidence to a thought after it was written', (
    tester,
  ) async {
    when(
      () => service.getThoughtRecord(3),
    ).thenAnswer((_) async => buildDetail());
    when(() => service.setThoughtEvidence(7, any())).thenAnswer(
      (invocation) async => buildDetail()
        ..thoughts.first.evidence = invocation.positionalArguments[1] as String,
    );

    await tester.pumpWidget(
      wrap(RecordDetailPage(recordId: 3, service: service)),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.text('I will not get home before midnight'));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('thoughtEvidence')),
      'the replacement bus takes two hours',
    );
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    verify(
      () =>
          service.setThoughtEvidence(7, 'the replacement bus takes two hours'),
    ).called(1);
    expect(
      find.text('Evidence: the replacement bus takes two hours'),
      findsOneWidget,
    );
    // Adding evidence is not working the record through.
    verifyNever(() => service.challengeThoughtRecord(any()));
  });
  Finder appBarIcon(IconData icon) =>
      find.descendant(of: find.byType(AppBar), matching: find.byIcon(icon));

  testWidgets('shows a worked-through record with its feelings', (
    tester,
  ) async {
    final record = buildDetail()
      ..occurredAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 24, 12))
      ..challengedAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 26, 12))
      ..alternativeView = 'the next train is in twenty minutes'
      ..feelingsNow = 'calmer'
      ..thoughts.first.isHot = true
      ..feelings.addAll([
        Feeling()
          ..id = 1
          ..name = 'anxious'
          ..intensityBefore = 80
          ..intensityAfter = 30,
        Feeling()
          ..id = 2
          ..name = 'frustrated',
      ]);
    when(() => service.getThoughtRecord(3)).thenAnswer((_) async => record);

    await tester.pumpWidget(
      wrap(RecordDetailPage(recordId: 3, service: service)),
    );
    await tester.pumpAndSettle();

    expect(find.text('Worked through on Sep 26, 2026'), findsOneWidget);
    expect(find.text('Sep 24, 2026'), findsOneWidget);
    expect(find.byIcon(Icons.local_fire_department_outlined), findsOneWidget);
    await tester.scrollUntilVisible(
      find.text('calmer'),
      200,
      scrollable: find.byType(Scrollable).first,
    );
    expect(find.text('80% → 30%'), findsOneWidget);
    expect(find.text('Not rated'), findsOneWidget);
    expect(find.text('the next train is in twenty minutes'), findsOneWidget);
    // A record that has been worked through is not offered again.
    expect(find.text('Work through this'), findsNothing);
  });

  testWidgets('shows a load failure and tries again', (tester) async {
    var calls = 0;
    when(() => service.getThoughtRecord(3)).thenAnswer((_) async {
      calls++;
      if (calls == 1) {
        throw RecordException('unavailable');
      }
      return buildDetail();
    });

    await tester.pumpWidget(
      wrap(RecordDetailPage(recordId: 3, service: service)),
    );
    await tester.pumpAndSettle();

    expect(find.text('Could not reach the server.'), findsOneWidget);
    expect(find.byType(FloatingActionButton), findsNothing);
    await tester.tap(find.text('Try again'));
    await tester.pumpAndSettle();

    expect(find.text('Not worked through yet'), findsOneWidget);
  });

  testWidgets('deletes the record once confirmed', (tester) async {
    when(
      () => service.getThoughtRecord(3),
    ).thenAnswer((_) async => buildDetail());
    when(() => service.deleteThoughtRecord(3)).thenAnswer((_) async {});

    await pumpPushed(tester, RecordDetailPage(recordId: 3, service: service));
    await tester.tap(appBarIcon(Icons.delete_outline));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();
    verifyNever(() => service.deleteThoughtRecord(any()));

    await tester.tap(appBarIcon(Icons.delete_outline));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Delete'));
    await tester.pumpAndSettle();

    verify(() => service.deleteThoughtRecord(3)).called(1);
    expect(find.text('launcher'), findsOneWidget);
  });

  testWidgets('shows why the record could not be deleted', (tester) async {
    when(
      () => service.getThoughtRecord(3),
    ).thenAnswer((_) async => buildDetail());
    when(
      () => service.deleteThoughtRecord(3),
    ).thenThrow(RecordException('permission denied'));

    await tester.pumpWidget(
      wrap(RecordDetailPage(recordId: 3, service: service)),
    );
    await tester.pumpAndSettle();
    await tester.tap(appBarIcon(Icons.delete_outline));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Delete'));
    await tester.pumpAndSettle();

    expect(find.text('permission denied'), findsOneWidget);
  });

  testWidgets('keeps the evidence when the dialog is cancelled or fails', (
    tester,
  ) async {
    when(
      () => service.getThoughtRecord(3),
    ).thenAnswer((_) async => buildDetail());
    when(
      () => service.setThoughtEvidence(7, any()),
    ).thenThrow(RecordException('thought not found'));

    await tester.pumpWidget(
      wrap(RecordDetailPage(recordId: 3, service: service)),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.text('I will not get home before midnight'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();
    verifyNever(() => service.setThoughtEvidence(any(), any()));

    await tester.tap(find.text('I will not get home before midnight'));
    await tester.pumpAndSettle();
    await tester.enterText(find.byKey(const Key('thoughtEvidence')), 'x');
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    expect(find.text('thought not found'), findsOneWidget);
  });

  testWidgets('opens the edit and challenge pages, then reloads', (
    tester,
  ) async {
    when(
      () => service.getThoughtRecord(3),
    ).thenAnswer((_) async => buildDetail());
    when(() => service.listBiases()).thenAnswer((_) async => []);

    await tester.pumpWidget(
      wrap(RecordDetailPage(recordId: 3, service: service)),
    );
    await tester.pumpAndSettle();

    await tester.tap(appBarIcon(Icons.edit_outlined));
    await tester.pumpAndSettle();
    expect(
      find.widgetWithText(TextField, 'the last train was cancelled'),
      findsOneWidget,
    );
    await tester.pageBack();
    await tester.pumpAndSettle();

    await tester.tap(find.text('Work through this'));
    await tester.pumpAndSettle();
    expect(find.text('Working through record 3'), findsOneWidget);
    await tester.pageBack();
    await tester.pumpAndSettle();

    verify(() => service.getThoughtRecord(3)).called(3);
  });
}
