import 'package:cbt/proto/record.pb.dart';
import 'package:cbt/services/record_service.dart';
import 'package:cbt/widgets/edit_record_page.dart';
import 'package:cbt/widgets/feeling_suggestions.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';

import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart';

import 'challenge_page_test.dart' show MockRecordService, wrap;
import 'page_test_helpers.dart';

class FakeCreateRequest extends Fake implements CreateThoughtRecordRequest {}

class FakeUpdateRequest extends Fake implements UpdateThoughtRecordRequest {}

void main() {
  setUpAll(() {
    registerFallbackValue(FakeCreateRequest());
    registerFallbackValue(FakeUpdateRequest());
  });

  late MockRecordService service;

  setUp(() {
    service = MockRecordService();
  });

  testWidgets('sends the evidence written with a thought', (tester) async {
    when(
      () => service.createThoughtRecord(any()),
    ).thenAnswer((_) async => ThoughtRecord()..id = 1);

    await tester.pumpWidget(wrap(EditRecordPage(service: service)));
    await tester.pumpAndSettle();

    await tester.enterText(
      find.byType(TextField).first,
      'the last train was cancelled',
    );
    await tester.tap(find.text('Add a thought'));
    await tester.pumpAndSettle();

    await tester.enterText(
      find.widgetWithText(TextField, 'What went through your mind'),
      'I will not get home before midnight',
    );
    await tester.enterText(
      find.byKey(const Key('thoughtEvidence-0')),
      'the replacement bus takes two hours',
    );

    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    final captured =
        verify(() => service.createThoughtRecord(captureAny())).captured.single
            as CreateThoughtRecordRequest;

    expect(
      captured.thoughts.single.body,
      'I will not get home before midnight',
    );
    expect(
      captured.thoughts.single.evidence,
      'the replacement bus takes two hours',
    );
  });
  testWidgets('records only the name of a suggested feeling', (tester) async {
    when(
      () => service.createThoughtRecord(any()),
    ).thenAnswer((_) async => ThoughtRecord()..id = 1);

    await tester.pumpWidget(wrap(EditRecordPage(service: service)));
    await tester.pumpAndSettle();

    await tester.enterText(
      find.byType(TextField).first,
      'the meeting was moved to Friday',
    );
    await tester.tap(find.text('Add a feeling'));
    await tester.pumpAndSettle();

    final feelingField = find.widgetWithText(TextField, 'Feeling');
    await tester.tap(feelingField);
    await tester.pumpAndSettle();
    expect(
      find.text(
        'happy: peaceful, satisfied, and comfortable with your '
        'current state',
      ),
      findsOneWidget,
    );

    await tester.enterText(feelingField, 'wor');
    await tester.pumpAndSettle();
    expect(find.text('content'), findsNothing);
    await tester.tap(find.text('worried'));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    final captured =
        verify(() => service.createThoughtRecord(captureAny())).captured.single
            as CreateThoughtRecordRequest;

    expect(captured.feelings.single.name, 'worried');
  });

  testWidgets('records a feeling name that is not suggested', (tester) async {
    when(
      () => service.createThoughtRecord(any()),
    ).thenAnswer((_) async => ThoughtRecord()..id = 1);

    await tester.pumpWidget(wrap(EditRecordPage(service: service)));
    await tester.pumpAndSettle();

    await tester.enterText(
      find.byType(TextField).first,
      'the meeting was moved to Friday',
    );
    await tester.tap(find.text('Add a feeling'));
    await tester.pumpAndSettle();

    await tester.enterText(
      find.widgetWithText(TextField, 'Feeling'),
      'puzzled',
    );
    await tester.pumpAndSettle();

    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    final captured =
        verify(() => service.createThoughtRecord(captureAny())).captured.single
            as CreateThoughtRecordRequest;

    expect(captured.feelings.single.name, 'puzzled');
  });

  CreateThoughtRecordRequest capturedCreate() =>
      verify(() => service.createThoughtRecord(captureAny())).captured.single
          as CreateThoughtRecordRequest;

  Finder thoughtFields() =>
      find.widgetWithText(TextField, 'What went through your mind');

  Future<void> scrollTo(WidgetTester tester, Finder finder) =>
      tester.scrollUntilVisible(
        finder,
        100,
        scrollable: find.byType(Scrollable).first,
      );

  Future<void> tapScrolled(WidgetTester tester, Finder finder) async {
    await scrollTo(tester, finder);
    await tester.tap(finder);
  }

  testWidgets('refuses to save without the event', (tester) async {
    await tester.pumpWidget(wrap(EditRecordPage(service: service)));
    await tester.pumpAndSettle();

    expect(find.text('New thought record'), findsOneWidget);
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    expect(
      find.text('Write down what happened before saving.'),
      findsOneWidget,
    );
    verifyNever(() => service.createThoughtRecord(any()));
  });

  testWidgets('sends the date, a rated feeling and the strongest thought', (
    tester,
  ) async {
    when(
      () => service.createThoughtRecord(any()),
    ).thenAnswer((_) async => ThoughtRecord()..id = 1);

    // Tall enough to build every field of the form without scrolling.
    tester.view.physicalSize = const Size(800, 3000);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    await pumpPushed(tester, EditRecordPage(service: service));

    await tester.enterText(find.byType(TextField).first, 'a missed call');
    await tester.tap(find.text('When it happened'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('OK'));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Add a thought'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Add a thought'));
    await tester.pumpAndSettle();
    await tester.enterText(thoughtFields().at(0), 'they are angry with me');
    // A thought left blank is not sent.
    await tester.tap(find.byType(Switch).first);
    await tester.pumpAndSettle();
    await tester.tap(find.byType(Switch).last);
    await tester.pumpAndSettle();
    // Only one thought can be the strongest.
    expect(tester.widgetList<Switch>(find.byType(Switch)).map((s) => s.value), [
      false,
      true,
    ]);
    await tester.tap(find.byType(Switch).first);
    await tester.pumpAndSettle();

    await tester.tap(find.text('Add a feeling'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Add a feeling'));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.widgetWithText(TextField, 'Feeling').first,
      'guilty',
    );
    await tester.pumpAndSettle();
    await tester.tap(find.byType(Checkbox).first);
    await tester.pumpAndSettle();
    expect(find.byType(Slider), findsOneWidget);
    await tester.tap(find.byType(Slider));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    final request = capturedCreate();
    expect(request.event, 'a missed call');
    expect(request.hasOccurredAt(), isTrue);
    expect(request.thoughts.map((t) => t.body), ['they are angry with me']);
    expect(request.thoughts.single.isHot, isTrue);
    // A feeling without a name is dropped; an unrated one carries no zero.
    expect(request.feelings.map((f) => f.name), ['guilty']);
    expect(request.feelings.single.intensity, 50);
    expect(find.text('launcher'), findsOneWidget);
  });

  testWidgets('removing a thought keeps what was typed in the others', (
    tester,
  ) async {
    when(
      () => service.createThoughtRecord(any()),
    ).thenAnswer((_) async => ThoughtRecord()..id = 1);

    await tester.pumpWidget(wrap(EditRecordPage(service: service)));
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextField).first, 'a missed call');
    await tapScrolled(tester, find.text('Add a thought'));
    await tester.pumpAndSettle();
    await tapScrolled(tester, find.text('Add a thought'));
    await tester.pumpAndSettle();
    await tester.enterText(thoughtFields().at(0), 'first thought');
    await tester.enterText(thoughtFields().at(1), 'second thought');

    final removeFirst = find.descendant(
      of: find.ancestor(
        of: find.text('first thought'),
        matching: find.byType(Card),
      ),
      matching: find.byIcon(Icons.delete_outline),
    );
    await scrollTo(tester, removeFirst);
    await tester.tap(removeFirst);
    await tester.pumpAndSettle();

    // What is on screen is what is sent.
    expect(find.text('first thought'), findsNothing);
    expect(find.text('second thought'), findsOneWidget);
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();
    expect(capturedCreate().thoughts.map((t) => t.body), ['second thought']);
  });

  testWidgets('removing a feeling keeps what was typed in the others', (
    tester,
  ) async {
    when(
      () => service.createThoughtRecord(any()),
    ).thenAnswer((_) async => ThoughtRecord()..id = 1);

    await tester.pumpWidget(wrap(EditRecordPage(service: service)));
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextField).first, 'a missed call');
    await tapScrolled(tester, find.text('Add a feeling'));
    await tester.pumpAndSettle();
    await tapScrolled(tester, find.text('Add a feeling'));
    await tester.pumpAndSettle();
    final feelings = find.widgetWithText(TextField, 'Feeling');
    await scrollTo(tester, feelings.last);
    await tester.enterText(feelings.at(0), 'puzzled');
    await tester.enterText(feelings.at(1), 'drained');
    await tester.pumpAndSettle();

    final removeFirst = find.descendant(
      of: find.ancestor(of: find.text('puzzled'), matching: find.byType(Card)),
      matching: find.byIcon(Icons.delete_outline),
    );
    await tester.tap(removeFirst);
    await tester.pumpAndSettle();

    expect(find.text('puzzled'), findsNothing);
    expect(find.text('drained'), findsOneWidget);
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();
    expect(capturedCreate().feelings.map((f) => f.name), ['drained']);
  });

  testWidgets('edits only the event and the date of a saved record', (
    tester,
  ) async {
    final record = ThoughtRecord()
      ..id = 3
      ..event = 'the last train was cancelled'
      ..occurredAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 24, 12));
    when(
      () => service.updateThoughtRecord(any()),
    ).thenAnswer((_) async => record);

    await tester.pumpWidget(
      wrap(EditRecordPage(record: record, service: service)),
    );
    await tester.pumpAndSettle();

    expect(find.text('Edit thought record'), findsOneWidget);
    expect(find.text('Sep 24, 2026'), findsOneWidget);
    // Thoughts and feelings are changed from the detail page instead.
    expect(find.text('Add a thought'), findsNothing);
    await tester.enterText(find.byType(TextField).first, 'the train was late');
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    final request =
        verify(() => service.updateThoughtRecord(captureAny())).captured.single
            as UpdateThoughtRecordRequest;
    expect(request.id, 3);
    expect(request.event, 'the train was late');
    expect(request.occurredAt.toDateTime(), DateTime.utc(2026, 9, 24, 12));
  });

  testWidgets('shows a failed save and lets it be tried again', (tester) async {
    when(
      () => service.createThoughtRecord(any()),
    ).thenThrow(RecordException('server unavailable'));

    await tester.pumpWidget(wrap(EditRecordPage(service: service)));
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextField).first, 'a missed call');
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();

    expect(find.text('server unavailable'), findsOneWidget);
    expect(
      tester.widget<FilledButton>(find.byType(FilledButton)).onPressed,
      isNotNull,
    );
  });

  test('feeling suggestions are unique names, without the categories', () {
    final names = feelingSuggestions.map((s) => s.name).toList();

    expect(names, hasLength(24));
    expect(names.toSet(), hasLength(names.length));
    for (final name in names) {
      expect(name, name.trim().toLowerCase());
    }
    for (final category in ['happy', 'angry', 'anxious', 'depressed']) {
      expect(names, isNot(contains(category)));
    }
  });

  test('matching puts names starting with the text first', () {
    expect(matchFeelingSuggestions('').length, feelingSuggestions.length);
    expect(matchFeelingSuggestions(' Ten').map((s) => s.name), [
      'tense',
      'content',
    ]);
  });
}
