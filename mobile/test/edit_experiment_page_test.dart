import 'package:cbt/proto/record.pb.dart';
import 'package:cbt/services/record_service.dart';
import 'package:cbt/widgets/edit_experiment_page.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';

import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart';

import 'challenge_page_test.dart' show MockRecordService, wrap;
import 'page_test_helpers.dart';

class FakeCreateExperimentRequest extends Fake
    implements CreateBehaviouralExperimentRequest {}

class FakeUpdateExperimentRequest extends Fake
    implements UpdateBehaviouralExperimentRequest {}

void main() {
  setUpAll(() {
    registerFallbackValue(FakeCreateExperimentRequest());
    registerFallbackValue(FakeUpdateExperimentRequest());
  });

  late MockRecordService service;

  setUp(() {
    service = MockRecordService();
  });

  testWidgets('refuses to save without a plan', (tester) async {
    await tester.pumpWidget(wrap(EditExperimentPage(service: service)));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    expect(find.textContaining('what you are going to try'), findsOneWidget);
    verifyNever(() => service.createBehaviouralExperiment(any()));
  });

  testWidgets('asks only for the first sitting when creating', (tester) async {
    await tester.pumpWidget(wrap(EditExperimentPage(service: service)));
    await tester.pumpAndSettle();

    // What actually happened is written up once the experiment has been
    // carried out, on its own page.
    expect(find.byKey(const Key('plan')), findsOneWidget);
    expect(find.byKey(const Key('prediction')), findsOneWidget);
    expect(find.byKey(const Key('outcome')), findsNothing);
    expect(find.text('Feelings you predict'), findsOneWidget);
  });

  testWidgets('sends the plan and the prediction', (tester) async {
    when(
      () => service.createBehaviouralExperiment(any()),
    ).thenAnswer((_) async => BehaviouralExperiment()..id = 2);

    await tester.pumpWidget(wrap(EditExperimentPage(service: service)));
    await tester.pumpAndSettle();

    await tester.enterText(
      find.byKey(const Key('plan')),
      'ask a question at the end of the team meeting',
    );
    await tester.enterText(
      find.byKey(const Key('prediction')),
      'someone will think it is obvious',
    );
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    final captured =
        verify(
              () => service.createBehaviouralExperiment(captureAny()),
            ).captured.single
            as CreateBehaviouralExperimentRequest;
    expect(captured.plan, 'ask a question at the end of the team meeting');
    expect(captured.prediction, 'someone will think it is obvious');
  });

  testWidgets('shows every column when editing', (tester) async {
    final experiment = BehaviouralExperiment()
      ..id = 2
      ..plan = 'take the earlier train'
      ..outcome = 'the train was quiet';

    await tester.pumpWidget(
      wrap(EditExperimentPage(experiment: experiment, service: service)),
    );
    await tester.pumpAndSettle();

    expect(
      find.widgetWithText(TextField, 'take the earlier train'),
      findsOneWidget,
    );
    // The text fields are scrollables of their own, so the list is named.
    await tester.scrollUntilVisible(
      find.byKey(const Key('buildOn')),
      200,
      scrollable: find.byType(Scrollable).first,
    );
    expect(
      find.widgetWithText(TextField, 'the train was quiet'),
      findsOneWidget,
    );
  });

  /// Makes the test screen tall enough to build the whole form.
  void useTallScreen(WidgetTester tester) {
    tester.view.physicalSize = const Size(800, 3000);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
  }

  testWidgets('sends the date and the predicted feelings left on screen', (
    tester,
  ) async {
    useTallScreen(tester);
    when(
      () => service.createBehaviouralExperiment(any()),
    ).thenAnswer((_) async => BehaviouralExperiment()..id = 2);

    await pumpPushed(tester, EditExperimentPage(service: service));
    await tester.enterText(find.byKey(const Key('plan')), 'speak first');
    await tester.tap(find.text('When you try it'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('OK'));
    await tester.pumpAndSettle();

    for (var i = 0; i < 3; i++) {
      await tester.tap(find.text('Add a feeling'));
      await tester.pumpAndSettle();
    }
    final feelings = find.widgetWithText(TextField, 'Feeling');
    await tester.enterText(feelings.at(0), 'nervous');
    await tester.enterText(feelings.at(1), 'embarrassed');
    await tester.pumpAndSettle();
    // The third is left blank, so it is not sent.
    await tester.tap(
      find.descendant(
        of: find.ancestor(
          of: find.text('embarrassed'),
          matching: find.byType(Card),
        ),
        matching: find.byType(Checkbox),
      ),
    );
    await tester.pumpAndSettle();

    await tester.tap(
      find.descendant(
        of: find.ancestor(
          of: find.text('nervous'),
          matching: find.byType(Card),
        ),
        matching: find.byIcon(Icons.delete_outline),
      ),
    );
    await tester.pumpAndSettle();
    // What is on screen is what is sent.
    expect(find.text('nervous'), findsNothing);
    expect(find.text('embarrassed'), findsOneWidget);

    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    final captured =
        verify(
              () => service.createBehaviouralExperiment(captureAny()),
            ).captured.single
            as CreateBehaviouralExperimentRequest;
    expect(captured.hasOccurredAt(), isTrue);
    expect(captured.feelings.map((f) => f.name), ['embarrassed']);
    expect(captured.feelings.single.intensity, 50);
    expect(find.text('launcher'), findsOneWidget);
  });

  testWidgets('sends every column and the date when editing', (tester) async {
    useTallScreen(tester);
    final experiment = BehaviouralExperiment()
      ..id = 2
      ..plan = 'take the earlier train'
      ..prediction = 'it will be packed'
      ..outcome = 'the train was quiet'
      ..learned = 'early is calmer'
      ..buildOn = 'leave early on Mondays'
      ..occurredAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 24, 12));
    when(
      () => service.updateBehaviouralExperiment(any()),
    ).thenAnswer((_) async => experiment);

    await tester.pumpWidget(
      wrap(EditExperimentPage(experiment: experiment, service: service)),
    );
    await tester.pumpAndSettle();

    expect(find.text('Edit behavioural experiment'), findsOneWidget);
    expect(find.text('Sep 24, 2026'), findsOneWidget);
    expect(find.text('Feelings you predict'), findsNothing);
    await tester.enterText(find.byKey(const Key('learned')), 'early is fine');
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    final captured =
        verify(
              () => service.updateBehaviouralExperiment(captureAny()),
            ).captured.single
            as UpdateBehaviouralExperimentRequest;
    expect(captured.id, 2);
    expect(captured.plan, 'take the earlier train');
    expect(captured.prediction, 'it will be packed');
    expect(captured.outcome, 'the train was quiet');
    expect(captured.learned, 'early is fine');
    expect(captured.buildOn, 'leave early on Mondays');
    expect(captured.occurredAt.toDateTime(), DateTime.utc(2026, 9, 24, 12));
  });

  testWidgets('shows a failed save and lets it be tried again', (tester) async {
    when(
      () => service.createBehaviouralExperiment(any()),
    ).thenThrow(RecordException('server unavailable'));

    await tester.pumpWidget(wrap(EditExperimentPage(service: service)));
    await tester.pumpAndSettle();
    await tester.enterText(find.byKey(const Key('plan')), 'speak first');
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    expect(find.text('server unavailable'), findsOneWidget);
    expect(
      tester.widget<FilledButton>(find.byType(FilledButton)).onPressed,
      isNotNull,
    );
  });
}
