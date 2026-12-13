import 'package:cbt/widgets/save_button_layout.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import 'challenge_page_test.dart' show wrap;

void main() {
  /// A form far taller than the screen, with a text field near the bottom.
  Widget form({VoidCallback? onPressed}) => Scaffold(
        body: SaveButtonLayout(
          label: 'Save',
          onPressed: onPressed,
          child: ListView(
            children: [
              for (var i = 0; i < 30; i++)
                ListTile(title: Text('a cancelled train $i')),
              const TextField(key: Key('field')),
            ],
          ),
        ),
      );

  testWidgets('keeps the button in place while the form scrolls',
      (tester) async {
    await tester.pumpWidget(wrap(form(onPressed: () {})));

    final before = tester.getRect(find.byKey(saveButtonKey));
    await tester.scrollUntilVisible(find.byKey(const Key('field')), 200);
    await tester.pumpAndSettle();

    expect(find.byKey(saveButtonKey).hitTestable(), findsOneWidget);
    expect(tester.getRect(find.byKey(saveButtonKey)), before);
  });

  testWidgets('keeps the button above the keyboard', (tester) async {
    var pressed = 0;
    await tester.pumpWidget(wrap(form(onPressed: () => pressed++)));

    await tester.scrollUntilVisible(find.byKey(const Key('field')), 200);
    await tester.showKeyboard(find.byKey(const Key('field')));
    const keyboardHeight = 900.0;
    tester.view.viewInsets = const FakeViewPadding(bottom: keyboardHeight);
    addTearDown(tester.view.resetViewInsets);
    await tester.pumpAndSettle();

    final screenHeight =
        tester.view.physicalSize.height / tester.view.devicePixelRatio;
    final keyboardTop =
        screenHeight - keyboardHeight / tester.view.devicePixelRatio;
    expect(
      tester.getRect(find.byKey(saveButtonKey)).bottom,
      lessThanOrEqualTo(keyboardTop),
    );

    await tester.tap(find.byKey(saveButtonKey));
    expect(pressed, 1);
  });

  testWidgets('shows a disabled button rather than hiding it', (tester) async {
    await tester.pumpWidget(wrap(form()));

    expect(find.byKey(saveButtonKey), findsOneWidget);
    expect(
      tester.widget<FilledButton>(find.byKey(saveButtonKey)).onPressed,
      isNull,
    );
  });
}
