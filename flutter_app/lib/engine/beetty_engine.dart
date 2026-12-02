import 'dart:async';
import 'dart:convert';
import 'dart:math';

import 'package:crypto/crypto.dart';
import 'package:flutter/foundation.dart' show kIsWeb;

import '../core/config_store.dart';
import '../core/beetty_envelope.dart';
import '../core/formatting.dart';
import '../core/json_path.dart';
import '../core/models.dart';
import '../core/template_engine.dart';
import '../core/topic_matcher.dart';
import '../data/database.dart';
import '../services/foreground_service.dart';
import '../services/mqtt_service.dart';
import '../services/network_monitor.dart';

class BeettyEngine {
  BeettyEngine({
    required this.configStore,
    required this.database,
    this.onNotify,
    this.onRequestNotificationPermission,
    MqttServiceFactory? mqttFactory,
    NetworkMonitor? networkMonitor,
    bool foreground = true,
  }) : _mqttFactory = mqttFactory ?? MqttService.new,
       _networkMonitor = networkMonitor ?? const NetworkMonitor.alwaysOnline(),
       // ignore: prefer_initializing_formals
       _foreground = foreground;

  final ConfigStore configStore;
  final AppDatabase database;
  final void Function(StoredMessage message, TopicConfig topic)? onNotify;
  final Future<void> Function()? onRequestNotificationPermission;

  final MqttServiceFactory _mqttFactory;
  final NetworkMonitor _networkMonitor;
  final _stateController = StreamController<BeettyState>.broadcast();
  late BeettyConfig _config;

  /// One connection per active broker (a broker with topics), by broker id.
  final Map<String, MqttService> _connections = {};
  final Map<String, BeettyConnectionState> _brokerStates = {};
  BeettyState? _state;
  Future<void> _pending = Future.value();
  var _running = false;

  /// The last status the platform reported; null until its first report.
  NetworkStatus? _reported;
  NetworkStatus get _network => _reported ?? NetworkStatus.assumeOnline;
  StreamSubscription<NetworkStatus>? _networkSubscription;

  /// Whether the app is on screen. A boot start begins in the background,
  /// so the caller passes the real answer to the constructor.
  bool _foreground;

  /// Why connections are held back, or null while they run (see
  /// [_pauseReason]).
  String? _pausedFor;

  /// Serializes every change to the connections (start, stop, restarts and
  /// network/foreground re-evaluations), so two never interleave.
  Future<void> _gate = Future.value();

  /// Runs [action] after every connection change queued before it.
  Future<void> _serialized(Future<void> Function() action) {
    final result = _gate.then((_) => action());
    _gate = result.catchError((Object _) {});
    return result;
  }

  Stream<BeettyState> get stateStream => _stateController.stream;
  BeettyState get state => _state!;
  BeettyConfig get config => _config;

  Future<void> initialize() async {
    _config = configStore.ensureClientId(await configStore.load());
    // Never write defaults over a config that could not be read.
    if (!configStore.loadFailed) await configStore.save(_config);
    final messages = await database.recent(200);
    _state = BeettyState(
      config: _config,
      messages: messages,
      connection: const BeettyDisconnected(),
      running: false,
      error: configStore.lastError,
    );
    _emit(_state!);
    _networkSubscription ??= _networkMonitor.watch().listen(_onNetwork);
  }

  /// Tells the engine whether the app is in the foreground; with
  /// [BeettyConfig.backgroundWifiOnly] that decides whether mobile data may be
  /// used.
  void setForeground(bool foreground) {
    if (foreground == _foreground) return;
    _foreground = foreground;
    _reevaluate(openedApp: foreground);
  }

  /// Why brokers must not be connected right now, or null when they may.
  String? get _pauseReason {
    if (!_network.online) return 'Waiting for network';
    if (_config.backgroundWifiOnly && !_foreground && !_network.wifi) {
      return 'Paused until Wi-Fi';
    }
    return null;
  }

  void _onNetwork(NetworkStatus status) {
    final previous = _reported;
    if (status == previous) return;
    _reported = status;
    // A new default network (Wi-Fi to mobile data, say) leaves the old
    // sockets dead, and the keepalive would take minutes to notice. The first
    // report only describes the network the app started on.
    final switched =
        previous != null &&
        previous.online &&
        status.online &&
        status.id != previous.id;
    _reevaluate(networkSwitched: switched);
  }

  /// Pauses, resumes or reconnects when the network or foreground changed.
  /// When the app is opened, brokers waiting out a reconnect backoff retry
  /// at once instead of after up to five minutes.
  void _reevaluate({bool networkSwitched = false, bool openedApp = false}) {
    _serialized(() async {
      if (!_running || _config.topics.isEmpty) return;
      final reason = _pauseReason;
      final reconnect = reason == null && networkSwitched;
      if (reason == _pausedFor && !reconnect) {
        if (openedApp && reason == null) {
          for (final connection in _connections.values) {
            connection.retryNow();
          }
        }
        return;
      }
      await _restartConnections();
    }).catchError((Object error) {
      if (_state != null) {
        _emit(state.copyWith(error: 'Could not reconnect: $error'));
      }
    });
  }

  Future<void> start() async {
    if (_running) return;
    _running = true;
    _emit(state.copyWith(running: true, clearError: true));
    await _serialized(() async {
      if (!_running) return;
      if (_config.topics.isEmpty) {
        await AndroidForegroundService.stop();
        _emit(state.copyWith(connection: const BeettyDisconnected()));
        return;
      }
      await AndroidForegroundService.start('Connecting…');
      await _startConnections();
    });
  }

  Future<void> stop() async {
    // Set first, so queued restarts see it and do nothing.
    _running = false;
    await _serialized(() async {
      _pausedFor = null;
      await AndroidForegroundService.stop();
      await _stopConnections();
    });
    if (_state != null) {
      _emit(
        state.copyWith(
          running: false,
          connection: const BeettyDisconnected(),
          brokerConnections: const {},
        ),
      );
    }
  }

  /// Opens one connection per broker that has topics, all sharing the
  /// config's client id. While [_pauseReason] holds, marks them paused
  /// instead.
  Future<void> _startConnections() async {
    final reason = _pauseReason;
    _pausedFor = reason;
    if (reason != null) {
      for (final broker in _config.brokers) {
        if (_config.topicsFor(broker.id).isEmpty) continue;
        _brokerStates[broker.id] = BeettyPaused(reason);
      }
      _publishConnections();
      return;
    }
    final starts = <Future<void>>[];
    for (final broker in _config.brokers) {
      final topics = _config.topicsFor(broker.id);
      if (topics.isEmpty) continue;
      starts.add(_startBroker(broker, topics));
    }
    _publishConnections();
    await Future.wait(starts);
  }

  /// Opens the connection for one broker; callers publish the states.
  Future<void> _startBroker(BrokerConfig broker, List<TopicConfig> topics) {
    final id = broker.id;
    late final MqttService connection;
    // Callbacks from a replaced or stopped connection are ignored.
    bool current() => identical(_connections[id], connection);
    connection = _mqttFactory(
      onMessage: (message) {
        if (current()) _enqueueMessage(message);
      },
      onConnection: (state) {
        if (current()) _handleConnection(id, state);
      },
    );
    _connections[id] = connection;
    _brokerStates[id] = const BeettyConnecting();
    return connection.start(broker, _config.clientId, topics);
  }

  /// Applies a config change by reconnecting only the brokers whose settings
  /// or topics changed; the rest keep their connections. Falls back to a full
  /// restart when every connection is affected anyway.
  Future<void> _applyConnections(BeettyConfig previous) async {
    final full =
        _pausedFor != null ||
        _pauseReason != null ||
        previous.clientId != _config.clientId ||
        previous.topics.isEmpty ||
        _config.topics.isEmpty;
    if (full) return _restartConnections();

    String key(BeettyConfig config, String id) => jsonEncode({
      'broker': config.brokerById(id)?.toJson(),
      'topics': [for (final t in config.topicsFor(id)) t.toJson()],
    });
    final stops = <Future<void>>[];
    final starts = <Future<void>>[];
    final ids = {
      for (final b in previous.brokers) b.id,
      for (final b in _config.brokers) b.id,
    };
    for (final id in ids) {
      final active = _config.topicsFor(id).isNotEmpty;
      final unchanged = key(previous, id) == key(_config, id);
      if (unchanged && (_connections.containsKey(id) || !active)) continue;
      final old = _connections.remove(id);
      _brokerStates.remove(id);
      if (old != null) stops.add(old.stop());
    }
    await Future.wait(stops);
    for (final broker in _config.brokers) {
      final topics = _config.topicsFor(broker.id);
      if (topics.isEmpty || _connections.containsKey(broker.id)) continue;
      starts.add(_startBroker(broker, topics));
    }
    _publishConnections();
    await Future.wait(starts);
  }

  Future<void> _stopConnections() async {
    final connections = List.of(_connections.values);
    _connections.clear();
    _brokerStates.clear();
    await Future.wait(connections.map((c) => c.stop()));
  }

  /// Stops every connection and starts the new config's set together.
  Future<void> _restartConnections() async {
    await _stopConnections();
    if (_config.topics.isEmpty) {
      await AndroidForegroundService.stop();
      _emit(
        state.copyWith(
          connection: const BeettyDisconnected(),
          brokerConnections: const {},
        ),
      );
    } else {
      await AndroidForegroundService.start('Connecting…');
      await _startConnections();
    }
  }

  Future<void> reload() async {
    _config = configStore.ensureClientId(await configStore.load());
    // Never write defaults over a config that could not be read.
    if (!configStore.loadFailed) await configStore.save(_config);
    final messages = await database.recent(200);
    _emit(
      state.copyWith(
        config: _config,
        messages: messages,
        error: configStore.lastError,
      ),
    );
    await _serialized(() async {
      if (_running) await _restartConnections();
    });
  }

  Future<List<String>> updateConfig(BeettyConfig next) async {
    final errors = next.validate(browser: kIsWeb);
    if (errors.isNotEmpty) {
      _emit(state.copyWith(error: errors.join('; ')));
      return errors;
    }
    final previous = _config;
    _config = configStore.ensureClientId(next);
    await configStore.save(_config);
    final messages = await database.recent(200);
    _emit(
      state.copyWith(config: _config, messages: messages, clearError: true),
    );
    // "Background on Wi-Fi only" changes nothing about the connections
    // themselves; re-evaluating pauses or resumes only when it must.
    if (_onlyWifiOnlyChanged(previous, _config)) {
      _reevaluate();
      return const [];
    }
    await _serialized(() async {
      if (_running) await _applyConnections(previous);
    });
    return const [];
  }

  static bool _onlyWifiOnlyChanged(BeettyConfig before, BeettyConfig after) {
    if (before.backgroundWifiOnly == after.backgroundWifiOnly) return false;
    final aligned = after.copyWith(
      backgroundWifiOnly: before.backgroundWifiOnly,
    );
    return jsonEncode(aligned.toJson()) == jsonEncode(before.toJson());
  }

  Future<void> requestNotificationPermission() async {
    await onRequestNotificationPermission?.call();
  }

  Future<void> refresh() async {
    if (_state == null) return;
    _emit(
      state.copyWith(messages: await database.recent(200), config: _config),
    );
  }

  Future<void> dismiss(String messageId) async {
    await database.dismiss(messageId);
    _emit(state.copyWith(messages: await database.recent(200)));
  }

  /// Dismisses every visible message matching [topicFilter] (null: every
  /// topic); returns the ids so the caller can undo.
  Future<List<String>> dismissAll({String? topicFilter}) async {
    final ids = await database.dismissAll(topicFilter: topicFilter);
    _emit(state.copyWith(messages: await database.recent(200)));
    return ids;
  }

  /// Restores dismissed messages (undo for a dismiss or dismiss-all).
  Future<void> restoreDismissed(Iterable<String> ids) async {
    await database.restore(ids);
    _emit(state.copyWith(messages: await database.recent(200)));
  }

  Future<String?> sendMessage(String topicId, String text) async {
    TopicConfig? topic;
    for (final candidate in _config.topics) {
      if (candidate.id == topicId) {
        topic = candidate;
        break;
      }
    }
    if (topic == null) return 'Topic not found';
    if (!topic.publishEnabled) {
      return 'Sending is not enabled for ${topic.displayName}';
    }
    if (text.trim().isEmpty) return 'Message is empty';
    final publishTopic = topic.effectivePublishTopic;
    if (publishTopic.contains('+') || publishTopic.contains('#')) {
      return 'Publish topic must be concrete (no + or #)';
    }
    if (!TopicMatcher.matches(topic.filter, publishTopic)) {
      return 'Publish topic does not match the subscription filter';
    }
    final broker = _config.brokerById(topic.broker);
    final connection = _connections[topic.broker];
    if (broker == null ||
        connection == null ||
        _brokerStates[topic.broker] is! BeettyConnected) {
      return 'Not connected to ${broker?.displayName ?? topic.broker}';
    }
    final payload = encodeBeettyMessage(
      clientId: _config.clientId,
      message: text,
    );
    final published = connection.publish(publishTopic, payload, topic.qos);
    return published ? null : 'Could not publish message';
  }

  void _handleConnection(String brokerId, BeettyConnectionState connection) {
    _brokerStates[brokerId] = connection;
    _publishConnections();
  }

  /// Emits the per-broker states and their aggregate.
  void _publishConnections() {
    if (_state == null) return;
    final brokers = Map<String, BeettyConnectionState>.unmodifiable(
      _brokerStates,
    );
    final aggregate = aggregateConnectionState(brokers.values);
    AndroidForegroundService.update(connectionSummaryLabel(aggregate, brokers));
    _emit(state.copyWith(connection: aggregate, brokerConnections: brokers));
  }

  void _enqueueMessage(IncomingMessage message) {
    _pending = _pending.then((_) => _process(message)).catchError((
      Object error,
    ) {
      if (_state != null) {
        _emit(state.copyWith(error: 'Message processing failed: $error'));
      }
    });
  }

  Future<void> _process(IncomingMessage incoming) async {
    final topic = _findTopicConfig(incoming.broker, incoming.topic);
    if (topic == null) return;

    dynamic parsed;
    try {
      parsed = jsonDecode(incoming.payload);
    } catch (_) {
      parsed = null;
    }

    // Beetty clients wrap composed text in an envelope carrying the sender's
    // client id. Unwrap it for display/templates, but keep the raw payload
    // for dedupe so redeliveries still collapse.
    final envelope = BeettyEnvelope.tryParse(parsed);
    final ownMessage = isOwnBeettyMessage(
      senderClientId: envelope?.clientId,
      ownClientId: _config.clientId,
    );
    dynamic content = parsed;
    var contentText = incoming.payload;
    if (envelope != null) {
      contentText = envelope.message;
      try {
        content = jsonDecode(envelope.message);
      } catch (_) {
        content = null;
      }
    }

    final nowMillis = DateTime.now().millisecondsSinceEpoch;
    final payloadId = topic.dedupeIdPath.trim().isNotEmpty
        ? JsonPath.getString(content, topic.dedupeIdPath)
        : null;
    final dedupeKey = _dedupeKey(
      incoming.broker,
      incoming.topic,
      incoming.payload,
      payloadId,
      topic,
      nowMillis,
      retained: incoming.retained,
    );

    final String title;
    final String body;
    if (content != null) {
      final renderedTitle = _renderTemplate(topic.templateTitle, content);
      final renderedBody = _renderTemplate(topic.templateBody, content);
      title =
          renderedTitle ??
          _payloadString(content, 'title') ??
          topic.displayName;
      body =
          renderedBody ??
          _payloadString(content, 'body') ??
          _pretty(contentText, content);
    } else {
      title = topic.displayName;
      body = contentText;
    }

    final stored = StoredMessage(
      dedupeKey: dedupeKey,
      id: dedupeKey,
      topic: incoming.topic,
      topicLabel: topic.displayName,
      title: title,
      body: body,
      rawPayload: incoming.payload,
      receivedAtEpochMillis: nowMillis,
      retained: incoming.retained,
    );

    if (!await database.insertIfNew(stored)) return;
    _emit(state.copyWith(messages: await database.recent(200)));
    await _prune();
    // The sending device still stores its own looped-back message, but it
    // must not notify (or play a sound) for it. Other devices notify as usual.
    if (topic.notify && !stored.retained && !ownMessage) {
      onNotify?.call(stored, topic);
    }
  }

  /// The best-matching topic among those assigned to broker [brokerId].
  TopicConfig? _findTopicConfig(String brokerId, String topic) {
    final candidates = _config.topicsFor(brokerId);
    final best = TopicMatcher.bestMatch(
      candidates.map((t) => t.filter).toList(growable: false),
      topic,
    );
    if (best == null) return null;
    for (final candidate in candidates) {
      if (candidate.filter == best) return candidate;
    }
    return null;
  }

  /// Topics on broker `default` keep the pre-multi-broker keys exactly, so
  /// migrated feeds do not duplicate retained messages; other brokers prefix
  /// `b:<brokerId>:`.
  String _dedupeKey(
    String brokerId,
    String topic,
    String payload,
    String? payloadId,
    TopicConfig topicConfig,
    int nowMillis, {
    bool retained = false,
  }) {
    final prefix = brokerId == defaultBrokerId ? '' : 'b:$brokerId:';
    if (payloadId != null && payloadId.trim().isNotEmpty) {
      return '${prefix}id:$topic:$payloadId';
    }
    final hash = sha256.convert(utf8.encode(payload));
    // The broker re-sends a retained message on every subscribe; without a
    // time bucket each copy collapses into the first (and stays dismissed).
    if (retained) return '${prefix}retained:$topic:$hash';
    final windowMillis = max(1, topicConfig.dedupeWindowSeconds) * 1000;
    final bucket = nowMillis ~/ windowMillis;
    return '${prefix}hash:$topic:$hash:$bucket';
  }

  String? _renderTemplate(String? source, dynamic payload) {
    if (source == null || source.trim().isEmpty) return null;
    final compiled = TemplateEngine.compile(source);
    if (compiled.errors.isNotEmpty) return null;
    final rendered = TemplateEngine.render(compiled.template, payload);
    return rendered.trim().isEmpty ? null : rendered;
  }

  String? _payloadString(dynamic payload, String path) {
    final value = JsonPath.getString(payload, path);
    return value == null || value.trim().isEmpty ? null : value;
  }

  String _pretty(String raw, dynamic parsed) {
    if (parsed == null) return raw;
    try {
      return const JsonEncoder.withIndent('  ').convert(parsed);
    } catch (_) {
      return raw;
    }
  }

  Future<void> _prune() async {
    final cutoff =
        DateTime.now().millisecondsSinceEpoch -
        _config.retention.maxAgeDays * 86400000;
    await database.prune(_config.retention.maxMessages, cutoff);
  }

  void _emit(BeettyState state) {
    _state = state;
    if (!_stateController.isClosed) _stateController.add(state);
  }

  Future<void> dispose() async {
    await _networkSubscription?.cancel();
    _networkSubscription = null;
    await stop();
    await _stateController.close();
    await database.close();
  }
}
