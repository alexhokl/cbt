import 'package:material_ui/material_ui.dart';
import 'package:flutter_helper/format.dart';
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart';

import '../l10n/app_localizations.dart';
import '../proto/record.pb.dart';
import '../services/record_service.dart';
import 'feeling_suggestions.dart';
import 'save_button_layout.dart';
import 'settings_page.dart';

/// A feeling being entered, before it is sent. It is a small mutable holder
/// rather than the wire type so the sliders have somewhere to write.
class FeelingDraft {
  FeelingDraft({this.name = '', this.intensity, this.rated = false});

  String name;
  int? intensity;
  bool rated;
}

/// A thought being entered, before it is sent.
class ThoughtDraft {
  ThoughtDraft({this.body = '', this.evidence = '', this.isHot = false});

  String body;
  String evidence;
  bool isHot;
}

/// EditRecordPage creates a thought record, or edits the columns of one that
/// already exists.
///
/// Only the event is required. A record is normally opened in the moment with
/// little more than that, so nothing else is allowed to block saving.
class EditRecordPage extends StatefulWidget {
  const EditRecordPage({super.key, this.record, this.service});

  final ThoughtRecord? record;
  final RecordService? service;

  @override
  State<EditRecordPage> createState() => _EditRecordPageState();
}

class _EditRecordPageState extends State<EditRecordPage> {
  final TextEditingController _eventController = TextEditingController();
  final List<ThoughtDraft> _thoughts = <ThoughtDraft>[];
  final List<FeelingDraft> _feelings = <FeelingDraft>[];

  DateTime? _occurredAt;
  bool _saving = false;
  String? _eventError;

  bool get _isEditing => widget.record != null;

  @override
  void initState() {
    super.initState();
    final record = widget.record;
    if (record != null) {
      _eventController.text = record.event;
      if (record.hasOccurredAt()) {
        _occurredAt = record.occurredAt.toDateTime().toLocal();
      }
    }
  }

  @override
  void dispose() {
    _eventController.dispose();
    super.dispose();
  }

  Future<RecordService> _service() async =>
      widget.service ?? await BackendConfig.buildService();

  Future<void> _pickDate() async {
    final now = DateTime.now();
    final picked = await showDatePicker(
      context: context,
      initialDate: _occurredAt ?? now,
      // Events are in the past. Offering future dates would only invite
      // mistyped entries that sort above everything real.
      firstDate: DateTime(now.year - 5),
      lastDate: now,
    );
    if (picked != null) {
      setState(() => _occurredAt = picked);
    }
  }

  Future<void> _save() async {
    final l10n = AppLocalizations.of(context)!;
    if (_eventController.text.trim().isEmpty) {
      setState(() => _eventError = l10n.eventRequired);
      return;
    }

    setState(() {
      _saving = true;
      _eventError = null;
    });

    try {
      final service = await _service();
      if (_isEditing) {
        final request = UpdateThoughtRecordRequest()
          ..id = widget.record!.id
          ..event = _eventController.text;
        if (_occurredAt != null) {
          request.occurredAt = timestampFrom(_occurredAt!);
        }
        await service.updateThoughtRecord(request);
      } else {
        final request = CreateThoughtRecordRequest()
          ..event = _eventController.text;
        if (_occurredAt != null) {
          request.occurredAt = timestampFrom(_occurredAt!);
        }
        for (final thought in _thoughts) {
          if (thought.body.trim().isEmpty) {
            continue;
          }
          request.thoughts.add(
            ThoughtInput()
              ..body = thought.body
              ..evidence = thought.evidence
              ..isHot = thought.isHot,
          );
        }
        for (final feeling in _feelings) {
          if (feeling.name.trim().isEmpty) {
            continue;
          }
          final input = FeelingInput()..name = feeling.name;
          if (feeling.rated && feeling.intensity != null) {
            input.intensity = feeling.intensity!;
          }
          request.feelings.add(input);
        }
        await service.createThoughtRecord(request);
      }

      if (!mounted) return;
      Navigator.of(context).pop();
    } on RecordException catch (error) {
      if (!mounted) return;
      setState(() => _saving = false);
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text(error.message)));
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;

    return Scaffold(
      appBar: AppBar(
        title: Text(
          _isEditing ? l10n.editThoughtRecord : l10n.newThoughtRecord,
        ),
      ),
      // The Save button stays above the keyboard; see SaveButtonLayout.
      body: SaveButtonLayout(
        label: l10n.save,
        onPressed: _saving ? null : _save,
        child: ListView(
            padding: const EdgeInsets.all(16),
            children: [
              TextField(
                controller: _eventController,
                minLines: 3,
                maxLines: 8,
                autofocus: !_isEditing,
                decoration: InputDecoration(
                  labelText: l10n.fieldEvent,
                  hintText: l10n.fieldEventHint,
                  errorText: _eventError,
                  border: const OutlineInputBorder(),
                ),
              ),
              const SizedBox(height: 16),
              ListTile(
                contentPadding: EdgeInsets.zero,
                title: Text(l10n.fieldWhen),
                subtitle: Text(
                  _occurredAt == null
                      ? l10n.fieldWhenUnset
                      : formatDate(_occurredAt!),
                ),
                trailing: const Icon(Icons.calendar_today_outlined),
                onTap: _pickDate,
              ),

              // Thoughts and feelings are only offered on creation. Changing them
              // afterwards is done from the detail page against the real ids, so
              // that a re-rating can be tied to the feeling it belongs to.
              if (!_isEditing) ...[
                const SizedBox(height: 16),
                Text(
                  l10n.fieldThoughts,
                  style: Theme.of(context).textTheme.titleSmall,
                ),
                for (var index = 0; index < _thoughts.length; index++)
                  _thoughtEditor(index, l10n),
                TextButton.icon(
                  onPressed: () => setState(() => _thoughts.add(ThoughtDraft())),
                  icon: const Icon(Icons.add),
                  label: Text(l10n.addThought),
                ),
                const SizedBox(height: 16),
                Text(
                  l10n.fieldFeelings,
                  style: Theme.of(context).textTheme.titleSmall,
                ),
                for (var index = 0; index < _feelings.length; index++)
                  _feelingEditor(index, l10n),
                TextButton.icon(
                  onPressed: () => setState(() => _feelings.add(FeelingDraft())),
                  icon: const Icon(Icons.add),
                  label: Text(l10n.addFeeling),
                ),
              ],
            ],
        ),
      ),
    );
  }

  Widget _thoughtEditor(int index, AppLocalizations l10n) {
    final draft = _thoughts[index];

    // Keyed by the draft, so removing a thought above this one does not hand
    // this card's text field (and the text typed into it) to another draft.
    return Card(
      key: ObjectKey(draft),
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          children: [
            TextField(
              onChanged: (value) => draft.body = value,
              minLines: 2,
              maxLines: 5,
              decoration: InputDecoration(
                hintText: l10n.thoughtHint,
                border: const OutlineInputBorder(),
              ),
            ),
            const SizedBox(height: 8),
            // Optional, and often only known later; the detail page is where
            // it is added after the record has been saved.
            TextField(
              key: Key('thoughtEvidence-$index'),
              onChanged: (value) => draft.evidence = value,
              minLines: 1,
              maxLines: 5,
              decoration: InputDecoration(
                hintText: l10n.thoughtEvidence,
                border: const OutlineInputBorder(),
              ),
            ),
            Row(
              children: [
                Expanded(child: Text(l10n.markStrongest)),
                Switch(
                  value: draft.isHot,
                  onChanged: (value) {
                    setState(() {
                      // Only one thought can be the strongest, so marking one
                      // clears the rest rather than letting the server reject
                      // the whole record on save.
                      for (final other in _thoughts) {
                        other.isHot = false;
                      }
                      draft.isHot = value;
                    });
                  },
                ),
                IconButton(
                  icon: const Icon(Icons.delete_outline),
                  onPressed: () => setState(() => _thoughts.removeAt(index)),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }

  Widget _feelingEditor(int index, AppLocalizations l10n) => FeelingDraftEditor(
    // Keyed by the draft for the same reason as the thought cards.
    key: ObjectKey(_feelings[index]),
    draft: _feelings[index],
    onChanged: () => setState(() {}),
    onRemove: () => setState(() => _feelings.removeAt(index)),
  );
}

/// FeelingDraftEditor edits one [FeelingDraft]: a name and an optional rating.
/// It writes straight into the draft and calls [onChanged] so the owning page
/// can rebuild.
class FeelingDraftEditor extends StatelessWidget {
  const FeelingDraftEditor({
    super.key,
    required this.draft,
    required this.onChanged,
    required this.onRemove,
  });

  final FeelingDraft draft;
  final VoidCallback onChanged;
  final VoidCallback onRemove;

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          children: [
            Row(
              children: [
                Expanded(
                  // Suggestions help find a precise word; any other name is
                  // still accepted as typed.
                  child: Autocomplete<FeelingSuggestion>(
                    initialValue: TextEditingValue(text: draft.name),
                    optionsBuilder: (value) =>
                        matchFeelingSuggestions(value.text),
                    displayStringForOption: (suggestion) => suggestion.name,
                    onSelected: (suggestion) {
                      draft.name = suggestion.name;
                      onChanged();
                    },
                    fieldViewBuilder:
                        (context, controller, focusNode, onFieldSubmitted) =>
                            TextField(
                              controller: controller,
                              focusNode: focusNode,
                              onChanged: (value) => draft.name = value,
                              onSubmitted: (_) => onFieldSubmitted(),
                              decoration: InputDecoration(
                                hintText: l10n.feelingNameHint,
                                border: const OutlineInputBorder(),
                              ),
                            ),
                    optionsViewBuilder: _suggestionList,
                  ),
                ),
                IconButton(
                  icon: const Icon(Icons.delete_outline),
                  onPressed: onRemove,
                ),
              ],
            ),
            Row(
              children: [
                // Rating stays optional: writing down that you felt ashamed is
                // worth something even when you are in no state to put a
                // number on it.
                Checkbox(
                  value: draft.rated,
                  onChanged: (value) {
                    draft.rated = value ?? false;
                    draft.intensity ??= 50;
                    onChanged();
                  },
                ),
                Expanded(
                  child: draft.rated
                      ? Slider(
                          value: (draft.intensity ?? 50).toDouble(),
                          min: 0,
                          max: 100,
                          divisions: 20,
                          label: '${draft.intensity ?? 50}%',
                          onChanged: (value) {
                            draft.intensity = value.round();
                            onChanged();
                          },
                        )
                      : Text(l10n.feelingUnrated),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }

  Widget _suggestionList(
    BuildContext context,
    AutocompleteOnSelected<FeelingSuggestion> onSelected,
    Iterable<FeelingSuggestion> options,
  ) {
    return Align(
      alignment: Alignment.topLeft,
      child: Material(
        elevation: 4,
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxHeight: 280, maxWidth: 400),
          child: ListView(
            padding: EdgeInsets.zero,
            shrinkWrap: true,
            children: [
              for (final suggestion in options)
                ListTile(
                  title: Text(suggestion.name),
                  subtitle: Text(suggestion.label),
                  onTap: () => onSelected(suggestion),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

/// Converts a local date to the wire timestamp type.
Timestamp timestampFrom(DateTime value) =>
    Timestamp.fromDateTime(value.toUtc());
