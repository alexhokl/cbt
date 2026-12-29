// ignore: unused_import
import 'package:intl/intl.dart' as intl;
import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for English (`en`).
class AppLocalizationsEn extends AppLocalizations {
  AppLocalizationsEn([String locale = 'en']) : super(locale);

  @override
  String get appTitle => 'cbt';

  @override
  String get tabToChallenge => 'Thoughts';

  @override
  String get tabChallenged => 'Challenged thoughts';

  @override
  String get tabMaps => 'Maps of worry';

  @override
  String get tabExperiments => 'Experiments';

  @override
  String get tabDataLogs => 'Positive data logs';

  @override
  String get tabFormulations => 'Formulations';

  @override
  String get menuBiases => 'Cognitive biases';

  @override
  String get menuSettings => 'Settings';

  @override
  String get menuHelp => 'Help';

  @override
  String get helpTitle => 'Help';

  @override
  String get helpIntro =>
      'cbt is a journal for cognitive behavioural therapy exercises. It keeps what you write and shows it back to you. It does not interpret an entry, score it or offer advice.';

  @override
  String get helpToChallenge =>
      'Thought records you have started but not yet worked through. A thought record is written in two sittings. At the time, write down the event, the negative thoughts it brought up and how you felt, rating each feeling 0–100 if you can. Later, open the record and choose \"Work through this\": name the cognitive biases in each thought, consider whether there is another way to look at it and the evidence for that view, then rate again how much you believe each thought and how strongly you feel each feeling.';

  @override
  String get helpChallenged =>
      'Thought records you have worked through, with the ratings from the time shown beside the later ones.';

  @override
  String get helpBiasesTitle => 'Cognitive biases';

  @override
  String get helpBiasesIntro =>
      'When you work through a thought, you can name the biases in it. These are the nine standard ones; any you add yourself appear beside them.';

  @override
  String get biasGeneralisingTheSpecific =>
      'Treating one event as a rule for everything, often in words such as \"always\", \"never\", \"everybody\" or \"nobody\".';

  @override
  String get biasMindReading =>
      'Concluding what someone else thinks or feels, usually about you, without evidence that they do.';

  @override
  String get biasMagnificationAndFiltering =>
      'Enlarging what went wrong while screening out what went well.';

  @override
  String get biasPolarisedThinking =>
      'Seeing things in all-or-nothing terms, with no middle ground between success and failure.';

  @override
  String get biasCatastrophising =>
      'Following a \"what if\" to the worst outcome, and assuming it could not be coped with.';

  @override
  String get biasPersonalisation =>
      'Taking what other people say or do as being about you, when it may have nothing to do with you.';

  @override
  String get biasBlaming =>
      'Putting the responsibility for a problem, or for how you feel, wholly on other people or circumstances.';

  @override
  String get biasSelfBlame =>
      'Holding yourself responsible for things outside your control, including how other people feel or what happens to them.';

  @override
  String get biasRigidThinking =>
      'Holding to your view of what is right, expecting others to come round to it, and resenting it when they do not.';

  @override
  String get helpMaps =>
      'A map of worry follows one event through: the thoughts it brought up, what those thoughts mean to you, the physical sensations, the feelings and the behaviour that resulted. A second map of the same event can be written as another reading of it, and the two are shown side by side.';

  @override
  String get helpExperiments =>
      'A behavioural experiment tests a prediction by trying something. Beforehand, write down what you are going to try, what you predict will happen and how you expect to feel. Afterwards, choose \"Write up how it went\": what actually happened, what you learned, how you can build on it, and how strongly each feeling was actually felt.';

  @override
  String get helpDataLogs =>
      'A positive data log sets a self-critical belief beside an alternative belief, with how strongly you hold each. Add evidence that supports the alternative belief as you notice it, and rate both beliefs again whenever you come back to the log; earlier ratings are kept with their dates.';

  @override
  String get helpFormulations =>
      'A formulation traces how early life experiences lead to beliefs, assumptions and rules for living, the events that set them off, and the negative thoughts and behaviours that keep the problem going. Start from whichever column you can; working backwards from the thoughts and behaviours is as valid as starting from the early experiences.';

  @override
  String get helpExampleLabel => 'Example';

  @override
  String get helpToChallengeExample =>
      'Event: a meeting was moved without anyone telling you.\nThought: \"they do not think my input matters\".\nFeeling: annoyed, 60%.';

  @override
  String get helpChallengedExample =>
      'The same record, worked through that evening.\nBias: mind-reading.\nAnother way to look at it: \"the organiser was rushed and the update went to an old list\".\nEvidence for it: \"the invite was sent late at night\".\nStill believe the thought: 30%. Annoyed now: 25%.';

  @override
  String get helpMapsExample =>
      'Event: a report comes back full of comments.\nThoughts: \"I got it all wrong\".\nWhat these thoughts mean: \"I am not good at my job\".\nPhysical sensations: tight shoulders.\nFeelings: worried, embarrassed.\nResultant behaviour: left the comments unopened until the next day.';

  @override
  String get helpExperimentsExample =>
      'Try: ask a question at the end of the team meeting.\nPredict: \"someone will think it is obvious\"; embarrassed, 70%.\nWhat actually happened: two people said they had the same question.\nLearned: the question was worth asking.\nBuild on it: ask the next one during the meeting.\nEmbarrassed, actually felt: 20%.';

  @override
  String get helpDataLogsExample =>
      'Self-critical belief: \"I am always late\", 70%.\nAlternative belief: \"I am on time for most things\", 30%.\nEvidence: arrived early for the dentist; caught the first train on Monday.\nRated again a week later: 55% and 45%.';

  @override
  String get helpFormulationsExample =>
      'Early life experiences: moved school three times as a child.\nBeliefs: \"people move on\".\nAssumptions: \"if I get attached, it will end\".\nRules for living: \"keep new colleagues at arm\'s length\".\nEvents: invited to a team lunch.\nThoughts: \"there is no point getting to know them\".\nBehaviours: eats at the desk.';

  @override
  String get helpAddTitle => 'New entries';

  @override
  String get helpAdd =>
      'The + button starts a new entry of the kind shown in the current section.';

  @override
  String get helpSettings =>
      'The address of your cbt server. Records are stored on that server, not on this device, and are not encrypted at rest.';

  @override
  String get emptyToChallenge =>
      'Nothing waiting. Records you write appear here until you work through them.';

  @override
  String get emptyChallenged =>
      'Nothing here yet. Records appear here once you have worked through them.';

  @override
  String get emptyMaps => 'No maps of worry yet.';

  @override
  String get emptyExperiments => 'No behavioural experiments yet.';

  @override
  String get newThoughtRecord => 'New thought record';

  @override
  String get editThoughtRecord => 'Edit thought record';

  @override
  String get newMapOfWorry => 'New map of worry';

  @override
  String get editMapOfWorry => 'Edit map of worry';

  @override
  String get newExperiment => 'New behavioural experiment';

  @override
  String get editExperiment => 'Edit behavioural experiment';

  @override
  String get fieldEvent => 'What happened';

  @override
  String get fieldEventHint => 'The situation, as plainly as you can put it';

  @override
  String get fieldWhen => 'When it happened';

  @override
  String get fieldWhenUnset => 'Not set';

  @override
  String fieldWhenWritten(String date) {
    return 'Written $date';
  }

  @override
  String get fieldThoughts => 'Thoughts';

  @override
  String get fieldFeelings => 'Feelings';

  @override
  String get fieldAlternativeView => 'Another way to look at this';

  @override
  String get fieldEvidence => 'Evidence for it';

  @override
  String get fieldFeelingsNow => 'How I feel now';

  @override
  String get fieldMeaning => 'What these thoughts mean';

  @override
  String get fieldSensations => 'Physical sensations';

  @override
  String get fieldBehaviour => 'What I did as a result';

  @override
  String get fieldPlan => 'What are you going to try?';

  @override
  String get fieldExperimentWhen => 'When you try it';

  @override
  String get fieldPrediction =>
      'What do you predict will happen and how will you feel?';

  @override
  String get fieldPredictedFeelings => 'Feelings you predict';

  @override
  String get fieldOutcome => 'What actually happened?';

  @override
  String get fieldLearned => 'What have you learned from this?';

  @override
  String get fieldBuildOn => 'How can you build on this?';

  @override
  String get addThought => 'Add a thought';

  @override
  String get addFeeling => 'Add a feeling';

  @override
  String get thoughtHint => 'What went through your mind';

  @override
  String get feelingNameHint => 'Feeling';

  @override
  String feelingRating(int rating) {
    return 'How strongly: $rating%';
  }

  @override
  String get feelingUnrated => 'Not rated';

  @override
  String get thoughtEvidence => 'What evidence supports this thought?';

  @override
  String thoughtEvidenceLabel(String evidence) {
    return 'Evidence: $evidence';
  }

  @override
  String get editThoughtEvidence => 'Evidence for this thought';

  @override
  String get markStrongest => 'Strongest thought';

  @override
  String get strongest => 'strongest';

  @override
  String get challenge => 'Work through this';

  @override
  String challengeTitle(int id) {
    return 'Working through record $id';
  }

  @override
  String get challengeIntro =>
      'This is what you wrote at the time. Read it back, then answer the questions that follow.';

  @override
  String get challengeStepBiases => 'Which of these describes the thinking?';

  @override
  String get thoughtIsFactual => 'This one was accurate';

  @override
  String get thoughtFactualBadge => 'accurate';

  @override
  String get challengeStepAlternative =>
      'Is there any other way you can look at this?';

  @override
  String get challengeStepEvidence =>
      'What evidence do you have to support this alternative view?';

  @override
  String get challengeStepBelief =>
      'How much do you still believe your initial thoughts?';

  @override
  String thoughtBelief(int rating) {
    return 'Still believe $rating%';
  }

  @override
  String get challengeStepRerate => 'How strongly do you feel these now?';

  @override
  String get challengeStepFeelingsNow => 'How do you feel now?';

  @override
  String get challengeQuestionsTitle => 'Questions that may help';

  @override
  String get challengeQuestionsIntro =>
      'Questions to think about while you look for another way to see the thought. They are prompts only: nothing here is saved with the record.';

  @override
  String get challengeSave => 'Save';

  @override
  String challengedOn(String date) {
    return 'Worked through on $date';
  }

  @override
  String get notYetChallenged => 'Not worked through yet';

  @override
  String get completeExperiment => 'Write up how it went';

  @override
  String completeTitle(int id) {
    return 'Writing up experiment $id';
  }

  @override
  String get completeIntro =>
      'This is what you planned and predicted. Read it back, then write down how it went.';

  @override
  String get completeStepRerate => 'How strongly did you actually feel these?';

  @override
  String get completeStepNewFeelings =>
      'Did you feel anything you did not predict?';

  @override
  String completedOn(String date) {
    return 'Written up on $date';
  }

  @override
  String get notYetCompleted => 'Not written up yet';

  @override
  String get planRequired =>
      'Write down what you are going to try before saving.';

  @override
  String get emptyDataLogs => 'No positive data logs yet.';

  @override
  String get newDataLog => 'New positive data log';

  @override
  String get editDataLog => 'Edit positive data log';

  @override
  String get fieldBelief => 'Self-critical belief';

  @override
  String get fieldAlternativeBelief => 'Alternative belief';

  @override
  String get fieldBelieveBelief =>
      'How strongly I believe the self-critical belief';

  @override
  String get fieldBelieveAlternative =>
      'How strongly I believe the alternative belief';

  @override
  String get fieldBeliefRatings => 'How strongly I believe this';

  @override
  String get fieldDataLogEvidence =>
      'Evidence to support the alternative belief and weaken the old belief';

  @override
  String get fieldEvidenceWhen => 'When it happened';

  @override
  String beliefRatingLine(String belief, String alternative) {
    return 'Belief $belief · alternative $alternative';
  }

  @override
  String get addEvidence => 'Add evidence';

  @override
  String get rateAgain => 'Rate again';

  @override
  String get rateAgainTitle => 'How strongly do you believe each now?';

  @override
  String get ratingRequired => 'Move at least one slider before saving.';

  @override
  String get beliefRequired => 'Write down the belief before saving.';

  @override
  String get deleteEvidenceTitle => 'Delete this evidence?';

  @override
  String get deleteEvidenceBody => 'There is no undo.';

  @override
  String evidenceCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count pieces of evidence',
      one: '1 piece of evidence',
      zero: 'No evidence yet',
    );
    return '$_temp0';
  }

  @override
  String get emptyFormulations => 'No formulations yet.';

  @override
  String get newFormulation => 'New formulation';

  @override
  String get editFormulation => 'Edit formulation';

  @override
  String get formulationIntro =>
      'How early life experiences lead to thoughts and behaviours. Start from whichever column you can.';

  @override
  String get fieldEarlyExperiences => 'Early life experiences';

  @override
  String get fieldBeliefs => 'Beliefs';

  @override
  String get fieldAssumptions => 'Assumptions';

  @override
  String get fieldRulesForLiving => 'Rules for living';

  @override
  String get fieldFormulationEvents => 'Events';

  @override
  String get fieldMaintainingThoughts =>
      'Negative thoughts maintaining the problem';

  @override
  String get fieldMaintainingBehaviours => 'Behaviours maintaining the problem';

  @override
  String get formulationRequired =>
      'Write down at least one column before saving.';

  @override
  String get alternativeReading => 'An alternative reading of the same event';

  @override
  String get theMapThisReworks => 'The map this reworks';

  @override
  String get createAlternative => 'Write an alternative reading';

  @override
  String get biasesTitle => 'Cognitive biases';

  @override
  String get biasBuiltin => 'Builtin';

  @override
  String get biasAdd => 'Add a bias';

  @override
  String get biasBuiltinLocked =>
      'The builtin biases cannot be changed, so your past records always read the same way.';

  @override
  String get settingsTitle => 'Settings';

  @override
  String get settingsBackendUrl => 'Server address';

  @override
  String get settingsBackendUrlHelp =>
      'The address of your cbt server, reachable over your tailnet.';

  @override
  String get settingsTheme => 'Theme';

  @override
  String get settingsThemeSystem => 'System';

  @override
  String get settingsThemeLight => 'Light';

  @override
  String get settingsThemeDark => 'Dark';

  @override
  String get settingsVersion => 'Version';

  @override
  String get settingsPrivacy =>
      'Records are stored on your server and are not encrypted at rest.';

  @override
  String get save => 'Save';

  @override
  String get cancel => 'Cancel';

  @override
  String get delete => 'Delete';

  @override
  String get add => 'Add';

  @override
  String get retry => 'Try again';

  @override
  String get deleteRecordTitle => 'Delete this record?';

  @override
  String get deleteRecordBody =>
      'This removes the record and everything on it. There is no undo.';

  @override
  String get eventRequired => 'Write down what happened before saving.';

  @override
  String get loadFailed => 'Could not reach the server.';
}
