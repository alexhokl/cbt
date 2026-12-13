import 'package:cbt/proto/record.pb.dart';
import 'package:cbt/services/record_service.dart';
import 'package:cbt/widgets/edit_map_page.dart';
import 'package:cbt/widgets/map_detail_page.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart';

import 'challenge_page_test.dart' show MockRecordService, wrap;
import 'page_test_helpers.dart';

class FakeCreateMapRequest extends Fake implements CreateMapOfWorryRequest {}

class FakeUpdateMapRequest extends Fake implements UpdateMapOfWorryRequest {}

MapOfWorry buildMap({int id = 2, String thoughts = 'I will fail the exam'}) {
  return MapOfWorry()
    ..id = id
    ..event = 'the exam timetable came out'
    ..thoughts = thoughts
    ..whatTheseThoughtsMean = 'I am not good enough'
    ..physicalSensations = 'tight chest'
    ..resultantBehaviour = 'stayed up all night'
    ..createdAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 25, 12))
    ..feelings.addAll([
      Feeling()
        ..id = 1
        ..name = 'anxious'
        ..intensityBefore = 70,
      Feeling()
        ..id = 2
        ..name = 'tired',
    ]);
}

void main() {
  setUpAll(() {
    registerFallbackValue(FakeCreateMapRequest());
    registerFallbackValue(FakeUpdateMapRequest());
  });

  late MockRecordService service;

  setUp(() {
    service = MockRecordService();
  });

  group('MapDetailPage', () {
    testWidgets('shows every column and the feelings', (tester) async {
      when(
        () => service.getMapOfWorry(2),
      ).thenAnswer((_) async => GetMapOfWorryResponse()..map = buildMap());

      await tester.pumpWidget(wrap(MapDetailPage(mapId: 2, service: service)));
      await tester.pumpAndSettle();

      for (final text in [
        'the exam timetable came out',
        'I will fail the exam',
        'I am not good enough',
        'tight chest',
        'stayed up all night',
        'anxious 70%',
        'tired',
        'Written Sep 25, 2026',
      ]) {
        expect(find.textContaining(text), findsOneWidget, reason: text);
      }
      // Without a link to another map there is nothing to contrast with.
      expect(find.text('The map this reworks'), findsNothing);
      expect(
        find.text('An alternative reading of the same event'),
        findsNothing,
      );
    });

    testWidgets('shows the map it reworks and its alternatives', (
      tester,
    ) async {
      when(() => service.getMapOfWorry(2)).thenAnswer(
        (_) async => GetMapOfWorryResponse()
          ..map = (buildMap()
            ..occurredAt = Timestamp.fromDateTime(
              DateTime.utc(2026, 9, 20, 12),
            ))
          ..derivedFrom = buildMap(id: 1, thoughts: 'everyone will see')
          ..alternatives.add(buildMap(id: 3, thoughts: 'one exam is not all')),
      );

      await tester.pumpWidget(wrap(MapDetailPage(mapId: 2, service: service)));
      await tester.pumpAndSettle();

      expect(find.text('The map this reworks'), findsOneWidget);
      expect(find.text('everyone will see'), findsOneWidget);
      expect(find.text('Sep 20, 2026'), findsOneWidget);
      await tester.scrollUntilVisible(
        find.text('one exam is not all'),
        200,
        scrollable: find.byType(Scrollable).first,
      );
      expect(
        find.text('An alternative reading of the same event'),
        findsOneWidget,
      );
    });

    testWidgets('shows a load failure and tries again', (tester) async {
      var calls = 0;
      when(() => service.getMapOfWorry(2)).thenAnswer((_) async {
        calls++;
        if (calls == 1) {
          throw RecordException('connection refused');
        }
        return GetMapOfWorryResponse()..map = buildMap();
      });

      await tester.pumpWidget(wrap(MapDetailPage(mapId: 2, service: service)));
      await tester.pumpAndSettle();

      expect(find.text('Could not reach the server.'), findsOneWidget);
      expect(find.text('connection refused'), findsOneWidget);
      // Nothing can be edited, deleted or reworked before the map is loaded.
      expect(find.byIcon(Icons.edit_outlined), findsNothing);
      expect(find.byType(FloatingActionButton), findsNothing);

      await tester.tap(find.text('Try again'));
      await tester.pumpAndSettle();

      expect(find.text('I will fail the exam'), findsOneWidget);
    });

    testWidgets('deletes the map once confirmed', (tester) async {
      when(
        () => service.getMapOfWorry(2),
      ).thenAnswer((_) async => GetMapOfWorryResponse()..map = buildMap());
      when(() => service.deleteMapOfWorry(2)).thenAnswer((_) async {});

      await pumpPushed(tester, MapDetailPage(mapId: 2, service: service));

      await tester.tap(find.byIcon(Icons.delete_outline));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Cancel'));
      await tester.pumpAndSettle();
      verifyNever(() => service.deleteMapOfWorry(any()));

      await tester.tap(find.byIcon(Icons.delete_outline));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Delete'));
      await tester.pumpAndSettle();

      verify(() => service.deleteMapOfWorry(2)).called(1);
      expect(find.text('launcher'), findsOneWidget);
    });

    testWidgets('stays on the map when the server refuses to delete it', (
      tester,
    ) async {
      when(
        () => service.getMapOfWorry(2),
      ).thenAnswer((_) async => GetMapOfWorryResponse()..map = buildMap());
      when(
        () => service.deleteMapOfWorry(2),
      ).thenThrow(RecordException('the map has alternatives'));

      await pumpPushed(tester, MapDetailPage(mapId: 2, service: service));
      await tester.tap(find.byIcon(Icons.delete_outline));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Delete'));
      await tester.pumpAndSettle();

      expect(find.text('the map has alternatives'), findsOneWidget);
      expect(find.text('I will fail the exam'), findsOneWidget);
    });

    testWidgets('edits the map and shows it again', (tester) async {
      when(
        () => service.getMapOfWorry(2),
      ).thenAnswer((_) async => GetMapOfWorryResponse()..map = buildMap());
      when(
        () => service.updateMapOfWorry(any()),
      ).thenAnswer((_) async => buildMap());

      await tester.pumpWidget(wrap(MapDetailPage(mapId: 2, service: service)));
      await tester.pumpAndSettle();
      await tester.tap(find.byIcon(Icons.edit_outlined));
      await tester.pumpAndSettle();

      expect(find.text('Edit map of worry'), findsOneWidget);
      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();

      final request =
          verify(() => service.updateMapOfWorry(captureAny())).captured.single
              as UpdateMapOfWorryRequest;
      expect(request.id, 2);
      // The page is read again on return, so the edit shows.
      verify(() => service.getMapOfWorry(2)).called(2);
    });

    testWidgets('writes an alternative reading of the map', (tester) async {
      when(
        () => service.getMapOfWorry(2),
      ).thenAnswer((_) async => GetMapOfWorryResponse()..map = buildMap());
      when(
        () => service.createMapOfWorry(any()),
      ).thenAnswer((_) async => buildMap(id: 3));

      await tester.pumpWidget(wrap(MapDetailPage(mapId: 2, service: service)));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Write an alternative reading'));
      await tester.pumpAndSettle();

      expect(find.text('New map of worry'), findsOneWidget);
      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();

      final request =
          verify(() => service.createMapOfWorry(captureAny())).captured.single
              as CreateMapOfWorryRequest;
      expect(request.derivedFromId, 2);
      expect(request.event, 'the exam timetable came out');
      verify(() => service.getMapOfWorry(2)).called(2);
    });
  });

  group('EditMapPage', () {
    testWidgets('refuses to save without the event', (tester) async {
      await tester.pumpWidget(wrap(EditMapPage(service: service)));
      await tester.pumpAndSettle();

      expect(find.text('New map of worry'), findsOneWidget);
      expect(find.text('Not set'), findsOneWidget);
      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();

      expect(
        find.text('Write down what happened before saving.'),
        findsOneWidget,
      );
      verifyNever(() => service.createMapOfWorry(any()));
    });

    testWidgets('sends every column of a new map', (tester) async {
      when(
        () => service.createMapOfWorry(any()),
      ).thenAnswer((_) async => buildMap());

      await pumpPushed(tester, EditMapPage(service: service));

      await tester.tap(find.text('When it happened'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('OK'));
      await tester.pumpAndSettle();
      expect(find.text('Not set'), findsNothing);

      await enterField(tester, 'What happened', 'a client email');
      await enterField(tester, 'Thoughts', 'they are unhappy');
      await enterField(tester, 'What these thoughts mean', 'I will lose them');
      await enterField(tester, 'Physical sensations', 'hot face');
      await enterField(tester, 'What I did as a result', 'did not reply');

      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();

      final request =
          verify(() => service.createMapOfWorry(captureAny())).captured.single
              as CreateMapOfWorryRequest;
      expect(request.event, 'a client email');
      expect(request.thoughts, 'they are unhappy');
      expect(request.whatTheseThoughtsMean, 'I will lose them');
      expect(request.physicalSensations, 'hot face');
      expect(request.resultantBehaviour, 'did not reply');
      expect(request.hasOccurredAt(), isTrue);
      expect(request.hasDerivedFromId(), isFalse);
      expect(find.text('launcher'), findsOneWidget);
    });

    testWidgets('fills the columns of the map being edited', (tester) async {
      final mapOfWorry = buildMap()
        ..occurredAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 20, 12));
      when(
        () => service.updateMapOfWorry(any()),
      ).thenAnswer((_) async => mapOfWorry);

      await tester.pumpWidget(
        wrap(EditMapPage(mapOfWorry: mapOfWorry, service: service)),
      );
      await tester.pumpAndSettle();

      expect(find.text('Sep 20, 2026'), findsOneWidget);
      await enterField(tester, 'Thoughts', 'I might pass');
      await tester.scrollUntilVisible(
        find.widgetWithText(TextField, 'tight chest'),
        100,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();

      final request =
          verify(() => service.updateMapOfWorry(captureAny())).captured.single
              as UpdateMapOfWorryRequest;
      expect(request.id, 2);
      expect(request.thoughts, 'I might pass');
      expect(request.physicalSensations, 'tight chest');
      expect(request.occurredAt.toDateTime(), DateTime.utc(2026, 9, 20, 12));
    });

    testWidgets('starts an alternative from the event only', (tester) async {
      final origin = buildMap()
        ..occurredAt = Timestamp.fromDateTime(DateTime.utc(2026, 9, 20, 12));

      await tester.pumpWidget(
        wrap(EditMapPage(derivedFrom: origin, service: service)),
      );
      await tester.pumpAndSettle();

      // The original reading is shown to answer, but not copied into the
      // fields: copying the thoughts would defeat the purpose.
      expect(find.text('The map this reworks'), findsOneWidget);
      expect(find.text('I will fail the exam'), findsOneWidget);
      expect(find.text('stayed up all night'), findsOneWidget);
      expect(
        find.widgetWithText(TextField, 'the exam timetable came out'),
        findsOneWidget,
      );
      expect(
        find.widgetWithText(TextField, 'I will fail the exam'),
        findsNothing,
      );
      expect(find.text('Sep 20, 2026'), findsOneWidget);
    });

    testWidgets('shows a failed save and lets it be tried again', (
      tester,
    ) async {
      when(
        () => service.createMapOfWorry(any()),
      ).thenThrow(RecordException('server unavailable'));

      await tester.pumpWidget(wrap(EditMapPage(service: service)));
      await tester.pumpAndSettle();
      await tester.enterText(field('What happened'), 'a client email');
      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();

      expect(find.text('server unavailable'), findsOneWidget);
      final save = tester.widget<FilledButton>(find.byType(FilledButton));
      expect(save.onPressed, isNotNull);
    });
  });
}
