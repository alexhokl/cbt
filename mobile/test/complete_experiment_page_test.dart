import 'package:cbt/proto/record.pb.dart';
import 'package:cbt/services/record_service.dart';
import 'package:cbt/widgets/complete_experiment_page.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';

import 'challenge_page_test.dart' show MockRecordService, wrap;
import 'page_test_helpers.dart';

class FakeCompleteExperimentRequest extends Fake
    implements CompleteBehaviouralExperimentRequest {}

BehaviouralExperiment buildExperiment() {
  return BehaviouralExperiment()
    ..id = 2
    ..plan = 'ask a question at the end of the team meeting'
    ..prediction = 'someone will think it is obvious'
    ..feelings.add(
      Feeling()
        ..id = 5
        ..name = 'embarrassed'
        ..intensityBefore = 70,
    );
}

void main() {
  setUpAll(() {
    registerFallbackValue(FakeCompleteExperimentRequest());
  });

  late MockRecordService service;

  setUp(() {
    service = MockRecordService();
  });

  testWidgets('shows the plan and the prediction, read only', (tester) async {
    await tester.pumpWidget(
      wrap(
        CompleteExperimentPage(experiment: buildExperiment(), service: service),
      ),
    );
    await tester.pumpAndSettle();

    // What happened is set against what was predicted, so the prediction is
    // shown as it was written and cannot be changed here.
    expect(find.text('someone will think it is obvious'), findsOneWidget);
    expect(
      find.widgetWithText(TextField, 'someone will think it is obvious'),
      findsNothing,
    );
    expect(find.text('70% → 70%'), findsOneWidget);
  });

  testWidgets('sends the outcome and how each feeling was actually felt', (
    tester,
  ) async {
    when(
      () => service.completeBehaviouralExperiment(any()),
    ).thenAnswer((_) async => buildExperiment());

    await tester.pumpWidget(
      wrap(
        CompleteExperimentPage(experiment: buildExperiment(), service: service),
      ),
    );
    await tester.pumpAndSettle();

    await tester.enterText(
      find.byKey(const Key('outcome')),
      'two people said they had the same question',
    );

    final list = find.byType(Scrollable).first;
    // Tapping the middle of the slider rates the feeling at 50%.
    await tester.scrollUntilVisible(
      find.byKey(const Key('rerate-5')),
      200,
      scrollable: list,
    );
    await tester.tap(find.byKey(const Key('rerate-5')));
    await tester.pumpAndSettle();

    await tester.scrollUntilVisible(
      find.byKey(const Key('learned')),
      200,
      scrollable: list,
    );
    await tester.enterText(
      find.byKey(const Key('learned')),
      'the question was worth asking',
    );

    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    final captured =
        verify(
              () => service.completeBehaviouralExperiment(captureAny()),
            ).captured.single
            as CompleteBehaviouralExperimentRequest;
    expect(captured.id, 2);
    expect(captured.outcome, 'two people said they had the same question');
    expect(captured.learned, 'the question was worth asking');
    expect(captured.feelingReratings, hasLength(1));
    expect(captured.feelingReratings.single.feelingId, 5);
    expect(captured.feelingReratings.single.intensityAfter, 50);
    expect(captured.newFeelings, isEmpty);
  });

  testWidgets('sends the unpredicted feelings left on screen', (tester) async {
    tester.view.physicalSize = const Size(800, 3000);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    when(
      () => service.completeBehaviouralExperiment(any()),
    ).thenAnswer((_) async => buildExperiment());
    final experiment = buildExperiment()
      ..feelings.add(
        Feeling()
          ..id = 6
          ..name = 'hopeful',
      );

    await pumpPushed(
      tester,
      CompleteExperimentPage(experiment: experiment, service: service),
    );
    // A feeling that was not rated beforehand shows only how it was felt.
    expect(find.text('0%'), findsOneWidget);

    for (var i = 0; i < 3; i++) {
      await tester.tap(find.text('Add a feeling'));
      await tester.pumpAndSettle();
    }
    final feelings = find.widgetWithText(TextField, 'Feeling');
    await tester.enterText(feelings.at(0), 'relieved');
    await tester.enterText(feelings.at(1), 'proud');
    await tester.pumpAndSettle();
    await tester.tap(
      find.descendant(
        of: find.ancestor(of: find.text('proud'), matching: find.byType(Card)),
        matching: find.byType(Checkbox),
      ),
    );
    await tester.pumpAndSettle();
    await tester.tap(
      find.descendant(
        of: find.ancestor(
          of: find.text('relieved'),
          matching: find.byType(Card),
        ),
        matching: find.byIcon(Icons.delete_outline),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('relieved'), findsNothing);
    expect(find.text('proud'), findsOneWidget);
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    final captured =
        verify(
              () => service.completeBehaviouralExperiment(captureAny()),
            ).captured.single
            as CompleteBehaviouralExperimentRequest;
    expect(captured.newFeelings.map((f) => f.name), ['proud']);
    expect(captured.newFeelings.single.intensity, 50);
    expect(captured.feelingReratings, hasLength(2));
    expect(find.text('launcher'), findsOneWidget);
  });

  testWidgets('shows a failed save and lets it be tried again', (tester) async {
    when(
      () => service.completeBehaviouralExperiment(any()),
    ).thenThrow(RecordException('server unavailable'));

    await tester.pumpWidget(
      wrap(
        CompleteExperimentPage(experiment: buildExperiment(), service: service),
      ),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    expect(find.text('server unavailable'), findsOneWidget);
    expect(
      tester.widget<FilledButton>(find.byType(FilledButton)).onPressed,
      isNotNull,
    );
  });
}
