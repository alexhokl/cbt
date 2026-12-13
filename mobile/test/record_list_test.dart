import 'package:cbt/proto/record.pb.dart';
import 'package:cbt/services/record_service.dart';
import 'package:cbt/widgets/record_list.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart';

import 'package:flutter_helper/testing.dart';

import 'challenge_page_test.dart' show MockRecordService, wrap;

ThoughtRecord buildRecord({
  int id = 1,
  String event = 'an event',
  bool challenged = false,
}) {
  final record = ThoughtRecord()
    ..id = id
    ..event = event
    ..createdAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 25));
  if (challenged) {
    record.challengedAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 26));
  }
  return record;
}

void main() {
  late MockRecordService service;

  setUp(() {
    service = MockRecordService();
    when(
      () => service.listMapsOfWorry(search: any(named: 'search')),
    ).thenAnswer((_) async => <MapOfWorry>[]);
  });

  testWidgets('opens on the queue of records still to work through', (
    tester,
  ) async {
    when(
      () => service.listThoughtRecords(
        challenged: any(named: 'challenged'),
        search: any(named: 'search'),
      ),
    ).thenAnswer((_) async => [buildRecord(event: 'still to do')]);

    await tester.pumpWidget(wrap(RecordList(service: service)));
    await tester.pumpAndSettle();

    // The unchallenged queue is the reason the list is tabbed at all, so it is
    // what the app opens on.
    verify(
      () => service.listThoughtRecords(challenged: false, search: ''),
    ).called(1);
    expect(find.text('still to do'), findsOneWidget);
  });

  testWidgets('offers the challenge action only on unchallenged records', (
    tester,
  ) async {
    when(
      () => service.listThoughtRecords(
        challenged: any(named: 'challenged'),
        search: any(named: 'search'),
      ),
    ).thenAnswer(
      (_) async => [
        buildRecord(id: 1, event: 'still to do'),
        buildRecord(id: 2, event: 'already done', challenged: true),
      ],
    );

    await tester.pumpWidget(wrap(RecordList(service: service)));
    await tester.pumpAndSettle();

    // Working through a record is one tap from the listing rather than buried
    // in the detail page, because that is the daily task.
    expect(find.byIcon(Icons.psychology_outlined), findsOneWidget);
  });

  testWidgets('says so explicitly when there is nothing waiting', (
    tester,
  ) async {
    when(
      () => service.listThoughtRecords(
        challenged: any(named: 'challenged'),
        search: any(named: 'search'),
      ),
    ).thenAnswer((_) async => <ThoughtRecord>[]);

    await tester.pumpWidget(wrap(RecordList(service: service)));
    await tester.pumpAndSettle();

    // A silent empty list is indistinguishable from a broken connection.
    expect(find.textContaining('Nothing waiting'), findsOneWidget);
  });

  testWidgets('offers a retry when the server cannot be reached', (
    tester,
  ) async {
    when(
      () => service.listThoughtRecords(
        challenged: any(named: 'challenged'),
        search: any(named: 'search'),
      ),
    ).thenThrow(RecordException('connection refused'));

    await tester.pumpWidget(wrap(RecordList(service: service)));
    await tester.pumpAndSettle();

    expect(find.text('connection refused'), findsOneWidget);
    expect(find.text('Try again'), findsOneWidget);
  });

  testWidgets('switches to maps of worry', (tester) async {
    when(
      () => service.listThoughtRecords(
        challenged: any(named: 'challenged'),
        search: any(named: 'search'),
      ),
    ).thenAnswer((_) async => <ThoughtRecord>[]);
    when(
      () => service.listMapsOfWorry(search: any(named: 'search')),
    ).thenAnswer(
      (_) async => [
        MapOfWorry()
          ..id = 1
          ..event = 'a mapped event'
          ..createdAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 25)),
      ],
    );

    await tester.pumpWidget(wrap(RecordList(service: service)));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Maps of worry'));
    await tester.pumpAndSettle();

    expect(find.text('a mapped event'), findsOneWidget);
  });

  testWidgets('switches to behavioural experiments', (tester) async {
    when(
      () => service.listThoughtRecords(
        challenged: any(named: 'challenged'),
        search: any(named: 'search'),
      ),
    ).thenAnswer((_) async => <ThoughtRecord>[]);
    when(
      () => service.listBehaviouralExperiments(
        completed: any(named: 'completed'),
        search: any(named: 'search'),
      ),
    ).thenAnswer(
      (_) async => [
        BehaviouralExperiment()
          ..id = 1
          ..plan = 'take the earlier train'
          ..createdAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 25)),
      ],
    );

    await tester.pumpWidget(wrap(RecordList(service: service)));
    await tester.pumpAndSettle();

    await tester.ensureVisible(find.text('Experiments'));
    await tester.tap(find.text('Experiments'));
    await tester.pumpAndSettle();

    expect(find.text('take the earlier train'), findsOneWidget);
    expect(find.textContaining('Not written up yet'), findsOneWidget);
  });

  testWidgets('switches to positive data logs', (tester) async {
    when(
      () => service.listThoughtRecords(
        challenged: any(named: 'challenged'),
        search: any(named: 'search'),
      ),
    ).thenAnswer((_) async => <ThoughtRecord>[]);
    when(
      () => service.listPositiveDataLogs(search: any(named: 'search')),
    ).thenAnswer(
      (_) async => [
        PositiveDataLog()
          ..id = 4
          ..belief = 'I am always late'
          ..ratings.add(
            BeliefRating()
              ..beliefPercent = 70
              ..alternativePercent = 30,
          )
          ..ratings.add(BeliefRating()..alternativePercent = 45)
          ..evidence.add(DataLogEvidence()..body = 'arrived early'),
      ],
    );

    await tester.pumpWidget(wrap(RecordList(service: service)));
    await tester.pumpAndSettle();

    await tester.ensureVisible(find.text('Positive data logs'));
    await tester.tap(find.text('Positive data logs'));
    await tester.pumpAndSettle();

    expect(find.text('I am always late'), findsOneWidget);
    // The latest rating is shown as given, with an unrated belief never shown
    // as zero.
    expect(
      find.textContaining('Belief Not rated · alternative 45%'),
      findsOneWidget,
    );
    expect(find.textContaining('1 piece of evidence'), findsOneWidget);
  });

  testWidgets('switches to formulations', (tester) async {
    when(
      () => service.listThoughtRecords(
        challenged: any(named: 'challenged'),
        search: any(named: 'search'),
      ),
    ).thenAnswer((_) async => <ThoughtRecord>[]);
    when(
      () => service.listFormulations(search: any(named: 'search')),
    ).thenAnswer(
      (_) async => [
        Formulation()
          ..id = 2
          ..thoughts = 'there is no point getting to know them'
          ..updatedAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 25)),
      ],
    );

    await tester.pumpWidget(wrap(RecordList(service: service)));
    await tester.pumpAndSettle();

    await tester.ensureVisible(find.text('Formulations'));
    await tester.tap(find.text('Formulations'));
    await tester.pumpAndSettle();

    // Without beliefs, the first written column stands for the formulation.
    expect(find.text('there is no point getting to know them'), findsOneWidget);
  });

  group('every tab', () {
    setUp(() {
      when(
        () => service.listThoughtRecords(
          challenged: any(named: 'challenged'),
          search: any(named: 'search'),
        ),
      ).thenAnswer((_) async => <ThoughtRecord>[]);
      when(
        () => service.listBehaviouralExperiments(
          completed: any(named: 'completed'),
          search: any(named: 'search'),
        ),
      ).thenAnswer((_) async => <BehaviouralExperiment>[]);
      when(
        () => service.listPositiveDataLogs(search: any(named: 'search')),
      ).thenAnswer((_) async => <PositiveDataLog>[]);
      when(
        () => service.listFormulations(search: any(named: 'search')),
      ).thenAnswer((_) async => <Formulation>[]);
    });

    Future<void> openTab(WidgetTester tester, String tab) async {
      await tester.pumpWidget(wrap(RecordList(service: service)));
      await tester.pumpAndSettle();
      await tester.ensureVisible(find.text(tab));
      await tester.tap(find.text(tab));
      await tester.pumpAndSettle();
    }

    for (final (tab, empty, title) in [
      (
        'Thoughts',
        'Nothing waiting. Records you write appear here until you work '
            'through them.',
        'New thought record',
      ),
      (
        'Challenged thoughts',
        'Nothing here yet. Records appear here once you have worked through '
            'them.',
        'New thought record',
      ),
      ('Maps of worry', 'No maps of worry yet.', 'New map of worry'),
      (
        'Experiments',
        'No behavioural experiments yet.',
        'New behavioural experiment',
      ),
      (
        'Positive data logs',
        'No positive data logs yet.',
        'New positive data log',
      ),
      ('Formulations', 'No formulations yet.', 'New formulation'),
    ]) {
      testWidgets('$tab says when it is empty and creates one of its kind', (
        tester,
      ) async {
        await openTab(tester, tab);
        expect(find.text(empty), findsOneWidget);

        await tester.tap(find.byType(FloatingActionButton));
        await tester.pumpAndSettle();
        expect(find.text(title), findsOneWidget);

        await tester.pageBack();
        await tester.pumpAndSettle();
        // The list is read again on return, so a new entry shows.
        expect(find.text(empty), findsOneWidget);
      });
    }

    testWidgets('shows a load failure on any tab and tries again', (
      tester,
    ) async {
      var calls = 0;
      when(
        () => service.listFormulations(search: any(named: 'search')),
      ).thenAnswer((_) async {
        calls++;
        if (calls == 1) {
          throw RecordException('unavailable');
        }
        return <Formulation>[];
      });

      await openTab(tester, 'Formulations');
      expect(find.text('Could not reach the server.'), findsOneWidget);
      expect(find.text('unavailable'), findsOneWidget);

      await tester.tap(find.text('Try again'));
      await tester.pumpAndSettle();
      expect(find.text('No formulations yet.'), findsOneWidget);
    });

    testWidgets('opens a map, marking one that rereads another', (
      tester,
    ) async {
      final created = Timestamp.fromDateTime(DateTime.utc(2026, 9, 25));
      when(
        () => service.listMapsOfWorry(search: any(named: 'search')),
      ).thenAnswer(
        (_) async => [
          MapOfWorry()
            ..id = 1
            ..event = 'first reading'
            ..createdAt = created,
          MapOfWorry()
            ..id = 2
            ..event = 'second reading'
            ..derivedFromId = 1
            ..createdAt = created,
        ],
      );
      when(() => service.getMapOfWorry(2)).thenAnswer(
        (_) async => GetMapOfWorryResponse()
          ..map = (MapOfWorry()
            ..id = 2
            ..event = 'second reading'
            ..createdAt = created),
      );

      await openTab(tester, 'Maps of worry');
      expect(find.byIcon(Icons.alt_route), findsOneWidget);
      expect(find.byIcon(Icons.account_tree_outlined), findsOneWidget);

      await tester.tap(find.text('second reading'));
      await tester.pumpAndSettle();
      verify(() => service.getMapOfWorry(2)).called(1);
      expect(find.text('Write an alternative reading'), findsOneWidget);
    });

    testWidgets('opens an experiment, marking one that was written up', (
      tester,
    ) async {
      when(
        () => service.listBehaviouralExperiments(
          completed: any(named: 'completed'),
          search: any(named: 'search'),
        ),
      ).thenAnswer(
        (_) async => [
          BehaviouralExperiment()
            ..id = 3
            ..plan = 'speak first in the meeting'
            ..createdAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 25))
            ..completedAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 27)),
        ],
      );
      when(() => service.getBehaviouralExperiment(3)).thenAnswer(
        (_) async => BehaviouralExperiment()
          ..id = 3
          ..plan = 'speak first in the meeting',
      );

      await openTab(tester, 'Experiments');
      expect(find.byIcon(Icons.fact_check_outlined), findsOneWidget);
      expect(find.textContaining('Written up on'), findsOneWidget);

      await tester.tap(find.text('speak first in the meeting'));
      await tester.pumpAndSettle();
      verify(() => service.getBehaviouralExperiment(3)).called(1);
    });

    testWidgets('opens a data log', (tester) async {
      when(
        () => service.listPositiveDataLogs(search: any(named: 'search')),
      ).thenAnswer(
        (_) async => [
          PositiveDataLog()
            ..id = 4
            ..belief = 'I am always late',
        ],
      );
      when(() => service.getPositiveDataLog(4)).thenAnswer(
        (_) async => PositiveDataLog()
          ..id = 4
          ..belief = 'I am always late',
      );

      await openTab(tester, 'Positive data logs');
      await tester.tap(find.text('I am always late'));
      await tester.pumpAndSettle();
      verify(() => service.getPositiveDataLog(4)).called(1);
      expect(find.text('Add evidence'), findsOneWidget);
    });

    testWidgets('opens a formulation', (tester) async {
      when(
        () => service.listFormulations(search: any(named: 'search')),
      ).thenAnswer(
        (_) async => [
          Formulation()
            ..id = 5
            ..beliefs = 'I am unlikeable'
            ..updatedAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 25)),
        ],
      );
      when(() => service.getFormulation(5)).thenAnswer(
        (_) async => Formulation()
          ..id = 5
          ..beliefs = 'I am unlikeable',
      );

      await openTab(tester, 'Formulations');
      await tester.tap(find.text('I am unlikeable'));
      await tester.pumpAndSettle();
      verify(() => service.getFormulation(5)).called(1);
    });

    testWidgets('opens a record, or works through it from the list', (
      tester,
    ) async {
      when(
        () => service.listThoughtRecords(
          challenged: any(named: 'challenged'),
          search: any(named: 'search'),
        ),
      ).thenAnswer((_) async => [buildRecord(id: 6, event: 'still to do')]);
      when(
        () => service.getThoughtRecord(6),
      ).thenAnswer((_) async => buildRecord(id: 6, event: 'still to do'));
      when(() => service.listBiases()).thenAnswer((_) async => []);

      await tester.pumpWidget(wrap(RecordList(service: service)));
      await tester.pumpAndSettle();

      await tester.tap(find.text('still to do'));
      await tester.pumpAndSettle();
      verify(() => service.getThoughtRecord(6)).called(1);
      await tester.pageBack();
      await tester.pumpAndSettle();

      await tester.tap(find.byIcon(Icons.psychology_outlined));
      await tester.pumpAndSettle();
      expect(find.text('Working through record 6'), findsOneWidget);
      await tester.pageBack();
      await tester.pumpAndSettle();

      verify(
        () => service.listThoughtRecords(challenged: false, search: ''),
      ).called(3);
    });

    testWidgets('opens the settings from the menu', (tester) async {
      setUpInMemoryPrefs();

      await tester.pumpWidget(wrap(RecordList(service: service)));
      await tester.pumpAndSettle();
      await tester.tap(find.byType(PopupMenuButton<String>));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Settings'));
      await tester.pumpAndSettle();

      expect(find.text('Server address'), findsOneWidget);
      await tester.pageBack();
      await tester.pumpAndSettle();
      verify(
        () => service.listThoughtRecords(challenged: false, search: ''),
      ).called(2);
    });

    testWidgets('opens the help from the menu', (tester) async {
      await tester.pumpWidget(wrap(RecordList(service: service)));
      await tester.pumpAndSettle();
      await tester.tap(find.byType(PopupMenuButton<String>));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Help'));
      await tester.pumpAndSettle();

      expect(
        find.textContaining('journal for cognitive behavioural therapy'),
        findsOneWidget,
      );
      await tester.pageBack();
      await tester.pumpAndSettle();
      // Nothing on the help page changes the records, so they are not
      // fetched again on the way back.
      verify(
        () => service.listThoughtRecords(challenged: false, search: ''),
      ).called(1);
    });
  });

  group('strongestFeeling', () {
    test('prefers a rated feeling over an unrated one', () {
      // A rating is a judgement the user made; an absent one is not a zero.
      final result = strongestFeeling([
        Feeling()..name = 'flat',
        Feeling()
          ..name = 'anxious'
          ..intensityBefore = 10,
      ]);

      expect(result, startsWith('anxious'));
    });

    test('counts the feelings it could not show', () {
      final result = strongestFeeling([
        Feeling()
          ..name = 'restless'
          ..intensityBefore = 85,
        Feeling()
          ..name = 'tired'
          ..intensityBefore = 40,
      ]);

      expect(result, 'restless 85% +1');
    });

    test('returns nothing when there are no feelings', () {
      expect(strongestFeeling(<Feeling>[]), isNull);
    });
  });

  group('formatEventDate', () {
    test('marks the fallback to when the record was written', () {
      // A record typed days later would otherwise look like it happened that
      // day, which would quietly corrupt any pattern the user spots.
      final rendered = formatEventDate(null, DateTime.utc(2026, 9, 27));

      expect(rendered, startsWith('~'));
    });

    test('uses the event time when the user gave one', () {
      final rendered = formatEventDate(
        DateTime.utc(2026, 9, 25, 12),
        DateTime.utc(2026, 9, 27),
      );

      expect(rendered, isNot(startsWith('~')));
    });
  });
}
