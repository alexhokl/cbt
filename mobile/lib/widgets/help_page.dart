import 'package:material_ui/material_ui.dart';

import '../l10n/app_localizations.dart';

/// HelpPage describes what each section of the app is for.
///
/// It describes the exercises and how the app records them. Like the rest of
/// the app it says nothing about what an entry means: it is a description of
/// the method, not advice.
class HelpPage extends StatelessWidget {
  const HelpPage({super.key});

  /// The builtin cognitive biases with their descriptions, in the order of
  /// `database.BuiltinBiasNames`. The names are the fixed vocabulary the
  /// server seeds and the challenge page shows, so they are not translated;
  /// only the descriptions are.
  static List<(String, String)> builtinBiases(AppLocalizations l10n) => [
    ('generalising the specific', l10n.biasGeneralisingTheSpecific),
    ('mind-reading', l10n.biasMindReading),
    ('magnification and filtering', l10n.biasMagnificationAndFiltering),
    ('polarised thinking', l10n.biasPolarisedThinking),
    ('catastrophising', l10n.biasCatastrophising),
    ('personalisation', l10n.biasPersonalisation),
    ('blaming', l10n.biasBlaming),
    ('self-blame', l10n.biasSelfBlame),
    ('rigid thinking', l10n.biasRigidThinking),
  ];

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

    Widget sectionCard((String, String, String?) section) {
      final (heading, body, example) = section;
      return _HelpCard(
        heading: heading,
        children: [
          Text(body),
          if (example != null) ...[
            const SizedBox(height: 12),
            Text(l10n.helpExampleLabel, style: textTheme.labelMedium),
            const SizedBox(height: 4),
            Text(example, style: textTheme.bodySmall),
          ],
        ],
      );
    }

    // The biases are named while a thought is worked through, so they are
    // described right after the two thought record sections.
    final biasCard = _HelpCard(
      key: const Key('helpBiases'),
      heading: l10n.helpBiasesTitle,
      children: [
        Text(l10n.helpBiasesIntro),
        for (final (name, description) in builtinBiases(l10n)) ...[
          const SizedBox(height: 12),
          Text(name, style: textTheme.titleSmall),
          const SizedBox(height: 2),
          Text(description),
        ],
      ],
    );

    return Scaffold(
      appBar: AppBar(title: Text(l10n.helpTitle)),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Text(l10n.helpIntro, style: textTheme.bodyLarge),
          const SizedBox(height: 16),
          for (final section in sections.take(2)) sectionCard(section),
          biasCard,
          for (final section in sections.skip(2)) sectionCard(section),
        ],
      ),
    );
  }
}

/// One card of the help page: a heading over its content.
class _HelpCard extends StatelessWidget {
  const _HelpCard({super.key, required this.heading, required this.children});

  final String heading;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(heading, style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 8),
            ...children,
          ],
        ),
      ),
    );
  }
}
