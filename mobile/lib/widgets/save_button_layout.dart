import 'package:material_ui/material_ui.dart';

/// The key of the Save button laid out by [SaveButtonLayout], so tests can
/// find it.
const saveButtonKey = Key('save');

/// Lays out a form above its Save button, keeping the button visible.
///
/// The button is part of the body rather than the Scaffold's bottom
/// navigation bar: the body is resized when the keyboard opens and the bottom
/// bar is not, so there the keyboard would cover the button while a field is
/// being typed into. The form scrolls; the button stays where it is.
class SaveButtonLayout extends StatelessWidget {
  const SaveButtonLayout({
    super.key,
    required this.label,
    required this.onPressed,
    required this.child,
  });

  /// The text of the button.
  final String label;

  /// Called when the button is pressed; null disables the button, which stays
  /// visible.
  final VoidCallback? onPressed;

  /// The form, normally a scrollable list of fields.
  final Widget child;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Expanded(child: child),
        SafeArea(
          top: false,
          child: Padding(
            padding: const EdgeInsets.all(16),
            child: SizedBox(
              width: double.infinity,
              child: FilledButton(
                key: saveButtonKey,
                onPressed: onPressed,
                child: Text(label),
              ),
            ),
          ),
        ),
      ],
    );
  }
}
