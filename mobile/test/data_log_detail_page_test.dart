import 'package:cbt/proto/record.pb.dart';
import 'package:cbt/services/record_service.dart';
import 'package:cbt/widgets/data_log_detail_page.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart';

import 'challenge_page_test.dart' show MockRecordService, wrap;
import 'page_test_helpers.dart';

class FakeRateBeliefsRequest extends Fake implements RateBeliefsRequest {}

class FakeDataLogEvidenceInput extends Fake implements DataLogEvidenceInput {}

PositiveDataLog buildLog() {
  return PositiveDataLog()
    ..id = 4
    ..belief = 'I am always late'
    ..alternativeBelief = 'I am on time for most things'
    ..ratings.add(
      BeliefRating()
        ..id = 1
        ..ratedAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 25, 12))
        ..beliefPercent = 70
        ..alternativePercent = 30,
    )
    ..ratings.add(
      BeliefRating()
        ..id = 2
        ..ratedAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 27, 12))
        ..alternativePercent = 45,
    )
    ..evidence.add(
      DataLogEvidence()
        ..id = 7
        ..body = 'arrived early for the dentist'
        ..createdAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 26, 12)),
    );
}

void main() {
  setUpAll(() {
    registerFallbackValue(FakeRateBeliefsRequest());
    registerFallbackValue(FakeDataLogEvidenceInput());
  });

  late MockRecordService service;

  setUp(() {
    service = MockRecordService();
    when(
      () => service.getPositiveDataLog(4),
    ).thenAnswer((_) async => buildLog());
  });

  testWidgets('shows every rating and the evidence', (tester) async {
    await tester.pumpWidget(
      wrap(DataLogDetailPage(logId: 4, service: service)),
    );
    await tester.pumpAndSettle();

    expect(find.text('I am always late'), findsOneWidget);
    expect(find.text('I am on time for most things'), findsOneWidget);
    expect(find.textContaining('Belief 70% · alternative 30%'), findsOneWidget);
    expect(
      find.textContaining('Belief Not rated · alternative 45%'),
      findsOneWidget,
    );
    expect(find.text('arrived early for the dentist'), findsOneWidget);
  });

  testWidgets('adds a rating without one for the untouched belief', (
    tester,
  ) async {
    when(() => service.rateBeliefs(any())).thenAnswer((_) async => buildLog());

    await tester.pumpWidget(
      wrap(DataLogDetailPage(logId: 4, service: service)),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.text('Rate again'));
    await tester.pumpAndSettle();

    // Saving with neither slider moved would record nothing.
    await tester.tap(find.widgetWithText(FilledButton, 'Save'));
    await tester.pumpAndSettle();
    expect(find.textContaining('Move at least one slider'), findsOneWidget);
    verifyNever(() => service.rateBeliefs(any()));

    await tester.tap(
      find.descendant(
        of: find.byKey(const Key('rerateAlternative')),
        matching: find.byType(Slider),
      ),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Save'));
    await tester.pumpAndSettle();

    final captured =
        verify(() => service.rateBeliefs(captureAny())).captured.single
            as RateBeliefsRequest;
    expect(captured.logId, 4);
    expect(captured.hasBeliefPercent(), isFalse);
    expect(captured.alternativePercent, 50);
  });

  testWidgets('adds a row of evidence', (tester) async {
    when(
      () => service.addDataLogEvidence(any(), any()),
    ).thenAnswer((_) async => buildLog());

    await tester.pumpWidget(
      wrap(DataLogDetailPage(logId: 4, service: service)),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.widgetWithText(FloatingActionButton, 'Add evidence'));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('newEvidence')),
      'caught the first train on Monday',
    );
    await tester.tap(find.widgetWithText(FilledButton, 'Save'));
    await tester.pumpAndSettle();

    final captured =
        verify(
              () => service.addDataLogEvidence(4, captureAny()),
            ).captured.single
            as DataLogEvidenceInput;
    expect(captured.body, 'caught the first train on Monday');
    expect(captured.hasNotedAt(), isFalse);
  });

  testWidgets('shows a load failure and tries again', (tester) async {
    var calls = 0;
    when(() => service.getPositiveDataLog(4)).thenAnswer((_) async {
      calls++;
      if (calls == 1) {
        throw RecordException('unavailable');
      }
      return buildLog();
    });

    await tester.pumpWidget(
      wrap(DataLogDetailPage(logId: 4, service: service)),
    );
    await tester.pumpAndSettle();

    expect(find.text('Could not reach the server.'), findsOneWidget);
    expect(find.text('unavailable'), findsOneWidget);
    expect(find.byType(FloatingActionButton), findsNothing);

    await tester.tap(find.text('Try again'));
    await tester.pumpAndSettle();

    expect(find.text('I am always late'), findsOneWidget);
  });

  testWidgets('deletes the log once confirmed', (tester) async {
    when(() => service.deletePositiveDataLog(4)).thenAnswer((_) async {});

    await pumpPushed(tester, DataLogDetailPage(logId: 4, service: service));
    await tester.tap(
      find.descendant(
        of: find.byType(AppBar),
        matching: find.byIcon(Icons.delete_outline),
      ),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();
    verifyNever(() => service.deletePositiveDataLog(any()));

    await tester.tap(
      find.descendant(
        of: find.byType(AppBar),
        matching: find.byIcon(Icons.delete_outline),
      ),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.text('Delete'));
    await tester.pumpAndSettle();

    verify(() => service.deletePositiveDataLog(4)).called(1);
    expect(find.text('launcher'), findsOneWidget);
  });

  testWidgets('shows why the log could not be deleted', (tester) async {
    when(
      () => service.deletePositiveDataLog(4),
    ).thenThrow(RecordException('permission denied'));

    await tester.pumpWidget(
      wrap(DataLogDetailPage(logId: 4, service: service)),
    );
    await tester.pumpAndSettle();
    await tester.tap(
      find.descendant(
        of: find.byType(AppBar),
        matching: find.byIcon(Icons.delete_outline),
      ),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.text('Delete'));
    await tester.pumpAndSettle();

    expect(find.text('permission denied'), findsOneWidget);
    expect(find.text('I am always late'), findsOneWidget);
  });

  testWidgets('deletes a row of evidence once confirmed', (tester) async {
    when(
      () => service.deleteDataLogEvidence(7),
    ).thenAnswer((_) async => buildLog()..evidence.clear());

    await tester.pumpWidget(
      wrap(DataLogDetailPage(logId: 4, service: service)),
    );
    await tester.pumpAndSettle();

    final deleteEvidence = find.descendant(
      of: find.widgetWithText(ListTile, 'arrived early for the dentist'),
      matching: find.byIcon(Icons.delete_outline),
    );
    await tester.scrollUntilVisible(
      deleteEvidence,
      100,
      scrollable: find.byType(Scrollable).first,
    );
    await tester.tap(deleteEvidence);
    await tester.pumpAndSettle();
    expect(find.text('Delete this evidence?'), findsOneWidget);
    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();
    verifyNever(() => service.deleteDataLogEvidence(any()));

    await tester.tap(deleteEvidence);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Delete'));
    await tester.pumpAndSettle();

    verify(() => service.deleteDataLogEvidence(7)).called(1);
    expect(find.text('arrived early for the dentist'), findsNothing);
  });

  testWidgets('keeps the evidence and says why when a change fails', (
    tester,
  ) async {
    when(
      () => service.deleteDataLogEvidence(7),
    ).thenThrow(RecordException('evidence not found'));

    await tester.pumpWidget(
      wrap(DataLogDetailPage(logId: 4, service: service)),
    );
    await tester.pumpAndSettle();
    final deleteEvidence = find.descendant(
      of: find.widgetWithText(ListTile, 'arrived early for the dentist'),
      matching: find.byIcon(Icons.delete_outline),
    );
    await tester.scrollUntilVisible(
      deleteEvidence,
      100,
      scrollable: find.byType(Scrollable).first,
    );
    await tester.tap(deleteEvidence);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Delete'));
    await tester.pumpAndSettle();

    expect(find.text('evidence not found'), findsOneWidget);
    expect(find.text('arrived early for the dentist'), findsOneWidget);
  });

  testWidgets('adds dated evidence, and ignores an empty or cancelled one', (
    tester,
  ) async {
    when(
      () => service.addDataLogEvidence(any(), any()),
    ).thenAnswer((_) async => buildLog());

    await tester.pumpWidget(
      wrap(DataLogDetailPage(logId: 4, service: service)),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.widgetWithText(FloatingActionButton, 'Add evidence'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();

    await tester.tap(find.widgetWithText(FloatingActionButton, 'Add evidence'));
    await tester.pumpAndSettle();
    // Saving nothing keeps the dialog open rather than adding an empty row.
    await tester.tap(find.widgetWithText(FilledButton, 'Save'));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('newEvidence')), findsOneWidget);
    verifyNever(() => service.addDataLogEvidence(any(), any()));

    await tester.enterText(
      find.byKey(const Key('newEvidence')),
      'finished the report a day early',
    );
    await tester.tap(find.text('When it happened'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('OK'));
    await tester.pumpAndSettle();
    expect(find.text('Not set'), findsNothing);
    await tester.tap(find.widgetWithText(FilledButton, 'Save'));
    await tester.pumpAndSettle();

    final captured =
        verify(
              () => service.addDataLogEvidence(4, captureAny()),
            ).captured.single
            as DataLogEvidenceInput;
    expect(captured.body, 'finished the report a day early');
    expect(captured.hasNotedAt(), isTrue);
  });

  testWidgets('rates both beliefs, or nothing when cancelled', (tester) async {
    when(() => service.rateBeliefs(any())).thenAnswer((_) async => buildLog());

    await tester.pumpWidget(
      wrap(DataLogDetailPage(logId: 4, service: service)),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.text('Rate again'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();
    verifyNever(() => service.rateBeliefs(any()));

    await tester.tap(find.text('Rate again'));
    await tester.pumpAndSettle();
    for (final key in ['rerateBelief', 'rerateAlternative']) {
      await tester.tap(
        find.descendant(
          of: find.byKey(Key(key)),
          matching: find.byType(Slider),
        ),
      );
      await tester.pumpAndSettle();
    }
    await tester.tap(find.widgetWithText(FilledButton, 'Save'));
    await tester.pumpAndSettle();

    final captured =
        verify(() => service.rateBeliefs(captureAny())).captured.single
            as RateBeliefsRequest;
    expect(captured.beliefPercent, 50);
    expect(captured.alternativePercent, 50);
  });

  testWidgets('opens the log for editing and reloads it', (tester) async {
    await tester.pumpWidget(
      wrap(DataLogDetailPage(logId: 4, service: service)),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.byIcon(Icons.edit_outlined));
    await tester.pumpAndSettle();
    expect(find.widgetWithText(TextField, 'I am always late'), findsOneWidget);
    await tester.pageBack();
    await tester.pumpAndSettle();

    verify(() => service.getPositiveDataLog(4)).called(2);
  });
}
