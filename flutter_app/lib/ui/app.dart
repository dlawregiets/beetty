import 'dart:async';

import 'package:flutter/material.dart';

import '../core/config_bundle.dart';
import '../core/formatting.dart';
import '../core/models.dart';
import '../engine/beetty_engine.dart';
import 'system_ui.dart';
import '../theme/beetty_theme.dart';
import 'feed_screen.dart';
import 'send_screen.dart';
import 'settings_screen.dart';
import 'topic_editor_screen.dart';
import 'widgets.dart';

class BeettyApp extends StatefulWidget {
  const BeettyApp({
    super.key,
    required this.engine,
    required this.configBundle,
    required this.openedMessage,
    required this.sharedText,
    required this.onPlaySound,
    required this.appVersion,
    required this.appBuildNumber,
  });

  final BeettyEngine engine;
  final ConfigBundleCodec configBundle;
  final ValueNotifier<String?> openedMessage;
  final ValueNotifier<String?> sharedText;
  final ValueChanged<MessageSound> onPlaySound;
  final String appVersion;
  final String appBuildNumber;

  @override
  State<BeettyApp> createState() => _BeettyAppState();
}

class _BeettyAppState extends State<BeettyApp> with WidgetsBindingObserver {
  late BeettyState _state = widget.engine.state;
  StreamSubscription<BeettyState>? _subscription;
  final _messengerKey = GlobalKey<ScaffoldMessengerState>();
  var _screen = 'feed';
  String? _selectedId;
  String? _editingTopicId;
  String? _sendPrefill;

  /// Bumped for every share, so a share that arrives while the send screen
  /// is open rebuilds it with the new text.
  var _shareCount = 0;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    // A boot start launches straight into the background.
    final lifecycle = WidgetsBinding.instance.lifecycleState;
    if (lifecycle != null) _reportForeground(lifecycle);
    widget.openedMessage.addListener(_handleOpenedMessage);
    widget.sharedText.addListener(_handleSharedText);
    final initial = widget.openedMessage.value;
    if (initial != null) {
      _selectedId = initial;
      widget.openedMessage.value = null;
    }
    final initialShared = widget.sharedText.value;
    if (initialShared != null) {
      _sendPrefill = initialShared;
      _screen = 'send';
      widget.sharedText.value = null;
    }
    _subscription = widget.engine.stateStream.listen((state) {
      if (!mounted) return;
      setState(() {
        _state = state;
        if (_selectedId != null &&
            !state.messages.any((message) => message.id == _selectedId)) {
          _selectedId = null;
        }
      });
    });
  }

  void _handleSharedText() {
    final text = widget.sharedText.value;
    if (text == null) return;
    widget.sharedText.value = null;
    if (!mounted) return;
    setState(() {
      _sendPrefill = text;
      _shareCount++;
      _screen = 'send';
    });
  }

  void _handleOpenedMessage() {
    final id = widget.openedMessage.value;
    if (id == null) return;
    widget.openedMessage.value = null;
    if (!mounted) return;
    setState(() {
      _screen = 'feed';
      _selectedId = id;
    });
  }

  /// Visible (or about to be) counts as foreground; `inactive` is a
  /// transient state that keeps the last answer.
  void _reportForeground(AppLifecycleState state) {
    switch (state) {
      case AppLifecycleState.resumed:
        // The engine may have started without an activity to apply this.
        applySystemUiStyle();
        widget.engine.setForeground(true);
      case AppLifecycleState.hidden ||
          AppLifecycleState.paused ||
          AppLifecycleState.detached:
        widget.engine.setForeground(false);
      case AppLifecycleState.inactive:
        break;
    }
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) {
      widget.engine.refresh();
    }
    _reportForeground(state);
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    widget.openedMessage.removeListener(_handleOpenedMessage);
    widget.sharedText.removeListener(_handleSharedText);
    _subscription?.cancel();
    widget.engine.dispose();
    super.dispose();
  }

  void _handleBack() {
    switch (_screen) {
      case 'editor':
        setState(() => _screen = 'settings');
      case 'send':
        setState(() {
          _sendPrefill = null;
          _screen = 'feed';
        });
      case 'settings':
        setState(() => _screen = 'feed');
      default:
        if (_selectedId != null) setState(() => _selectedId = null);
    }
  }

  void _openSettings() => setState(() => _screen = 'settings');

  /// Shows the dismissal confirmation with an Undo action.
  void _showUndo(String message, Future<void> Function() undo) {
    final messenger = _messengerKey.currentState;
    if (messenger == null) return;
    messenger
      ..hideCurrentSnackBar()
      ..showSnackBar(undoSnackBar(message: message, onUndo: () => undo()));
  }

  void _openSend() => setState(() {
    _sendPrefill = null;
    _screen = 'send';
  });

  void _openEditor({String? topicId}) => setState(() {
    _editingTopicId = topicId;
    _screen = 'editor';
  });

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'Beetty',
      debugShowCheckedModeBanner: false,
      theme: buildBeettyTheme(),
      scaffoldMessengerKey: _messengerKey,
      home: PopScope(
        canPop: _screen == 'feed' && _selectedId == null,
        onPopInvokedWithResult: (didPop, _) {
          if (!didPop) _handleBack();
        },
        child: ColoredBox(
          color: beettyBackground,
          child: SafeArea(
            top: false,
            child: Builder(
              builder: (context) => Column(
                children: [
                  Expanded(child: _buildScreen()),
                  // The status bar steps aside while the keyboard is up, so
                  // it never takes room from the field being edited.
                  if (MediaQuery.viewInsetsOf(context).bottom == 0)
                    _buildStatusBar(context),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }

  /// The footer, like the TUI's: the screen name, then what is useful to know
  /// on it, the clock and the message count.
  Widget _buildStatusBar(BuildContext context) {
    final config = _state.config;
    final topics = config.topics.length;
    final messages = _state.messages.length;
    final counts =
        '$topics ${topics == 1 ? 'topic' : 'topics'} · '
        '$messages ${messages == 1 ? 'message' : 'messages'}';
    final (mode, info) = switch (_screen) {
      'settings' => ('SETTINGS', brokerStatusText(config)),
      'editor' => ('TOPIC', _editorStatus()),
      'send' => (
        'SEND',
        connectionSummaryLabel(_state.connection, _state.brokerConnections),
      ),
      _ => _feedStatus(context, counts),
    };
    return BeettyStatusBar(mode: mode, info: info, count: messages);
  }

  String _editorStatus() {
    for (final topic in _state.config.topics) {
      if (topic.id == _editingTopicId) return 'Editing ${topic.displayName}';
    }
    return 'New topic';
  }

  (String, String) _feedStatus(BuildContext context, String counts) {
    final selectedId = _selectedId;
    final narrow = MediaQuery.sizeOf(context).width < feedTwoPaneMinWidth;
    if (selectedId == null || !narrow) return ('FEED', counts);
    for (final message in _state.messages) {
      if (message.id == selectedId) return ('DETAIL', message.topic);
    }
    return ('FEED', counts);
  }

  Widget _buildScreen() {
    switch (_screen) {
      case 'settings':
        return SettingsScreen(
          state: _state,
          engine: widget.engine,
          configBundle: widget.configBundle,
          onPlaySound: widget.onPlaySound,
          appVersion: widget.appVersion,
          appBuildNumber: widget.appBuildNumber,
          onBack: () => setState(() => _screen = 'feed'),
          onAddTopic: () => _openEditor(),
          onEditTopic: (topic) => _openEditor(topicId: topic.id),
        );
      case 'editor':
        TopicConfig? topic;
        for (final candidate in _state.config.topics) {
          if (candidate.id == _editingTopicId) {
            topic = candidate;
            break;
          }
        }
        return TopicEditorScreen(
          config: _state.config,
          topic: topic,
          engine: widget.engine,
          onBack: () => setState(() => _screen = 'settings'),
          onSaved: () => setState(() => _screen = 'settings'),
        );
      case 'send':
        return SendMessageScreen(
          key: ValueKey(_shareCount),
          state: _state,
          engine: widget.engine,
          prefill: _sendPrefill,
          onBack: () => setState(() {
            _sendPrefill = null;
            _screen = 'feed';
          }),
          onSent: () => setState(() {
            _sendPrefill = null;
            _screen = 'feed';
          }),
        );
      default:
        return FeedScreen(
          state: _state,
          selectedId: _selectedId,
          appVersion: widget.appVersion,
          onSelect: (id) => setState(() => _selectedId = id),
          onDismiss: (id) {
            widget.engine.dismiss(id);
            if (_selectedId == id) setState(() => _selectedId = null);
            _showUndo(
              'Message dismissed',
              () => widget.engine.restoreDismissed([id]),
            );
          },
          onDismissAll: (topicFilter) async {
            final ids = await widget.engine.dismissAll(
              topicFilter: topicFilter,
            );
            if (!mounted) return;
            setState(() => _selectedId = null);
            if (ids.isEmpty) return;
            _showUndo(
              '${ids.length} ${ids.length == 1 ? 'message' : 'messages'} '
              'dismissed',
              () => widget.engine.restoreDismissed(ids),
            );
          },
          onBackFromDetail: () => setState(() => _selectedId = null),
          onSend: _openSend,
          onSettings: _openSettings,
          onAddTopic: () => _openEditor(),
        );
    }
  }
}
