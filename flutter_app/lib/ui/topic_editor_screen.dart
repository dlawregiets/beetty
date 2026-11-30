import 'package:flutter/foundation.dart' show kIsWeb;
import 'package:flutter/material.dart';

import '../core/models.dart';
import '../engine/beetty_engine.dart';
import '../theme/beetty_theme.dart';
import 'widgets.dart';

class TopicEditorScreen extends StatefulWidget {
  const TopicEditorScreen({
    super.key,
    required this.config,
    required this.topic,
    required this.engine,
    required this.onBack,
    required this.onSaved,
  });

  final BeettyConfig config;
  final TopicConfig? topic;
  final BeettyEngine engine;
  final VoidCallback onBack;
  final VoidCallback onSaved;

  @override
  State<TopicEditorScreen> createState() => _TopicEditorScreenState();
}

class _TopicEditorScreenState extends State<TopicEditorScreen> {
  late final TextEditingController _name;
  late final TextEditingController _filter;
  late final TextEditingController _dedupe;
  late final TextEditingController _templateTitle;
  late final TextEditingController _templateBody;
  late final TextEditingController _publishTopic;
  late String _broker;
  late int _qos;
  late bool _notify;
  late bool _showRawPayload;
  late bool _publishEnabled;
  final _formKey = GlobalKey<FormState>();
  var _saving = false;
  String? _error;

  bool get _isNew => widget.topic == null;

  @override
  void initState() {
    super.initState();
    final topic = widget.topic;
    _name = TextEditingController(text: topic?.name ?? '');
    _filter = TextEditingController(text: topic?.filter ?? '');
    _dedupe = TextEditingController(text: topic?.dedupeIdPath ?? 'id');
    _templateTitle = TextEditingController(text: topic?.templateTitle ?? '');
    _templateBody = TextEditingController(text: topic?.templateBody ?? '');
    _publishTopic = TextEditingController(text: topic?.publishTopic ?? '');
    final brokers = widget.config.brokers;
    // New topics default to the first broker.
    _broker = brokers.any((b) => b.id == topic?.broker)
        ? topic!.broker
        : (brokers.isNotEmpty ? brokers.first.id : defaultBrokerId);
    _qos = topic?.qos ?? 1;
    _notify = topic?.notify ?? false;
    _showRawPayload = topic?.showRawPayload ?? false;
    _publishEnabled = topic?.publishEnabled ?? false;
  }

  @override
  void dispose() {
    _name.dispose();
    _filter.dispose();
    _dedupe.dispose();
    _templateTitle.dispose();
    _templateBody.dispose();
    _publishTopic.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    if (!(_formKey.currentState?.validate() ?? false)) {
      setState(() => _error = 'Fix the highlighted fields');
      return;
    }
    final filter = _filter.text.trim();
    final existing = widget.topic;
    final id = existing?.id ?? 'topic-${DateTime.now().millisecondsSinceEpoch}';
    final topic = TopicConfig(
      id: id,
      name: _name.text.trim(),
      broker: _broker,
      filter: filter,
      qos: _qos,
      dedupeIdPath: _dedupe.text.trim().isEmpty ? 'id' : _dedupe.text.trim(),
      dedupeWindowSeconds: existing?.dedupeWindowSeconds ?? 5,
      templateTitle: _templateTitle.text.trim().isEmpty
          ? null
          : _templateTitle.text.trim(),
      templateBody: _templateBody.text.trim().isEmpty
          ? null
          : _templateBody.text.trim(),
      notify: _notify,
      showRawPayload: _showRawPayload,
      publishEnabled: _publishEnabled,
      publishTopic: _publishTopic.text.trim(),
    );
    // An edited topic keeps its place; a new one goes last.
    final topics = List.of(widget.config.topics);
    final index = topics.indexWhere((candidate) => candidate.id == id);
    if (index >= 0) {
      topics[index] = topic;
    } else {
      topics.add(topic);
    }
    final next = widget.config.copyWith(topics: topics);
    final validation = next.validate(browser: kIsWeb);
    if (validation.isNotEmpty) {
      setState(() => _error = validation.join('\n'));
      return;
    }
    setState(() {
      _saving = true;
      _error = null;
    });
    if (_notify && kIsWeb) {
      await widget.engine.requestNotificationPermission();
    }
    final errors = await widget.engine.updateConfig(next);
    if (!mounted) return;
    setState(() => _saving = false);
    if (errors.isEmpty) {
      widget.onSaved();
    } else {
      setState(() => _error = errors.join('\n'));
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: beettySubAppBar(
        context,
        title: _isNew ? 'Add topic' : 'Edit topic',
        onBack: widget.onBack,
      ),
      body: Form(
        key: _formKey,
        autovalidateMode: AutovalidateMode.onUserInteraction,
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            SectionCard(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  TextField(
                    controller: _name,
                    decoration: const InputDecoration(
                      labelText: 'Display name',
                    ),
                  ),
                  const SizedBox(height: 10),
                  DropdownButtonFormField<String>(
                    initialValue: _broker,
                    dropdownColor: beettyConsole,
                    borderRadius: BorderRadius.zero,
                    style: Theme.of(context).textTheme.bodyMedium
                        ?.copyWith(color: beettyConsoleText),
                    decoration: const InputDecoration(labelText: 'Broker'),
                    items: [
                      for (final broker in widget.config.brokers)
                        DropdownMenuItem(
                          value: broker.id,
                          child: Text(
                            broker.displayName,
                            style: const TextStyle(color: beettyConsoleText),
                          ),
                        ),
                    ],
                    onChanged: (value) {
                      if (value != null) setState(() => _broker = value);
                    },
                  ),
                  const SizedBox(height: 10),
                  TextFormField(
                    controller: _filter,
                    decoration: const InputDecoration(
                      labelText: 'MQTT topic filter',
                    ),
                    validator: (value) {
                      final filter = (value ?? '').trim();
                      if (filter.isEmpty) return 'Topic filter is required';
                      if (filter.contains(' ') || filter.contains('\n')) {
                        return 'Topic filters cannot contain spaces';
                      }
                      return null;
                    },
                  ),
                  const SizedBox(height: 16),
                  const SectionLabel('QoS'),
                  const SizedBox(height: 6),
                  Wrap(
                    spacing: 8,
                    children: [
                      for (final qos in [0, 1, 2])
                        BeettyChip(
                          label: '$qos',
                          selected: _qos == qos,
                          onSelected: (_) => setState(() => _qos = qos),
                        ),
                    ],
                  ),
                  const SizedBox(height: 16),
                  TextField(
                    controller: _dedupe,
                    decoration: const InputDecoration(
                      labelText: 'Dedupe ID field (JSON path)',
                    ),
                  ),
                  const SizedBox(height: 10),
                  TextField(
                    controller: _templateTitle,
                    decoration: const InputDecoration(
                      labelText: 'Title template',
                    ),
                  ),
                  const SizedBox(height: 10),
                  TextField(
                    controller: _templateBody,
                    decoration: const InputDecoration(
                      labelText: 'Body template',
                    ),
                  ),
                ],
              ),
            ),
            SectionCard(
              child: Column(
                children: [
                  SwitchListTile(
                    contentPadding: EdgeInsets.zero,
                    value: _notify,
                    onChanged: (value) => setState(() => _notify = value),
                    title: const Text('Notify for this topic'),
                  ),
                  SwitchListTile(
                    contentPadding: EdgeInsets.zero,
                    value: _showRawPayload,
                    onChanged: (value) =>
                        setState(() => _showRawPayload = value),
                    title: const Text('Show raw payload'),
                    subtitle: const Text(
                      'Adds a collapsed raw-payload section to the message '
                      'detail; hidden entirely when off.',
                    ),
                  ),
                  SwitchListTile(
                    contentPadding: EdgeInsets.zero,
                    value: _publishEnabled,
                    onChanged: (value) =>
                        setState(() => _publishEnabled = value),
                    title: const Text('Allow sending from this device'),
                  ),
                  if (_publishEnabled) ...[
                    const SizedBox(height: 8),
                    TextField(
                      controller: _publishTopic,
                      decoration: const InputDecoration(
                        labelText: 'Publish topic',
                      ),
                    ),
                  ],
                ],
              ),
            ),
            if (_error != null) ...[
              ErrorBanner(message: _error!),
              const SizedBox(height: 6),
            ],
            Row(
              children: [
                FilledButton(
                  onPressed: _saving ? null : _save,
                  child: const Text('Save topic'),
                ),
                const SizedBox(width: 12),
                OutlinedButton(
                  onPressed: widget.onBack,
                  child: const Text('Cancel'),
                ),
              ],
            ),
            const SizedBox(height: 40),
          ],
        ),
      ),
    );
  }
}
