import 'package:cbt/widgets/help_page.dart';
import 'package:flutter_test/flutter_test.dart';

import 'challenge_page_test.dart' show wrap;

void main() {
  testWidgets('describes every section under the name it has on the home '
      'screen', (tester) async {
    await tester.pumpWidget(wrap(const HelpPage()));
    await tester.pumpAndSettle();

    expect(find.text('Help'), findsOneWidget);
    expect(
      find.textContaining('It does not interpret an entry'),
      findsOneWidget,
    );

    // Each heading is followed by the start of its paragraph. The list is
    // built lazily, so each one is scrolled into view first.
    const sections = {
      'Thoughts': 'Thought records you have started',
      'Challenged thoughts': 'Thought records you have worked through',
      'Maps of worry': 'A map of worry follows one event',
      'Experiments': 'A behavioural experiment tests a prediction',
      'Positive data logs': 'A positive data log sets a self-critical belief',
      'Formulations': 'A formulation traces how early life experiences',
      'New entries': 'The + button starts a new entry',
      'Settings': 'The address of your cbt server',
    };
    for (final MapEntry(key: heading, value: body) in sections.entries) {
      await tester.scrollUntilVisible(find.textContaining(body), 200);
      expect(find.text(heading), findsOneWidget, reason: heading);
      expect(find.textContaining(body), findsOneWidget, reason: heading);
    }
  });
}
