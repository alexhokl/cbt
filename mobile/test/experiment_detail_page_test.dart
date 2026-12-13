import 'package:cbt/l10n/app_localizations_en.dart';
import 'package:cbt/proto/record.pb.dart';
import 'package:cbt/services/record_service.dart';
import 'package:cbt/widgets/experiment_detail_page.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart';

import 'challenge_page_test.dart' show MockRecordService, wrap;
import 'page_test_helpers.dart';

BehaviouralExperiment buildExperiment({bool completed = false}) {
  final experiment = BehaviouralExperiment()
    ..id = 2
    ..plan = 'ask a question at the end of the team meeting'
    ..prediction = 'someone will think it is obvious'
    ..createdAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 25, 12))
    ..feelings.add(
      Feeling()
        ..id = 5
        ..name = 'embarrassed'
        ..intensityBefore = 70,
    );
  if (completed) {
    experiment
      ..completedAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 27, 12))
      ..occurredAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 26, 12))
      ..outcome = 'two people said they had wondered the same'
      ..learned = 'questions are welcome'
      ..buildOn = 'ask in the next planning meeting'
      ..feelings.first.intensityAfter = 20;
  }
  return experiment;
}

void main() {
  late MockRecordService service;

  setUp(() {
    service = MockRecordService();
  });

  group('experimentFeelingLabel', () {
    final l10n = AppLocalizationsEn();

    test('shows the predicted rating alone before the write-up', () {
      expect(
        experimentFeelingLabel(
          Feeling()
            ..name = 'nervous'
            ..intensityBefore = 60,
          l10n,
        ),
        'nervous: 60%',
      );
    });

    test('says when the prediction was not rated', () {
      expect(
        experimentFeelingLabel(Feeling()..name = 'nervous', l10n),
        'nervous: Not rated',
      );
    });

    test('puts how it was felt beside the prediction', () {
      expect(
        experimentFeelingLabel(
          Feeling()
            ..name = 'nervous'
            ..intensityBefore = 60
            ..intensityAfter = 10,
          l10n,
        ),
        'nervous: 60% → 10%',
      );
    });
  });

  testWidgets('shows an experiment still to be carried out', (tester) async {
    when(
      () => service.getBehaviouralExperiment(2),
    ).thenAnswer((_) async => buildExperiment());

    await tester.pumpWidget(
      wrap(ExperimentDetailPage(experimentId: 2, service: service)),
    );
    await tester.pumpAndSettle();

    expect(find.text('Not written up yet'), findsOneWidget);
    expect(find.text('Written Sep 25, 2026'), findsOneWidget);
    expect(
      find.text('ask a question at the end of the team meeting'),
      findsOneWidget,
    );
    expect(find.text('embarrassed: 70%'), findsOneWidget);
    // Empty columns are left out rather than shown as blanks.
    expect(find.text('What actually happened?'), findsNothing);
    expect(find.text('Write up how it went'), findsOneWidget);
  });

  testWidgets('shows a written-up experiment', (tester) async {
    when(
      () => service.getBehaviouralExperiment(2),
    ).thenAnswer((_) async => buildExperiment(completed: true));

    await tester.pumpWidget(
      wrap(ExperimentDetailPage(experimentId: 2, service: service)),
    );
    await tester.pumpAndSettle();

    expect(find.text('Written up on Sep 27, 2026'), findsOneWidget);
    expect(find.text('Sep 26, 2026'), findsOneWidget);
    expect(find.text('embarrassed: 70% → 20%'), findsOneWidget);
    await tester.scrollUntilVisible(
      find.text('ask in the next planning meeting'),
      200,
      scrollable: find.byType(Scrollable).first,
    );
    expect(
      find.text('two people said they had wondered the same'),
      findsOneWidget,
    );
    expect(find.text('questions are welcome'), findsOneWidget);
  });

  testWidgets('shows a load failure and tries again', (tester) async {
    var calls = 0;
    when(() => service.getBehaviouralExperiment(2)).thenAnswer((_) async {
      calls++;
      if (calls == 1) {
        throw RecordException('deadline exceeded');
      }
      return buildExperiment();
    });

    await tester.pumpWidget(
      wrap(ExperimentDetailPage(experimentId: 2, service: service)),
    );
    await tester.pumpAndSettle();

    expect(find.text('Could not reach the server.'), findsOneWidget);
    expect(find.text('deadline exceeded'), findsOneWidget);
    expect(find.byType(FloatingActionButton), findsNothing);

    await tester.tap(find.text('Try again'));
    await tester.pumpAndSettle();

    expect(find.text('Not written up yet'), findsOneWidget);
  });

  testWidgets('deletes the experiment once confirmed', (tester) async {
    when(
      () => service.getBehaviouralExperiment(2),
    ).thenAnswer((_) async => buildExperiment());
    when(() => service.deleteBehaviouralExperiment(2)).thenAnswer((_) async {});

    await pumpPushed(
      tester,
      ExperimentDetailPage(experimentId: 2, service: service),
    );
    await tester.tap(find.byIcon(Icons.delete_outline));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Delete'));
    await tester.pumpAndSettle();

    verify(() => service.deleteBehaviouralExperiment(2)).called(1);
    expect(find.text('launcher'), findsOneWidget);
  });

  testWidgets('shows why the experiment could not be deleted', (tester) async {
    when(
      () => service.getBehaviouralExperiment(2),
    ).thenAnswer((_) async => buildExperiment());
    when(
      () => service.deleteBehaviouralExperiment(2),
    ).thenThrow(RecordException('permission denied'));

    await tester.pumpWidget(
      wrap(ExperimentDetailPage(experimentId: 2, service: service)),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.byIcon(Icons.delete_outline));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Delete'));
    await tester.pumpAndSettle();

    expect(find.text('permission denied'), findsOneWidget);
  });

  testWidgets('opens the edit and write-up pages, then reloads', (
    tester,
  ) async {
    when(
      () => service.getBehaviouralExperiment(2),
    ).thenAnswer((_) async => buildExperiment());

    await tester.pumpWidget(
      wrap(ExperimentDetailPage(experimentId: 2, service: service)),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.byIcon(Icons.edit_outlined));
    await tester.pumpAndSettle();
    expect(find.text('Edit behavioural experiment'), findsOneWidget);
    await tester.pageBack();
    await tester.pumpAndSettle();

    await tester.tap(find.text('Write up how it went'));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('outcome')), findsOneWidget);
    await tester.pageBack();
    await tester.pumpAndSettle();

    // Read once on opening and again after each page it opened.
    verify(() => service.getBehaviouralExperiment(2)).called(3);
  });
}
