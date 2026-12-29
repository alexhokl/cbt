import 'package:material_ui/material_ui.dart';
import 'package:flutter_helper/theme.dart';
import 'package:flutter_helper/ui.dart';

import 'l10n/app_localizations.dart';
import 'widgets/record_list.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  // Loaded before the first frame, so the app never flashes the wrong theme.
  runApp(CbtApp(initialThemeMode: await loadThemeMode()));
}

/// CbtApp is a journal for cognitive behavioural therapy thought records.
///
/// It records what you write and shows it back to you. It never interprets an
/// entry, scores it, or offers advice: the questions it shows during the
/// challenge flow are quotations from the method, not the application forming
/// a view about what you wrote.
class CbtApp extends StatelessWidget {
  const CbtApp({super.key, this.initialThemeMode = ThemeMode.system});

  /// The theme mode to start with, as stored by the settings page.
  final ThemeMode initialThemeMode;

  static final _themes = themesFromSeed(appSeedColor);

  @override
  Widget build(BuildContext context) {
    return ThemeModeScope(
      initialMode: initialThemeMode,
      builder: (context, mode) => MaterialApp(
        onGenerateTitle: (context) => AppLocalizations.of(context)!.appTitle,
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        theme: _themes.light,
        darkTheme: _themes.dark,
        themeMode: mode,
        home: const RecordList(),
      ),
    );
  }
}
