import 'package:flutter/material.dart';

import '../core/formatting.dart';
import '../core/models.dart';
import '../engine/beetty_engine.dart';
import '../theme/beetty_theme.dart';
import 'widgets.dart';

class SendMessageScreen extends StatefulWidget {
  const SendMessageScreen({
    super.key,
    required this.state,
    required this.engine,
    required this.prefill,
    required this.onBack,
    required this.onSent,
  });

  final BeettyState state;
  final BeettyEngine engine;
  final String? prefill;
  final VoidCallback onBack;
  final VoidCallback onSent;

  @override
  State<SendMessageScreen> createState() => _SendMessageScreenState();
}

class _SendMessageScreenState extends State<SendMessageScreen> {
  late TopicConfig? _topic;
  late final TextEditingController _message;
  var _sending = false;
  String? _error;

  List<TopicConfig> get _publishable =>
      widget.state.config.topics.where((t) => t.publishEnabled).toList();

  @override
  void initState() {
    super.initState();
    _topic = _publishable.isNotEmpty ? _publishable.first : null;
    _message = TextEditingController(text: widget.prefill ?? '');
  }

  @override
  void dispose() {
    _message.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    final topic = _topic;
    if (topic == null) return;
    setState(() {
      _sending = true;
      _error = null;
    });
    final error = await widget.engine.sendMessage(topic.id, _message.text);
    if (!mounted) return;
    setState(() {
      _sending = false;
      _error = error;
    });
    if (error == null) widget.onSent();
  }

  @override
  Widget build(BuildContext context) {
    // Sending goes through the selected topic's broker, so its state counts.
    final topicConnection = _topic == null
        ? widget.state.connection
        : widget.state.connectionFor(_topic!.broker);
    final connected = topicConnection is BeettyConnected;
    final textTheme = Theme.of(context).textTheme;
    return Scaffold(
      appBar: beettySubAppBar(
        context,
        title: 'Send message',
        onBack: widget.onBack,
      ),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          if (_publishable.isEmpty)
            SectionCard(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    'Sending is not enabled',
                    style: textTheme.titleMedium?.copyWith(
                      fontWeight: FontWeight.bold,
                    ),
                  ),
                  const SizedBox(height: 6),
                  Text(
                    'Enable “Allow sending from this device” on a topic in '
                    'Settings → Topics.',
                    style: textTheme.bodyMedium?.copyWith(color: beettyCardMuted),
                  ),
                ],
              ),
            )
          else
            SectionCard(
              padding: 20,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    'Send to the broker',
                    style: textTheme.titleMedium?.copyWith(
                      fontWeight: FontWeight.bold,
                    ),
                  ),
                  const SizedBox(height: 6),
                  Text(
                    'Your text is wrapped in a Beetty envelope carrying this '
                    'device’s client ID. It appears on every device subscribed '
                    'to the topic, including this one, but this device will '
                    'not notify for its own message.',
                    style: textTheme.bodySmall?.copyWith(color: beettyCardMuted),
                  ),
                  const SizedBox(height: 6),
                  Text(
                    'Connection: ${connectionLabel(topicConnection)}',
                    style: textTheme.bodySmall?.copyWith(
                      color: connected ? beettyCardKey : beettyCardMuted,
                    ),
                  ),
                  const SizedBox(height: 18),
                  const SectionLabel('Topic'),
                  const SizedBox(height: 6),
                  Wrap(
                    spacing: 8,
                    runSpacing: 4,
                    children: [
                      for (final topic in _publishable)
                        BeettyChip(
                          label: topic.displayName,
                          selected: topic.id == _topic?.id,
                          onSelected: (_) => setState(() => _topic = topic),
                        ),
                    ],
                  ),
                  const SizedBox(height: 4),
                  Text(
                    'Publishes to: ${_topic?.effectivePublishTopic ?? ''}'
                    ' · QoS ${_topic?.qos ?? 0}',
                    style: textTheme.bodySmall?.copyWith(color: beettyCardMuted),
                  ),
                  const SizedBox(height: 18),
                  const SectionLabel('Message'),
                  const SizedBox(height: 6),
                  TextField(
                    controller: _message,
                    minLines: 4,
                    maxLines: 8,
                    scrollPadding: const EdgeInsets.only(bottom: 140),
                    decoration: const InputDecoration(
                      hintText: 'Type a message',
                    ),
                  ),
                  if (_error != null) ...[
                    const SizedBox(height: 10),
                    Text(
                      _error!,
                      style: textTheme.bodySmall?.copyWith(
                        color: beettyCardError,
                        fontWeight: FontWeight.bold,
                      ),
                    ),
                  ],
                ],
              ),
            ),
          const SizedBox(height: 40),
        ],
      ),
      // Kept outside the scroll view so the keyboard cannot hide it.
      bottomNavigationBar: Padding(
        padding: const EdgeInsets.fromLTRB(16, 8, 16, 12),
        child: Row(
          children: [
            FilledButton(
              onPressed: _sending || !connected || _topic == null
                  ? null
                  : _send,
              child: const Text('Send'),
            ),
            const SizedBox(width: 12),
            OutlinedButton(
              onPressed: widget.onBack,
              child: const Text('Cancel'),
            ),
          ],
        ),
      ),
    );
  }
}
