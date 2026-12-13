import 'package:material_ui/material_ui.dart';

import '../l10n/app_localizations.dart';

/// HelpPage describes what each section of the app is for.
///
/// It describes the exercises and how the app records them. Like the rest of
/// the app it says nothing about what an entry means: it is a description of
/// the method, not advice.
class HelpPage extends StatelessWidget {
  const HelpPage({super.key});

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final textTheme = Theme.of(context).textTheme;

    // The headings are the labels the sections carry on the home screen, so
    // each paragraph is found under the name the user already sees. Each
    // exercise has an invented example of what might be written in it; the +
    // button and Settings have nothing to show by example.
    final List<(String, String, String?)> sections = [
      (l10n.tabToChallenge, l10n.helpToChallenge, l10n.helpToChallengeExample),
      (l10n.tabChallenged, l10n.helpChallenged, l10n.helpChallengedExample),
      (l10n.tabMaps, l10n.helpMaps, l10n.helpMapsExample),
      (l10n.tabExperiments, l10n.helpExperiments, l10n.helpExperimentsExample),
      (l10n.tabDataLogs, l10n.helpDataLogs, l10n.helpDataLogsExample),
      (
        l10n.tabFormulations,
        l10n.helpFormulations,
        l10n.helpFormulationsExample,
      ),
      (l10n.helpAddTitle, l10n.helpAdd, null),
      (l10n.settingsTitle, l10n.helpSettings, null),
    ];

    return Scaffold(
      appBar: AppBar(title: Text(l10n.helpTitle)),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Text(l10n.helpIntro, style: textTheme.bodyLarge),
          const SizedBox(height: 16),
          for (final (heading, body, example) in sections)
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(heading, style: textTheme.titleMedium),
                    const SizedBox(height: 8),
                    Text(body),
                    if (example != null) ...[
                      const SizedBox(height: 12),
                      Text(l10n.helpExampleLabel, style: textTheme.labelMedium),
                      const SizedBox(height: 4),
                      Text(example, style: textTheme.bodySmall),
                    ],
                  ],
                ),
              ),
            ),
        ],
      ),
    );
  }
}
