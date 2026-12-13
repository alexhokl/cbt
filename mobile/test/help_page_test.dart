import 'package:cbt/widgets/help_page.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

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

    // Each heading is followed by the start of its paragraph and, for the
    // exercises, an example. The list is built lazily, so each card is
    // scrolled into view first.
    const sections = [
      (
        'Thoughts',
        'Thought records you have started',
        'Event: a meeting was moved',
      ),
      (
        'Challenged thoughts',
        'Thought records you have worked through',
        'Bias: mind-reading.',
      ),
      (
        'Maps of worry',
        'A map of worry follows one event',
        'Event: a report comes back full of comments.',
      ),
      (
        'Experiments',
        'A behavioural experiment tests a prediction',
        'Try: ask a question at the end of the team meeting.',
      ),
      (
        'Positive data logs',
        'A positive data log sets a self-critical belief',
        'Self-critical belief: "I am always late"',
      ),
      (
        'Formulations',
        'A formulation traces how early life experiences',
        'Early life experiences: moved school three times',
      ),
      ('New entries', 'The + button starts a new entry', null),
      ('Settings', 'The address of your cbt server', null),
    ];
    for (final (heading, body, example) in sections) {
      await tester.scrollUntilVisible(find.textContaining(body), 200);
      expect(find.text(heading), findsOneWidget, reason: heading);
      expect(find.textContaining(body), findsOneWidget, reason: heading);

      final card = find.ancestor(
        of: find.textContaining(body),
        matching: find.byType(Card),
      );
      final label = find.descendant(of: card, matching: find.text('Example'));
      if (example == null) {
        expect(label, findsNothing, reason: heading);
      } else {
        await tester.scrollUntilVisible(find.textContaining(example), 200);
        expect(label, findsOneWidget, reason: heading);
        expect(
          find.descendant(of: card, matching: find.textContaining(example)),
          findsOneWidget,
          reason: heading,
        );
      }
    }
  });
}
