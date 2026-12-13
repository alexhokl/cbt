import 'package:cbt/proto/record.pb.dart';
import 'package:cbt/services/record_service.dart';
import 'package:cbt/l10n/app_localizations_en.dart';
import 'package:cbt/widgets/formulation_detail_page.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';

import 'challenge_page_test.dart' show MockRecordService, wrap;
import 'page_test_helpers.dart';

void main() {
  late MockRecordService service;

  setUp(() {
    service = MockRecordService();
  });

  testWidgets('shows only the columns written', (tester) async {
    when(() => service.getFormulation(2)).thenAnswer(
      (_) async => Formulation()
        ..id = 2
        ..earlyExperiences = 'moved school three times as a child'
        ..beliefs = 'people move on'
        ..behaviours = 'eats at the desk',
    );

    await tester.pumpWidget(
      wrap(FormulationDetailPage(formulationId: 2, service: service)),
    );
    await tester.pumpAndSettle();

    expect(find.text('Early life experiences'), findsOneWidget);
    expect(find.text('moved school three times as a child'), findsOneWidget);
    expect(find.text('people move on'), findsOneWidget);
    expect(find.text('Behaviours maintaining the problem'), findsOneWidget);
    expect(find.text('Assumptions'), findsNothing);
    expect(find.text('Rules for living'), findsNothing);
  });

  testWidgets('offers a retry when the server cannot be reached', (
    tester,
  ) async {
    when(
      () => service.getFormulation(2),
    ).thenThrow(RecordException('unavailable'));

    await tester.pumpWidget(
      wrap(FormulationDetailPage(formulationId: 2, service: service)),
    );
    await tester.pumpAndSettle();

    expect(find.text('Try again'), findsOneWidget);
  });

  Formulation buildFormulation() => Formulation()
    ..id = 2
    ..beliefs = 'people move on';

  Finder appBarIcon(IconData icon) =>
      find.descendant(of: find.byType(AppBar), matching: find.byIcon(icon));

  testWidgets('loads again after a failure', (tester) async {
    var calls = 0;
    when(() => service.getFormulation(2)).thenAnswer((_) async {
      calls++;
      if (calls == 1) {
        throw RecordException('unavailable');
      }
      return buildFormulation();
    });

    await tester.pumpWidget(
      wrap(FormulationDetailPage(formulationId: 2, service: service)),
    );
    await tester.pumpAndSettle();
    expect(find.text('unavailable'), findsOneWidget);
    expect(appBarIcon(Icons.edit_outlined), findsNothing);

    await tester.tap(find.text('Try again'));
    await tester.pumpAndSettle();
    expect(find.text('people move on'), findsOneWidget);
  });

  testWidgets('deletes the formulation once confirmed', (tester) async {
    when(
      () => service.getFormulation(2),
    ).thenAnswer((_) async => buildFormulation());
    when(() => service.deleteFormulation(2)).thenAnswer((_) async {});

    await pumpPushed(
      tester,
      FormulationDetailPage(formulationId: 2, service: service),
    );
    await tester.tap(appBarIcon(Icons.delete_outline));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();
    verifyNever(() => service.deleteFormulation(any()));

    await tester.tap(appBarIcon(Icons.delete_outline));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Delete'));
    await tester.pumpAndSettle();

    verify(() => service.deleteFormulation(2)).called(1);
    expect(find.text('launcher'), findsOneWidget);
  });

  testWidgets('shows why the formulation could not be deleted', (tester) async {
    when(
      () => service.getFormulation(2),
    ).thenAnswer((_) async => buildFormulation());
    when(
      () => service.deleteFormulation(2),
    ).thenThrow(RecordException('permission denied'));

    await tester.pumpWidget(
      wrap(FormulationDetailPage(formulationId: 2, service: service)),
    );
    await tester.pumpAndSettle();
    await tester.tap(appBarIcon(Icons.delete_outline));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Delete'));
    await tester.pumpAndSettle();

    expect(find.text('permission denied'), findsOneWidget);
  });

  testWidgets('opens the formulation for editing and reloads it', (
    tester,
  ) async {
    when(
      () => service.getFormulation(2),
    ).thenAnswer((_) async => buildFormulation());

    await tester.pumpWidget(
      wrap(FormulationDetailPage(formulationId: 2, service: service)),
    );
    await tester.pumpAndSettle();
    await tester.tap(appBarIcon(Icons.edit_outlined));
    await tester.pumpAndSettle();
    expect(find.widgetWithText(TextField, 'people move on'), findsOneWidget);
    await tester.pageBack();
    await tester.pumpAndSettle();

    verify(() => service.getFormulation(2)).called(2);
  });

  group('formulationSummary', () {
    final l10n = AppLocalizationsEn();

    test('uses the beliefs when they are written', () {
      expect(
        formulationSummary(
          Formulation()
            ..beliefs = 'people move on'
            ..earlyExperiences = 'moved school',
          l10n,
        ),
        'people move on',
      );
    });

    test('is empty for a formulation with nothing written', () {
      expect(formulationSummary(Formulation(), l10n), '');
    });
  });
}
