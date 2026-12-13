import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';

import 'challenge_page_test.dart' show wrap;

/// Opens [page] on top of a launcher screen, so a page that pops itself
/// returns to something a test can find.
Future<void> pumpPushed(WidgetTester tester, Widget page) async {
  await tester.pumpWidget(
    wrap(
      Builder(
        builder: (context) => Scaffold(
          body: TextButton(
            onPressed: () => Navigator.of(
              context,
            ).push(MaterialPageRoute<void>(builder: (_) => page)),
            child: const Text('launcher'),
          ),
        ),
      ),
    ),
  );
  await tester.tap(find.text('launcher'));
  await tester.pumpAndSettle();
}

/// The text field of a form, found by its label.
Finder field(String label) => find.widgetWithText(TextField, label);

/// Scrolls the form to the field labelled [label] and types [text] into it.
Future<void> enterField(WidgetTester tester, String label, String text) async {
  await tester.scrollUntilVisible(
    field(label),
    100,
    scrollable: find.byType(Scrollable).first,
  );
  await tester.enterText(field(label), text);
}
