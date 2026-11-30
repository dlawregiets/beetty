import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:share_plus/share_plus.dart';

import '../core/beetty_envelope.dart';
import '../core/formatting.dart';
import '../core/markdown_text.dart';
import '../core/models.dart';
import '../core/topic_matcher.dart';
import '../theme/beetty_theme.dart';
import 'message_body.dart';
import 'widgets.dart';

/// The feed shows the list and the detail side by side from this width.
const feedTwoPaneMinWidth = 700.0;

class FeedScreen extends StatefulWidget {
  const FeedScreen({
    super.key,
    required this.state,
    required this.selectedId,
    required this.appVersion,
    required this.onSelect,
    required this.onDismiss,
    required this.onDismissAll,
    required this.onBackFromDetail,
    required this.onSend,
    required this.onSettings,
    required this.onAddTopic,
  });

  final BeettyState state;
  final String? selectedId;
  final String appVersion;
  final ValueChanged<String> onSelect;
  final ValueChanged<String> onDismiss;
  final VoidCallback onDismissAll;
  final VoidCallback onBackFromDetail;
  final VoidCallback onSend;
  final VoidCallback onSettings;
  final VoidCallback onAddTopic;

  @override
  State<FeedScreen> createState() => _FeedScreenState();
}

class _FeedScreenState extends State<FeedScreen> {
  final _search = TextEditingController();
  String? _topicFilter;

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  List<StoredMessage> get _visible {
    final query = _search.text.trim().toLowerCase();
    final filter = _topicFilter;
    return widget.state.messages
        .where((message) {
          if (filter != null && !TopicMatcher.matches(filter, message.topic)) {
            return false;
          }
          if (query.isEmpty) return true;
          return message.title.toLowerCase().contains(query) ||
              message.body.toLowerCase().contains(query) ||
              message.topic.toLowerCase().contains(query) ||
              message.topicLabel.toLowerCase().contains(query);
        })
        .toList(growable: false);
  }

  void _clearFilters() {
    FocusScope.of(context).unfocus();
    setState(() {
      _search.clear();
      _topicFilter = null;
    });
  }

  @override
  Widget build(BuildContext context) {
    final state = widget.state;
    final wide = MediaQuery.sizeOf(context).width >= feedTwoPaneMinWidth;
    final topicCount = state.config.topics.length;
    final messageCount = state.messages.length;
    return Scaffold(
      appBar: AppBar(
        toolbarHeight: appBarHeight(context, 56),
        titleSpacing: 12,
        title: Row(
          children: [
            const BeettyLogo(size: 30),
            if (MediaQuery.sizeOf(context).width >= 380) ...[
              const SizedBox(width: 8),
              const BeettyWordmark(),
            ],
            // Phones keep the room for the connection state; the version is
            // also in Settings.
            if (MediaQuery.sizeOf(context).width >= 480) ...[
              const SizedBox(width: 8),
              BeettyNugget(text: 'v${widget.appVersion}', color: beettyViolet),
            ],
            const SizedBox(width: 12),
            Text(
              '●',
              style: TextStyle(color: connectionColor(state.connection)),
            ),
            const SizedBox(width: 6),
            Flexible(
              child: Text.rich(
                TextSpan(
                  children: [
                    TextSpan(
                      text: connectionSummaryLabel(
                        state.connection,
                        state.brokerConnections,
                      ),
                      style: const TextStyle(fontWeight: FontWeight.bold),
                    ),
                    if (wide)
                      TextSpan(
                        text:
                            ' · $topicCount '
                            '${topicCount == 1 ? 'topic' : 'topics'}'
                            ' · $messageCount '
                            '${messageCount == 1 ? 'message' : 'messages'}',
                        style: const TextStyle(
                          color: beettyMuted,
                          fontWeight: FontWeight.normal,
                        ),
                      ),
                  ],
                ),
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(context).textTheme.bodyMedium,
              ),
            ),
          ],
        ),
        actions: [
          if (state.messages.isNotEmpty)
            IconButton(
              onPressed: () => _confirmDismissAll(context),
              icon: const Icon(Icons.clear_all),
              tooltip: 'Dismiss all messages',
            ),
          IconButton(
            onPressed: widget.onSend,
            icon: const Icon(Icons.send_outlined),
            tooltip: 'Send a message',
          ),
          IconButton(
            onPressed: widget.onSettings,
            icon: const Icon(Icons.settings_outlined),
            tooltip: 'Settings',
          ),
          const SizedBox(width: 4),
        ],
        bottom: const BeettyHeaderRule(),
      ),
      body: Column(
        children: [
          if (state.error != null) ErrorBanner(message: state.error!),
          if (state.messages.isNotEmpty)
            if (MediaQuery.sizeOf(context).width >= feedTwoPaneMinWidth ||
                widget.selectedId == null)
              _buildFilters(),
          Expanded(child: _buildBody(context)),
        ],
      ),
    );
  }

  Widget _buildFilters() {
    final topics = widget.state.config.topics;
    return Padding(
      padding: const EdgeInsets.fromLTRB(12, 10, 12, 4),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          TextField(
            controller: _search,
            textInputAction: TextInputAction.search,
            onChanged: (_) => setState(() {}),
            decoration: InputDecoration(
              hintText: 'Filter messages',
              isDense: true,
              prefixIcon: const Icon(Icons.search, size: 18),
              suffixIcon: _search.text.isEmpty
                  ? null
                  : IconButton(
                      onPressed: _clearFilters,
                      icon: const Icon(Icons.close, size: 18),
                      tooltip: 'Clear filter',
                    ),
            ),
          ),
          if (topics.length > 1) ...[
            const SizedBox(height: 8),
            Wrap(
              spacing: 6,
              runSpacing: 6,
              children: [
                BeettyChip(
                  label: 'All',
                  selected: _topicFilter == null,
                  onSelected: (_) => setState(() => _topicFilter = null),
                ),
                for (final topic in topics)
                  BeettyChip(
                    label: topic.displayName,
                    selected: _topicFilter == topic.filter,
                    onSelected: (_) =>
                        setState(() => _topicFilter = topic.filter),
                  ),
              ],
            ),
          ],
        ],
      ),
    );
  }

  Future<void> _confirmDismissAll(BuildContext context) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Dismiss all messages?'),
        content: Text(
          '${widget.state.messages.length} '
          '${widget.state.messages.length == 1 ? 'message' : 'messages'} '
          'will be hidden from the feed.',
        ),
        actions: [
          OutlinedButton(
            onPressed: () => Navigator.of(context).pop(false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: () => Navigator.of(context).pop(true),
            child: const Text('Dismiss all'),
          ),
        ],
      ),
    );
    if (confirmed == true) widget.onDismissAll();
  }

  Widget _buildBody(BuildContext context) {
    final state = widget.state;
    if (state.config.topics.isEmpty) {
      return EmptyState(
        title: 'No topics configured',
        body: 'Add a topic in Settings to start listening to your broker.',
        button: 'Add topic',
        onPressed: widget.onAddTopic,
      );
    }
    if (state.messages.isEmpty) {
      return EmptyState(
        title: 'Listening for messages',
        body: connectionSummaryLabel(state.connection, state.brokerConnections),
      );
    }

    final visible = _visible;
    if (visible.isEmpty) {
      return EmptyState(
        title: 'No matching messages',
        body: 'Nothing matches the current filter.',
        button: 'Clear filters',
        onPressed: _clearFilters,
      );
    }

    return LayoutBuilder(
      builder: (context, constraints) {
        // Two panes need width *and* enough height; a landscape phone has the
        // width but not the room.
        final wide =
            constraints.maxWidth >= feedTwoPaneMinWidth &&
            constraints.maxHeight >= 500;
        final selected = visible
            .where(
              (m) =>
                  m.id ==
                  (widget.selectedId ?? (wide ? visible.first.id : null)),
            )
            .firstOrNull;
        if (wide) {
          return Row(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              SizedBox(
                width: 430,
                child: FeedPane(
                  messages: visible,
                  selectedId: selected?.id,
                  onSelect: widget.onSelect,
                  onDismiss: widget.onDismiss,
                ),
              ),
              const VerticalDivider(width: 1, color: beettySubtle),
              Expanded(
                child: MessageDetail(
                  message: selected,
                  ownClientId: state.config.clientId,
                  showRawPayload: _showRawPayloadFor(
                    state.config.topics,
                    selected?.topic,
                  ),
                  onBack: null,
                  onDismiss: widget.onDismiss,
                ),
              ),
            ],
          );
        }
        if (selected != null) {
          return MessageDetail(
            message: selected,
            ownClientId: state.config.clientId,
            showRawPayload: _showRawPayloadFor(
              state.config.topics,
              selected.topic,
            ),
            onBack: widget.onBackFromDetail,
            onDismiss: widget.onDismiss,
          );
        }
        return FeedPane(
          messages: visible,
          selectedId: widget.selectedId,
          onSelect: widget.onSelect,
          onDismiss: widget.onDismiss,
        );
      },
    );
  }
}

class FeedPane extends StatefulWidget {
  const FeedPane({
    super.key,
    required this.messages,
    required this.selectedId,
    required this.onSelect,
    required this.onDismiss,
  });

  final List<StoredMessage> messages;
  final String? selectedId;
  final ValueChanged<String> onSelect;
  final ValueChanged<String> onDismiss;

  @override
  State<FeedPane> createState() => _FeedPaneState();
}

class _FeedPaneState extends State<FeedPane> {
  final _hidden = <String>{};

  @override
  void didUpdateWidget(covariant FeedPane oldWidget) {
    super.didUpdateWidget(oldWidget);
    // Hiding is only until the engine's next list arrives: that list is the
    // truth after a dismiss, and after an undo that restored the message.
    if (!identical(oldWidget.messages, widget.messages)) _hidden.clear();
  }

  void _dismiss(String id) {
    setState(() => _hidden.add(id));
    widget.onDismiss(id);
  }

  @override
  Widget build(BuildContext context) {
    final visible = widget.messages
        .where((message) => !_hidden.contains(message.id))
        .toList(growable: false);
    // Insert a heading whenever the day changes so old messages are not
    // indistinguishable from new ones (the card only shows HH:MM).
    final entries = <_FeedEntry>[];
    String? lastDay;
    for (final message in visible) {
      final day = formatDayLabel(message.receivedAt);
      if (day != lastDay) {
        entries.add(_FeedEntry.header(day));
        lastDay = day;
      }
      entries.add(_FeedEntry.message(message));
    }
    return ListView.builder(
      padding: EdgeInsets.fromLTRB(
        12,
        8,
        12,
        12 + MediaQuery.viewPaddingOf(context).bottom,
      ),
      itemCount: entries.length,
      itemBuilder: (context, index) {
        final entry = entries[index];
        final day = entry.label;
        if (day != null) return _DayHeader(label: day);
        final message = entry.message!;
        return Padding(
          padding: const EdgeInsets.only(bottom: 6),
          child: Dismissible(
            key: ValueKey(message.id),
            direction: DismissDirection.horizontal,
            background: const _SwipeBackground(alignment: Alignment.centerLeft),
            secondaryBackground: const _SwipeBackground(
              alignment: Alignment.centerRight,
            ),
            onDismissed: (_) => _dismiss(message.id),
            child: MessageCard(
              message: message,
              selected: message.id == widget.selectedId,
              onTap: () => widget.onSelect(message.id),
              onDismiss: () => _dismiss(message.id),
            ),
          ),
        );
      },
    );
  }
}

class _FeedEntry {
  const _FeedEntry.header(this.label) : message = null;
  const _FeedEntry.message(this.message) : label = null;

  final String? label;
  final StoredMessage? message;
}

/// A day heading: pink bold label and a subtle rule, as in the TUI.
class _DayHeader extends StatelessWidget {
  const _DayHeader({required this.label});

  final String label;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(top: 6, bottom: 6),
      child: Semantics(
        header: true,
        child: Row(
          children: [
            Text(
              label.toUpperCase(),
              style: Theme.of(context).textTheme.bodyMedium
                  ?.copyWith(color: beettyPink, fontWeight: FontWeight.bold),
            ),
            const SizedBox(width: 10),
            Expanded(child: Container(height: 1, color: beettySubtle)),
          ],
        ),
      ),
    );
  }
}

class _SwipeBackground extends StatelessWidget {
  const _SwipeBackground({required this.alignment});

  final Alignment alignment;

  @override
  Widget build(BuildContext context) {
    return Container(
      color: beettyCode,
      alignment: alignment,
      padding: const EdgeInsets.symmetric(horizontal: 18),
      child: Text(
        'DISMISS',
        style: Theme.of(context).textTheme.labelLarge
            ?.copyWith(color: beettyError),
      ),
    );
  }
}

/// A row's title and preview. A message whose title is only the topic-name
/// fallback promotes its body to the title, as the TUI does.
(String, String) rowText(StoredMessage message) {
  final preview = markdownToPlainText(message.body)
      .replaceAll(RegExp(r'\s+'), ' ')
      .trim();
  if (_untitled(message) && preview.isNotEmpty) return (preview, '');
  return (message.title, preview);
}

/// Whether the title is only the topic-name fallback.
bool _untitled(StoredMessage message) =>
    message.title.isEmpty || message.title == message.topicLabel;

/// A two-line feed row, as in the TUI: the bold title and the time, then the
/// topic in its colour and a muted preview. The selected row is a purple
/// card with a pink bar on its left.
class MessageCard extends StatelessWidget {
  const MessageCard({
    super.key,
    required this.message,
    required this.selected,
    required this.onTap,
    required this.onDismiss,
  });

  final StoredMessage message;
  final bool selected;
  final VoidCallback onTap;
  final VoidCallback onDismiss;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;
    final (title, preview) = rowText(message);
    final titleColor = selected ? beettyCardText : beettyText;
    final mutedColor = selected ? beettyCardMuted : beettyMuted;
    final labelColor = selected ? beettyCardFocus : topicColor(message.topic);
    return Material(
      color: selected ? beettyCard : Colors.transparent,
      child: InkWell(
        onTap: onTap,
        child: Container(
          decoration: BoxDecoration(
            border: Border(
              left: BorderSide(
                color: selected ? beettyPink : Colors.transparent,
                width: 4,
              ),
            ),
          ),
          padding: const EdgeInsets.fromLTRB(12, 6, 0, 6),
          child: Row(
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Expanded(
                          child: Text(
                            title,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: textTheme.bodyMedium?.copyWith(
                              color: titleColor,
                              fontWeight: FontWeight.bold,
                            ),
                          ),
                        ),
                        const SizedBox(width: 8),
                        Text(
                          formatTime(message.receivedAt),
                          style: textTheme.bodyMedium?.copyWith(
                            color: mutedColor,
                          ),
                        ),
                      ],
                    ),
                    const SizedBox(height: 2),
                    Text.rich(
                      TextSpan(
                        children: [
                          TextSpan(
                            text: '● ${message.topicLabel}',
                            style: TextStyle(color: labelColor),
                          ),
                          if (preview.isNotEmpty)
                            TextSpan(
                              text: ' · $preview',
                              style: TextStyle(color: mutedColor),
                            ),
                        ],
                      ),
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: textTheme.bodyMedium,
                    ),
                  ],
                ),
              ),
              IconButton(
                onPressed: onDismiss,
                icon: const Icon(Icons.close, size: 18),
                color: mutedColor,
                tooltip: 'Dismiss',
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class MessageDetail extends StatelessWidget {
  const MessageDetail({
    super.key,
    required this.message,
    required this.showRawPayload,
    required this.onBack,
    required this.onDismiss,
    this.ownClientId,
  });

  final StoredMessage? message;
  final bool showRawPayload;
  final VoidCallback? onBack;
  final ValueChanged<String> onDismiss;

  /// This device's client ID, to mark its own messages with "· you".
  final String? ownClientId;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;
    if (message == null) {
      return Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(
              'Select a message',
              style: textTheme.bodyMedium?.copyWith(
                fontWeight: FontWeight.bold,
              ),
            ),
            const SizedBox(height: 6),
            Text(
              'Tap a message to read it',
              style: textTheme.bodyMedium?.copyWith(color: beettyMuted),
            ),
          ],
        ),
      );
    }
    final value = message!;
    final accent = topicColor(value.topic);
    final display = truncateBodyForDisplay(value.body);
    final link = extractUrl(value.rawPayload) ?? extractUrl(value.body);
    final own = _isOwn(value);
    return SingleChildScrollView(
      padding: const EdgeInsets.fromLTRB(20, 12, 20, 24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (onBack != null) ...[
            TextButton.icon(
              onPressed: onBack,
              icon: const Icon(Icons.arrow_back, size: 18),
              label: const Text('Back'),
            ),
            const SizedBox(height: 4),
          ],
          Text.rich(
            TextSpan(
              children: [
                TextSpan(
                  text: '● ${value.topicLabel}',
                  style: TextStyle(color: accent),
                ),
                if (own)
                  const TextSpan(
                    text: '  · you',
                    style: TextStyle(color: beettyMuted),
                  ),
              ],
            ),
            style: textTheme.bodyMedium,
          ),
          Text(
            formatFullTime(value.receivedAt),
            style: textTheme.bodyMedium?.copyWith(color: beettyMuted),
          ),
          const SizedBox(height: 12),
          // Wraps instead of overflowing when the system font scale is large.
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              _DetailAction(
                label: 'SHARE',
                onPressed: () => _share(context, value),
              ),
              _DetailAction(
                label: 'COPY',
                onPressed: () => _copyBody(context, value),
              ),
              _DetailAction(
                label: 'DISMISS',
                onPressed: () => onDismiss(value.id),
              ),
            ],
          ),
          const SizedBox(height: 18),
          if (!_untitled(value)) ...[
            Text(value.title, style: textTheme.titleLarge),
            const SizedBox(height: 12),
          ],
          MessageBody(text: display.text, style: textTheme.bodyLarge),
          if (display.truncated) ...[
            const SizedBox(height: 8),
            Text(
              'Body truncated to the first 100 KB',
              style: textTheme.bodySmall?.copyWith(color: beettyMuted),
            ),
          ],
          if (link != null) ...[
            const SizedBox(height: 20),
            LinkPreview(url: link),
          ],
          if (showRawPayload) ...[
            const SizedBox(height: 20),
            _RawPayloadSection(
              key: ValueKey(value.id),
              rawPayload: value.rawPayload,
            ),
          ],
          // The full topic path, unless the topic name already says it.
          if (value.topic != value.topicLabel) ...[
            const SizedBox(height: 20),
            Container(height: 1, color: beettySubtle),
            const SizedBox(height: 10),
            MetaCell(label: 'TOPIC', value: value.topic),
          ],
        ],
      ),
    );
  }

  bool _isOwn(StoredMessage message) {
    final own = ownClientId;
    if (own == null || own.isEmpty) return false;
    try {
      return BeettyEnvelope.tryParse(jsonDecode(message.rawPayload))?.clientId ==
          own;
    } on FormatException {
      return false;
    }
  }

  /// Copies the full stored body, not the truncated display text.
  Future<void> _copyBody(BuildContext context, StoredMessage message) async {
    await Clipboard.setData(ClipboardData(text: message.body));
    if (!context.mounted) return;
    ScaffoldMessenger.of(context)
      ..hideCurrentSnackBar()
      ..showSnackBar(
        const SnackBar(
          content: Text('Message body copied'),
          duration: Duration(seconds: 2),
        ),
      );
  }

  /// Hands the message to the platform share sheet.
  Future<void> _share(BuildContext context, StoredMessage message) async {
    try {
      await SharePlus.instance.share(
        ShareParams(text: message.body, subject: message.title),
      );
    } catch (error) {
      if (!context.mounted) return;
      ScaffoldMessenger.of(context)
        ..hideCurrentSnackBar()
        ..showSnackBar(SnackBar(content: Text('Could not share: $error')));
    }
  }
}

/// A detail-page action as a grey chip button, with a tooltip for screen
/// readers and long-press.
class _DetailAction extends StatelessWidget {
  const _DetailAction({required this.label, required this.onPressed});

  final String label;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    return Tooltip(
      message: label.toLowerCase(),
      child: OutlinedButton(
        onPressed: onPressed,
        style: OutlinedButton.styleFrom(
          padding: const EdgeInsets.symmetric(horizontal: 14),
        ),
        child: Text(label),
      ),
    );
  }
}

/// The raw payload, shown only when the topic opts in, and collapsed until
/// the user taps it open. Keyed by message id so switching messages starts
/// collapsed again.
class _RawPayloadSection extends StatefulWidget {
  const _RawPayloadSection({super.key, required this.rawPayload});

  final String rawPayload;

  @override
  State<_RawPayloadSection> createState() => _RawPayloadSectionState();
}

class _RawPayloadSectionState extends State<_RawPayloadSection> {
  var _expanded = false;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const SectionLabel('RAW PAYLOAD'),
        const SizedBox(height: 6),
        InkWell(
          onTap: () => setState(() => _expanded = !_expanded),
          child: Container(
            width: double.infinity,
            constraints: const BoxConstraints(minHeight: 48),
            padding: const EdgeInsets.fromLTRB(12, 8, 8, 8),
            decoration: const BoxDecoration(
              border: Border(left: BorderSide(color: beettyBorder, width: 2)),
            ),
            child: _expanded
                ? Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      SelectableText(
                        widget.rawPayload,
                        style: textTheme.bodySmall?.copyWith(color: beettyMuted),
                      ),
                      const SizedBox(height: 6),
                      Align(
                        alignment: Alignment.centerRight,
                        child: TextButton(
                          onPressed: () async {
                            await Clipboard.setData(
                              ClipboardData(text: widget.rawPayload),
                            );
                            if (!context.mounted) return;
                            ScaffoldMessenger.of(context)
                              ..hideCurrentSnackBar()
                              ..showSnackBar(
                                const SnackBar(
                                  content: Text('Raw payload copied'),
                                  duration: Duration(seconds: 2),
                                ),
                              );
                          },
                          child: const Text('COPY'),
                        ),
                      ),
                    ],
                  )
                : Row(
                    children: [
                      Expanded(
                        child: Text(
                          'Show raw payload',
                          style: textTheme.bodyMedium?.copyWith(
                            color: beettyMuted,
                          ),
                        ),
                      ),
                      const Icon(Icons.expand_more, size: 18, color: beettyMuted),
                    ],
                  ),
          ),
        ),
      ],
    );
  }
}

/// Whether the topic owning [messageTopic] opts into showing the raw payload,
/// using the same best-filter match as the engine.
bool _showRawPayloadFor(List<TopicConfig> topics, String? messageTopic) {
  if (messageTopic == null) return false;
  final best = TopicMatcher.bestMatch(
    topics.map((t) => t.filter).toList(growable: false),
    messageTopic,
  );
  if (best == null) return false;
  for (final candidate in topics) {
    if (candidate.filter == best) return candidate.showRawPayload;
  }
  return false;
}

Color connectionColor(BeettyConnectionState state) {
  return switch (state) {
    BeettyConnected() => beettySpecial,
    BeettyConnecting() || BeettyReconnecting() => beettyYellow,
    BeettyFailed() => beettyError,
    BeettyDisconnected() || BeettyPaused() => beettyMuted,
  };
}

extension _FirstOrNull<T> on Iterable<T> {
  T? get firstOrNull => isEmpty ? null : first;
}
