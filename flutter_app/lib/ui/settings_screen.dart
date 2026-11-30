import 'package:file_picker/file_picker.dart';
import 'package:flutter/foundation.dart' show kIsWeb;
import 'package:flutter/material.dart';

import '../core/config_bundle.dart';
import '../core/app_version.dart';
import '../core/formatting.dart';
import '../core/platform.dart';
import '../core/models.dart';
import '../engine/beetty_engine.dart';
import '../services/message_sound.dart';
import '../theme/beetty_theme.dart';
import 'broker_editor_dialog.dart';
import 'feed_screen.dart' show connectionColor;
import 'widgets.dart';

class SettingsScreen extends StatefulWidget {
  const SettingsScreen({
    super.key,
    required this.state,
    required this.engine,
    required this.configBundle,
    required this.onPlaySound,
    required this.appVersion,
    required this.appBuildNumber,
    required this.onBack,
    required this.onAddTopic,
    required this.onEditTopic,
  });

  final BeettyState state;
  final BeettyEngine engine;
  final ConfigBundleCodec configBundle;
  final ValueChanged<MessageSound> onPlaySound;
  final String appVersion;
  final String appBuildNumber;
  final VoidCallback onBack;
  final VoidCallback onAddTopic;
  final ValueChanged<TopicConfig> onEditTopic;

  @override
  State<SettingsScreen> createState() => _SettingsScreenState();
}

class _SettingsScreenState extends State<SettingsScreen> {
  late final _maxMessages = TextEditingController(
    text: widget.state.config.retention.maxMessages.toString(),
  );
  late final _maxAge = TextEditingController(
    text: widget.state.config.retention.maxAgeDays.toString(),
  );
  late final _burstWindow = TextEditingController(
    text: widget.state.config.notifications.burstWindowSeconds.toString(),
  );
  late final _burstMax = TextEditingController(
    text: widget.state.config.notifications.burstMax.toString(),
  );
  var _hideContent = false;
  var _sound = MessageSound.chime;
  var _saving = false;
  var _dirty = false;
  String? _message;

  @override
  void initState() {
    super.initState();
    _hideContent = widget.state.config.notifications.hideContentOnLockscreen;
    _sound = widget.state.config.notifications.sound;
    for (final controller in [_maxMessages, _maxAge, _burstWindow, _burstMax]) {
      controller.addListener(_markDirty);
    }
  }

  /// Any field edit marks the screen dirty; one save writes everything.
  void _markDirty() {
    if (!_dirty) setState(() => _dirty = true);
  }

  @override
  void dispose() {
    _maxMessages.dispose();
    _maxAge.dispose();
    _burstWindow.dispose();
    _burstMax.dispose();
    super.dispose();
  }

  Future<void> _saveConfig(BeettyConfig next) async {
    setState(() {
      _saving = true;
      _message = null;
    });
    final errors = await widget.engine.updateConfig(next);
    if (!mounted) return;
    setState(() {
      _saving = false;
      _message = errors.isEmpty ? 'Saved' : errors.join('\n');
    });
  }

  Future<void> _saveAll() async {
    final maxMessages = int.tryParse(_maxMessages.text.trim());
    final maxAge = int.tryParse(_maxAge.text.trim());
    final burstWindow = int.tryParse(_burstWindow.text.trim());
    final burstMax = int.tryParse(_burstMax.text.trim());
    if (maxMessages == null ||
        maxAge == null ||
        burstWindow == null ||
        burstMax == null) {
      setState(() => _message = 'Numeric fields must be numbers');
      return;
    }
    final next = widget.state.config.copyWith(
      retention: RetentionConfig(maxMessages: maxMessages, maxAgeDays: maxAge),
      notifications: NotificationSettings(
        burstWindowSeconds: burstWindow,
        burstMax: burstMax,
        hideContentOnLockscreen: _hideContent,
        sound: _sound,
      ),
    );
    await _saveConfig(next);
    if (!mounted) return;
    if (_message == 'Saved') setState(() => _dirty = false);
  }

  /// Selecting a tone previews it; it is persisted by the next save.
  void _changeSound(MessageSound sound) {
    setState(() {
      _sound = sound;
      _dirty = true;
    });
    widget.onPlaySound(sound);
  }

  Future<void> _editBroker(BrokerConfig? broker) async {
    final edited = await showBrokerEditor(context, broker: broker);
    if (edited == null || !mounted) return;
    final config = widget.state.config;
    final List<BrokerConfig> brokers;
    if (broker == null) {
      final id = uniqueBrokerId(
        edited.name.isEmpty ? edited.displayName : edited.name,
        config.brokers.map((b) => b.id),
      );
      brokers = [...config.brokers, edited.copyWith(id: id)];
    } else {
      // The id never changes: topics reference it.
      brokers = [
        for (final candidate in config.brokers)
          candidate.id == broker.id
              ? edited.copyWith(id: broker.id)
              : candidate,
      ];
    }
    await _saveConfig(config.copyWith(brokers: brokers));
  }

  void _showError(String message) {
    ScaffoldMessenger.of(context)
      ..hideCurrentSnackBar()
      ..showSnackBar(SnackBar(content: Text(message)));
  }

  Future<void> _deleteBroker(BrokerConfig broker) async {
    final config = widget.state.config;
    final users = config.topicsFor(broker.id).length;
    if (users > 0) {
      _showError('$users topic(s) still use this broker');
      return;
    }
    if (config.brokers.length == 1) {
      _showError('At least one broker is required');
      return;
    }
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Delete broker?'),
        content: Text('Remove ${broker.displayName}?'),
        actions: [
          OutlinedButton(
            onPressed: () => Navigator.pop(context, false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(context, true),
            child: const Text('Delete'),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    final brokers = config.brokers
        .where((candidate) => candidate.id != broker.id)
        .toList(growable: false);
    await _saveConfig(config.copyWith(brokers: brokers));
  }

  Future<void> _deleteTopic(TopicConfig topic) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Delete topic?'),
        content: Text('Remove ${topic.displayName} and its subscription?'),
        actions: [
          OutlinedButton(
            onPressed: () => Navigator.pop(context, false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(context, true),
            child: const Text('Delete'),
          ),
        ],
      ),
    );
    if (confirmed != true) return;
    final topics = widget.state.config.topics
        .where((candidate) => candidate.id != topic.id)
        .toList(growable: false);
    await _saveConfig(widget.state.config.copyWith(topics: topics));
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: beettySubAppBar(context, title: 'Settings', onBack: widget.onBack),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          _ConnectionCard(
            state: widget.state,
            engine: widget.engine,
            onBackgroundWifiOnlyChanged: (value) => _saveConfig(
              widget.state.config.copyWith(backgroundWifiOnly: value),
            ),
          ),
          _BrokersCard(
            state: widget.state,
            onAdd: () => _editBroker(null),
            onEdit: _editBroker,
            onDelete: _deleteBroker,
          ),
          _TopicsCard(
            topics: widget.state.config.topics,
            brokers: widget.state.config.brokers,
            onAdd: widget.onAddTopic,
            onEdit: widget.onEditTopic,
            onDelete: _deleteTopic,
          ),
          SectionCard(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const SectionLabel('Retention'),
                const SizedBox(height: 12),
                Row(
                  children: [
                    Expanded(
                      child: TextField(
                        controller: _maxMessages,
                        keyboardType: TextInputType.number,
                        decoration: const InputDecoration(
                          labelText: 'Max stored messages',
                        ),
                      ),
                    ),
                    const SizedBox(width: 12),
                    Expanded(
                      child: TextField(
                        controller: _maxAge,
                        keyboardType: TextInputType.number,
                        decoration: const InputDecoration(
                          labelText: 'Max age (days)',
                        ),
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 12),
              ],
            ),
          ),
          SectionCard(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const SectionLabel('Notifications'),
                const SizedBox(height: 12),
                Row(
                  children: [
                    Expanded(
                      child: TextField(
                        controller: _burstWindow,
                        keyboardType: TextInputType.number,
                        decoration: const InputDecoration(
                          labelText: 'Burst window (seconds)',
                        ),
                      ),
                    ),
                    const SizedBox(width: 12),
                    Expanded(
                      child: TextField(
                        controller: _burstMax,
                        keyboardType: TextInputType.number,
                        decoration: const InputDecoration(
                          labelText: 'Burst max',
                        ),
                      ),
                    ),
                  ],
                ),
                if (playsInAppMessageSound) ...[
                  DropdownButtonFormField<MessageSound>(
                    initialValue: _sound,
                    dropdownColor: beettyConsole,
                    borderRadius: BorderRadius.zero,
                    style: Theme.of(context).textTheme.bodyMedium
                        ?.copyWith(color: beettyConsoleText),
                    decoration: const InputDecoration(
                      labelText: 'Message sound',
                      helperText:
                          'Plays when a message triggers a notification.',
                    ),
                    items: [
                      for (final sound in MessageSound.values)
                        DropdownMenuItem(
                          value: sound,
                          child: Text(
                            sound.label,
                            style: const TextStyle(color: beettyConsoleText),
                          ),
                        ),
                    ],
                    onChanged: _saving
                        ? null
                        : (value) {
                            if (value != null) _changeSound(value);
                          },
                  ),
                  Align(
                    alignment: Alignment.centerRight,
                    child: TextButton.icon(
                      onPressed: _sound == MessageSound.off
                          ? null
                          : () => widget.onPlaySound(_sound),
                      icon: const Icon(Icons.volume_up_outlined),
                      label: const Text('Preview'),
                    ),
                  ),
                ],
                SwitchListTile(
                  contentPadding: EdgeInsets.zero,
                  value: _hideContent,
                  onChanged: (value) => setState(() {
                    _hideContent = value;
                    _dirty = true;
                  }),
                  title: const Text('Hide message content'),
                  subtitle: const Text(
                    'Show only the topic name and “New message”.',
                  ),
                ),
                if (kIsWeb)
                  Padding(
                    padding: const EdgeInsets.only(bottom: 12),
                    child: Text(
                      'Browser notifications ask for permission when you save '
                      'a topic with notifications enabled.',
                      style: Theme.of(context).textTheme.bodySmall
                          ?.copyWith(color: beettyCardMuted),
                    ),
                  ),
              ],
            ),
          ),
          _ConfigTransferCard(
            config: widget.state.config,
            engine: widget.engine,
            codec: widget.configBundle,
          ),
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 4),
            child: Center(
              child: BeettyVersionBadge(
                text:
                    'Beetty ${formatAppVersion(version: widget.appVersion, buildNumber: widget.appBuildNumber)}',
              ),
            ),
          ),
          Center(
            child: TextButton(
              onPressed: () => showLicensePage(
                context: context,
                applicationName: 'Beetty',
                applicationVersion: formatAppVersion(
                  version: widget.appVersion,
                  buildNumber: widget.appBuildNumber,
                ),
                applicationLegalese:
                    'Copyright 2026 Doug Steigerwald.\n'
                    'Licensed under the Apache License, Version 2.0.',
              ),
              child: const Text('Open-source licenses'),
            ),
          ),
          if (_message != null)
            Container(
              margin: const EdgeInsets.only(bottom: 12),
              padding: const EdgeInsets.all(12),
              decoration: BoxDecoration(border: Border.all(color: beettyBorder)),
              child: Text(
                _message!,
                style: Theme.of(context).textTheme.bodySmall,
              ),
            ),
          const SizedBox(height: 40),
        ],
      ),
      bottomNavigationBar: Padding(
        padding: const EdgeInsets.fromLTRB(16, 8, 16, 12),
        child: Row(
          children: [
            Expanded(
              child: Text(
                _dirty ? 'Unsaved changes' : 'All changes saved',
                style: Theme.of(context).textTheme.bodySmall
                    ?.copyWith(color: _dirty ? beettyYellow : beettyMuted),
              ),
            ),
            FilledButton(
              onPressed: !_dirty || _saving ? null : _saveAll,
              child: const Text('Save changes'),
            ),
          ],
        ),
      ),
    );
  }
}

class _ConfigTransferCard extends StatefulWidget {
  const _ConfigTransferCard({
    required this.config,
    required this.engine,
    required this.codec,
  });

  final BeettyConfig config;
  final BeettyEngine engine;
  final ConfigBundleCodec codec;

  @override
  State<_ConfigTransferCard> createState() => _ConfigTransferCardState();
}

class _ConfigTransferCardState extends State<_ConfigTransferCard> {
  var _busy = false;
  String? _status;

  Future<void> _export() async {
    setState(() {
      _busy = true;
      _status = null;
    });
    try {
      final bytes = await widget.codec.export(widget.config);
      final uri = await FilePicker.saveFile(
        fileName: 'beetty-config.zip',
        bytes: bytes,
        mimeType: 'application/zip',
        dialogTitle: 'Export Beetty config',
      );
      if (!mounted) return;
      setState(() {
        _busy = false;
        _status = uri == null ? 'Export cancelled' : 'Exported';
      });
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _busy = false;
        _status = 'Export failed: $error';
      });
    }
  }

  Future<void> _import() async {
    setState(() {
      _busy = true;
      _status = null;
    });
    try {
      final file = await FilePicker.pickFile(
        dialogTitle: 'Import Beetty config',
        type: FileType.custom,
        allowedExtensions: ['zip'],
      );
      if (file == null) {
        if (!mounted) return;
        setState(() {
          _busy = false;
          _status = 'Import cancelled';
        });
        return;
      }
      final result = await widget.codec.import(await file.readAsBytes());
      if (!mounted) return;
      if (result.config == null) {
        setState(() {
          _busy = false;
          _status = result.error ?? 'Import failed';
        });
        return;
      }
      final errors = await widget.engine.updateConfig(result.config!);
      if (!mounted) return;
      setState(() {
        _busy = false;
        _status = errors.isEmpty ? 'Imported' : errors.join('\n');
      });
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _busy = false;
        _status = 'Import failed: $error';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const SectionLabel('Config transfer'),
          const SizedBox(height: 6),
          Text(
            'Export or import config and topics as a ZIP. '
            'Broker passwords are excluded.',
            style: Theme.of(context).textTheme.bodySmall
                ?.copyWith(color: beettyCardMuted),
          ),
          const SizedBox(height: 12),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              FilledButton(
                onPressed: _busy ? null : _export,
                child: const Text('Export config'),
              ),
              OutlinedButton(
                onPressed: _busy ? null : _import,
                child: const Text('Import config'),
              ),
            ],
          ),
          if (_status != null) ...[
            const SizedBox(height: 10),
            Text(_status!, style: Theme.of(context).textTheme.bodySmall),
          ],
        ],
      ),
    );
  }
}

class _ConnectionCard extends StatelessWidget {
  const _ConnectionCard({
    required this.state,
    required this.engine,
    required this.onBackgroundWifiOnlyChanged,
  });

  final BeettyState state;
  final BeettyEngine engine;
  final ValueChanged<bool> onBackgroundWifiOnlyChanged;

  /// Only Android keeps listening in the background.
  static bool get _runsInBackground => isAndroidApp;

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const SectionLabel('Connection'),
          const SizedBox(height: 4),
          Text(
            connectionSummaryLabel(state.connection, state.brokerConnections),
            style: Theme.of(context).textTheme.labelMedium?.copyWith(
              color: state.connection is BeettyConnected
                  ? beettyCardKey
                  : beettyCardMuted,
            ),
          ),
          const SizedBox(height: 12),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              FilledButton(
                onPressed: state.running
                    ? () => engine.stop()
                    : () => engine.start(),
                child: Text(
                  state.running ? 'Stop listening' : 'Start listening',
                ),
              ),
              OutlinedButton(
                onPressed: () => engine.reload(),
                child: const Text('Reload config'),
              ),
            ],
          ),
          if (_runsInBackground)
            SwitchListTile(
              contentPadding: EdgeInsets.zero,
              value: state.config.backgroundWifiOnly,
              onChanged: onBackgroundWifiOnlyChanged,
              title: const Text('Background on Wi-Fi only'),
              subtitle: const Text(
                'Saves battery and data: on mobile data, listening pauses '
                'while the app is closed and resumes when you open it or '
                'join Wi-Fi.',
              ),
            ),
        ],
      ),
    );
  }
}

class _BrokersCard extends StatelessWidget {
  const _BrokersCard({
    required this.state,
    required this.onAdd,
    required this.onEdit,
    required this.onDelete,
  });

  final BeettyState state;
  final VoidCallback onAdd;
  final ValueChanged<BrokerConfig> onEdit;
  final ValueChanged<BrokerConfig> onDelete;

  @override
  Widget build(BuildContext context) {
    final brokers = state.config.brokers;
    final textTheme = Theme.of(context).textTheme;
    return SectionCard(
      padding: 16,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(child: SectionLabel('Brokers (${brokers.length})')),
              FilledButton(onPressed: onAdd, child: const Text('Add broker')),
            ],
          ),
          const SizedBox(height: 8),
          for (final broker in brokers)
            Padding(
              padding: const EdgeInsets.only(top: 10),
              child: Row(
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Wrap(
                          spacing: 8,
                          runSpacing: 4,
                          crossAxisAlignment: WrapCrossAlignment.center,
                          children: [
                            Text(
                              broker.displayName,
                              style: textTheme.bodyMedium?.copyWith(
                                fontWeight: FontWeight.bold,
                              ),
                            ),
                            _brokerPill(broker),
                          ],
                        ),
                        Text(
                          broker.url,
                          style: textTheme.bodySmall?.copyWith(
                            color: beettyCardMuted,
                          ),
                        ),
                      ],
                    ),
                  ),
                  TextButton(
                    key: Key('broker-edit-${broker.id}'),
                    onPressed: () => onEdit(broker),
                    child: const Text('Edit'),
                  ),
                  TextButton(
                    key: Key('broker-delete-${broker.id}'),
                    onPressed: () => onDelete(broker),
                    child: const Text('Delete'),
                  ),
                ],
              ),
            ),
        ],
      ),
    );
  }

  /// The broker's own connection state; a broker without topics is idle.
  Widget _brokerPill(BrokerConfig broker) {
    if (state.config.topicsFor(broker.id).isEmpty) {
      return const StatusPill(text: 'No topics', color: beettyMuted);
    }
    final connection = state.connectionFor(broker.id);
    return StatusPill(
      text: connectionLabel(connection),
      color: connectionColor(connection),
    );
  }
}

class _TopicsCard extends StatelessWidget {
  const _TopicsCard({
    required this.topics,
    required this.brokers,
    required this.onAdd,
    required this.onEdit,
    required this.onDelete,
  });

  final List<TopicConfig> topics;
  final List<BrokerConfig> brokers;
  final VoidCallback onAdd;
  final ValueChanged<TopicConfig> onEdit;
  final ValueChanged<TopicConfig> onDelete;

  String _brokerName(TopicConfig topic) {
    for (final broker in brokers) {
      if (broker.id == topic.broker) return broker.displayName;
    }
    return topic.broker;
  }

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      padding: 16,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(child: SectionLabel('Topics (${topics.length})')),
              FilledButton(onPressed: onAdd, child: const Text('Add topic')),
            ],
          ),
          const SizedBox(height: 8),
          if (topics.isEmpty)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 12),
              child: Text(
                'No topics yet.',
                style: Theme.of(context).textTheme.bodyMedium
                    ?.copyWith(color: beettyCardMuted),
              ),
            ),
          for (final topic in topics)
            Padding(
              padding: const EdgeInsets.only(top: 10),
              child: Row(
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          topic.displayName,
                          style: Theme.of(context).textTheme.bodyMedium
                              ?.copyWith(fontWeight: FontWeight.bold),
                        ),
                        Text(
                          topic.filter,
                          style: Theme.of(context).textTheme.bodySmall
                              ?.copyWith(color: beettyCardMuted),
                        ),
                        Text(
                          'QoS ${topic.qos}'
                          ' · Notify ${topic.notify ? 'on' : 'off'}'
                          ' · Send ${topic.publishEnabled ? 'on' : 'off'}'
                          '${brokers.length > 1 ? ' · Broker ${_brokerName(topic)}' : ''}',
                          style: Theme.of(context).textTheme.labelSmall
                              ?.copyWith(color: beettyCardMuted),
                        ),
                      ],
                    ),
                  ),
                  TextButton(
                    onPressed: () => onEdit(topic),
                    child: const Text('Edit'),
                  ),
                  TextButton(
                    onPressed: () => onDelete(topic),
                    child: const Text('Delete'),
                  ),
                ],
              ),
            ),
        ],
      ),
    );
  }
}
