import 'dart:math';

import 'package:flutter/foundation.dart' show kIsWeb;

import 'broker_url.dart';
import 'topic_matcher.dart';

/// Id of the broker a version-1 config migrates to. Topics on it keep the
/// pre-multi-broker dedupe keys.
const defaultBrokerId = 'default';

/// Keepalive for brokers that don't set one. On a phone every ping wakes the
/// radio, but carrier and home-router NATs commonly drop idle connections
/// after 2-5 minutes, silently losing messages; 90 seconds stays under them.
/// Browsers keep 60 seconds: WebSocket proxies commonly drop connections idle
/// for a minute.
const defaultKeepAliveSeconds = kIsWeb ? 60 : 90;

class BeettyConfig {
  const BeettyConfig({
    this.version = currentVersion,
    this.clientId = '',
    this.brokers = const [BrokerConfig()],
    this.topics = const [],
    this.retention = const RetentionConfig(),
    this.notifications = const NotificationSettings(),
    this.backgroundWifiOnly = false,
  });

  /// Version 2 holds a list of brokers; version 1 held a single `broker`.
  static const currentVersion = 2;

  final int version;
  final String clientId;
  final List<BrokerConfig> brokers;
  final List<TopicConfig> topics;
  final RetentionConfig retention;
  final NotificationSettings notifications;

  /// While the app is in the background, stay connected only on Wi-Fi (or
  /// Ethernet); on mobile data the connection pauses until the app is opened
  /// or Wi-Fi returns.
  final bool backgroundWifiOnly;

  /// Whether [json] is a version-1 config that [BeettyConfig.fromJson] migrates.
  static bool needsMigration(Map<String, dynamic> json) {
    final version = (json['version'] as num?)?.toInt() ?? 1;
    final brokers = json['brokers'];
    final hasBrokers = brokers is List && brokers.isNotEmpty;
    return version < currentVersion || !hasBrokers;
  }

  /// Reads a version-1 or version-2 config. Version 1 (one `broker` object)
  /// becomes a single broker `default`; a non-empty `brokers` list wins over
  /// `broker`; topics without a broker are assigned to the first broker.
  factory BeettyConfig.fromJson(Map<String, dynamic> json) {
    final brokersJson = json['brokers'];
    List<BrokerConfig> brokers;
    if (brokersJson is List && brokersJson.isNotEmpty) {
      brokers = brokersJson
          .whereType<Map>()
          .map((e) => BrokerConfig.fromJson(e.cast<String, dynamic>()))
          .toList(growable: false);
    } else {
      brokers = const [];
    }
    if (brokers.isEmpty) {
      final legacy =
          (json['broker'] as Map?)?.cast<String, dynamic>() ?? const {};
      brokers = [
        BrokerConfig.fromJson({
          ...legacy,
          'id': defaultBrokerId,
          'name': 'Default',
        }),
      ];
    }
    final firstBroker = brokers.first.id;
    return BeettyConfig(
      version: currentVersion,
      clientId: json['clientId'] as String? ?? '',
      brokers: brokers,
      topics: ((json['topics'] as List?) ?? const [])
          .whereType<Map>()
          .map((e) {
            final topic = TopicConfig.fromJson(e.cast<String, dynamic>());
            return topic.broker.trim().isEmpty
                ? topic.copyWith(broker: firstBroker)
                : topic;
          })
          .toList(growable: false),
      retention: RetentionConfig.fromJson(
        (json['retention'] as Map?)?.cast<String, dynamic>() ?? const {},
      ),
      notifications: NotificationSettings.fromJson(
        (json['notifications'] as Map?)?.cast<String, dynamic>() ?? const {},
      ),
      backgroundWifiOnly: json['backgroundWifiOnly'] as bool? ?? false,
    );
  }

  Map<String, dynamic> toJson() => {
    'version': version,
    'clientId': clientId,
    'brokers': brokers.map((e) => e.toJson()).toList(growable: false),
    'topics': topics.map((e) => e.toJson()).toList(growable: false),
    'retention': retention.toJson(),
    'notifications': notifications.toJson(),
    'backgroundWifiOnly': backgroundWifiOnly,
  };

  BeettyConfig copyWith({
    int? version,
    String? clientId,
    List<BrokerConfig>? brokers,
    List<TopicConfig>? topics,
    RetentionConfig? retention,
    NotificationSettings? notifications,
    bool? backgroundWifiOnly,
  }) {
    return BeettyConfig(
      version: version ?? this.version,
      clientId: clientId ?? this.clientId,
      brokers: brokers ?? this.brokers,
      topics: topics ?? this.topics,
      retention: retention ?? this.retention,
      notifications: notifications ?? this.notifications,
      backgroundWifiOnly: backgroundWifiOnly ?? this.backgroundWifiOnly,
    );
  }

  BrokerConfig? brokerById(String id) {
    for (final broker in brokers) {
      if (broker.id == id) return broker;
    }
    return null;
  }

  /// Topics assigned to the broker [brokerId], in config order.
  List<TopicConfig> topicsFor(String brokerId) =>
      topics.where((topic) => topic.broker == brokerId).toList(growable: false);

  List<String> validate({bool browser = false}) {
    final errors = <String>[];
    if (brokers.isEmpty) errors.add('At least one broker is required');
    final brokerIds = <String>{};
    for (var i = 0; i < brokers.length; i++) {
      final broker = brokers[i];
      final label = 'Broker ${i + 1} (${broker.displayName})';
      if (broker.id.trim().isEmpty) {
        errors.add('$label: missing id');
      } else if (!brokerIds.add(broker.id)) {
        errors.add('$label: duplicate id "${broker.id}"');
      }
      final brokerError = brokerUrlError(broker.url, browser: browser);
      if (brokerError != null) errors.add('$label: $brokerError');
      if (broker.keepAliveSeconds < 5 || broker.keepAliveSeconds > 3600) {
        errors.add('$label: Keepalive must be between 5 and 3600 seconds');
      }
    }
    if (retention.maxMessages < 1) {
      errors.add('Retention max messages must be positive');
    }
    if (retention.maxAgeDays < 1) {
      errors.add('Retention max age must be positive');
    }
    final seenIds = <String>{};
    for (var i = 0; i < topics.length; i++) {
      final topic = topics[i];
      final label = 'Topic ${i + 1}';
      if (topic.id.trim().isEmpty) errors.add('$label: missing id');
      if (!seenIds.add(topic.id)) errors.add('$label: duplicate id');
      if (!brokerIds.contains(topic.broker)) {
        errors.add('$label: unknown broker "${topic.broker}"');
      }
      if (topic.filter.trim().isEmpty) {
        errors.add('$label: topic filter is required');
      } else if (!isValidTopicFilter(topic.filter)) {
        errors.add(
          '$label: "${topic.filter}" is not a valid MQTT topic filter',
        );
      }
      if (topic.qos < 0 || topic.qos > 2) {
        errors.add('$label: QoS must be 0, 1, or 2');
      }
      if (topic.dedupeWindowSeconds < 1) {
        errors.add('$label: dedupe window must be positive');
      }
      if (topic.publishEnabled && topic.filter.isNotBlank) {
        final publishTopic = topic.effectivePublishTopic;
        if (publishTopic.isEmpty ||
            publishTopic.contains('+') ||
            publishTopic.contains('#')) {
          errors.add('$label: publish topic must be concrete (no + or #)');
        } else if (!TopicMatcher.matches(topic.filter, publishTopic)) {
          errors.add(
            '$label: publish topic must match the subscription filter',
          );
        }
      }
    }
    return errors;
  }
}

/// A new broker id: a slug of [name], made unique against [existing] with
/// `-2`, `-3`, …. Ids never change after creation; topics reference them.
String uniqueBrokerId(String name, Iterable<String> existing) {
  final used = existing.toSet();
  var slug = name
      .toLowerCase()
      .replaceAll(RegExp(r'[^a-z0-9]+'), '-')
      .replaceAll(RegExp(r'^-+|-+$'), '');
  if (slug.isEmpty) slug = 'broker';
  if (!used.contains(slug)) return slug;
  var index = 2;
  while (used.contains('$slug-$index')) {
    index++;
  }
  return '$slug-$index';
}

class BrokerConfig {
  const BrokerConfig({
    this.id = defaultBrokerId,
    this.name = '',
    this.url = 'mqtt://localhost:1883',
    this.username = '',
    this.password = '',
    this.keepAliveSeconds = defaultKeepAliveSeconds,
    this.cleanSession = false,
  });

  final String id;
  final String name;
  final String url;
  final String username;
  final String password;
  final int keepAliveSeconds;
  final bool cleanSession;

  /// The name, else the URL host, else the id.
  String get displayName {
    if (name.trim().isNotEmpty) return name.trim();
    final host = Uri.tryParse(url.trim())?.host ?? '';
    return host.isNotEmpty ? host : id;
  }

  factory BrokerConfig.fromJson(Map<String, dynamic> json) {
    return BrokerConfig(
      id: json['id'] as String? ?? '',
      name: json['name'] as String? ?? '',
      url: json['url'] as String? ?? 'mqtt://localhost:1883',
      username: json['username'] as String? ?? '',
      password: json['password'] as String? ?? '',
      keepAliveSeconds:
          (json['keepAliveSeconds'] as num?)?.toInt() ??
          defaultKeepAliveSeconds,
      cleanSession: json['cleanSession'] as bool? ?? false,
    );
  }

  Map<String, dynamic> toJson() => {
    'id': id,
    'name': name,
    'url': url,
    'username': username,
    'password': password,
    'keepAliveSeconds': keepAliveSeconds,
    'cleanSession': cleanSession,
  };

  BrokerConfig copyWith({
    String? id,
    String? name,
    String? url,
    String? username,
    String? password,
    int? keepAliveSeconds,
    bool? cleanSession,
  }) {
    return BrokerConfig(
      id: id ?? this.id,
      name: name ?? this.name,
      url: url ?? this.url,
      username: username ?? this.username,
      password: password ?? this.password,
      keepAliveSeconds: keepAliveSeconds ?? this.keepAliveSeconds,
      cleanSession: cleanSession ?? this.cleanSession,
    );
  }
}

class TopicConfig {
  const TopicConfig({
    required this.id,
    this.name = '',
    this.broker = defaultBrokerId,
    this.filter = '',
    this.qos = 1,
    this.dedupeIdPath = 'id',
    this.dedupeWindowSeconds = 5,
    this.templateTitle,
    this.templateBody,
    this.notify = false,
    this.showRawPayload = false,
    this.publishEnabled = false,
    this.publishTopic = '',
  });

  final String id;
  final String name;

  /// Id of the broker this topic subscribes and publishes on.
  final String broker;
  final String filter;
  final int qos;
  final String dedupeIdPath;
  final int dedupeWindowSeconds;
  final String? templateTitle;
  final String? templateBody;
  final bool notify;
  final bool showRawPayload;
  final bool publishEnabled;
  final String publishTopic;

  String get displayName => name.trim().isEmpty ? filter : name;
  String get effectivePublishTopic =>
      publishTopic.trim().isEmpty ? filter : publishTopic;

  factory TopicConfig.fromJson(Map<String, dynamic> json) {
    return TopicConfig(
      id: json['id'] as String? ?? '',
      name: json['name'] as String? ?? '',
      broker: json['broker'] as String? ?? '',
      filter: json['filter'] as String? ?? '',
      qos: (json['qos'] as num?)?.toInt() ?? 1,
      dedupeIdPath: json['dedupeIdPath'] as String? ?? 'id',
      dedupeWindowSeconds: (json['dedupeWindowSeconds'] as num?)?.toInt() ?? 5,
      templateTitle: json['templateTitle'] as String?,
      templateBody: json['templateBody'] as String?,
      notify: json['notify'] as bool? ?? false,
      showRawPayload: json['showRawPayload'] as bool? ?? false,
      publishEnabled: json['publishEnabled'] as bool? ?? false,
      publishTopic: json['publishTopic'] as String? ?? '',
    );
  }

  Map<String, dynamic> toJson() => {
    'id': id,
    'name': name,
    'broker': broker,
    'filter': filter,
    'qos': qos,
    'dedupeIdPath': dedupeIdPath,
    'dedupeWindowSeconds': dedupeWindowSeconds,
    if (templateTitle != null) 'templateTitle': templateTitle,
    if (templateBody != null) 'templateBody': templateBody,
    'notify': notify,
    'showRawPayload': showRawPayload,
    'publishEnabled': publishEnabled,
    'publishTopic': publishTopic,
  };

  TopicConfig copyWith({
    String? id,
    String? name,
    String? broker,
    String? filter,
    int? qos,
    String? dedupeIdPath,
    int? dedupeWindowSeconds,
    String? templateTitle,
    String? templateBody,
    bool? notify,
    bool? showRawPayload,
    bool? publishEnabled,
    String? publishTopic,
  }) {
    return TopicConfig(
      id: id ?? this.id,
      name: name ?? this.name,
      broker: broker ?? this.broker,
      filter: filter ?? this.filter,
      qos: qos ?? this.qos,
      dedupeIdPath: dedupeIdPath ?? this.dedupeIdPath,
      dedupeWindowSeconds: dedupeWindowSeconds ?? this.dedupeWindowSeconds,
      templateTitle: templateTitle ?? this.templateTitle,
      templateBody: templateBody ?? this.templateBody,
      notify: notify ?? this.notify,
      showRawPayload: showRawPayload ?? this.showRawPayload,
      publishEnabled: publishEnabled ?? this.publishEnabled,
      publishTopic: publishTopic ?? this.publishTopic,
    );
  }
}

class RetentionConfig {
  const RetentionConfig({this.maxMessages = 1000, this.maxAgeDays = 14});

  final int maxMessages;
  final int maxAgeDays;

  factory RetentionConfig.fromJson(Map<String, dynamic> json) {
    return RetentionConfig(
      maxMessages: (json['maxMessages'] as num?)?.toInt() ?? 1000,
      maxAgeDays: (json['maxAgeDays'] as num?)?.toInt() ?? 14,
    );
  }

  Map<String, dynamic> toJson() => {
    'maxMessages': maxMessages,
    'maxAgeDays': maxAgeDays,
  };

  RetentionConfig copyWith({int? maxMessages, int? maxAgeDays}) {
    return RetentionConfig(
      maxMessages: maxMessages ?? this.maxMessages,
      maxAgeDays: maxAgeDays ?? this.maxAgeDays,
    );
  }
}

/// Tones available for the in-app message sound.
enum MessageSound {
  off('off', 'Off', null),
  chime('chime', 'Chime', 'assets/sounds/chime.wav'),
  bell('bell', 'Bell', 'assets/sounds/bell.wav'),
  ping('ping', 'Ping', 'assets/sounds/ping.wav'),
  blip('blip', 'Blip', 'assets/sounds/blip.wav');

  const MessageSound(this.id, this.label, this.asset);

  /// Stable id stored in the config JSON; never rename these.
  final String id;
  final String label;

  /// Bundled asset to play, or null when the sound is off.
  final String? asset;

  static MessageSound fromId(String? id) {
    for (final sound in values) {
      if (sound.id == id) return sound;
    }
    return MessageSound.chime;
  }
}

class NotificationSettings {
  const NotificationSettings({
    this.burstWindowSeconds = 10,
    this.burstMax = 5,
    this.hideContentOnLockscreen = false,
    this.sound = MessageSound.chime,
  });

  final int burstWindowSeconds;
  final int burstMax;
  final bool hideContentOnLockscreen;
  final MessageSound sound;

  factory NotificationSettings.fromJson(Map<String, dynamic> json) {
    return NotificationSettings(
      burstWindowSeconds: (json['burstWindowSeconds'] as num?)?.toInt() ?? 10,
      burstMax: (json['burstMax'] as num?)?.toInt() ?? 5,
      hideContentOnLockscreen:
          json['hideContentOnLockscreen'] as bool? ?? false,
      sound: MessageSound.fromId(json['sound'] as String?),
    );
  }

  Map<String, dynamic> toJson() => {
    'burstWindowSeconds': burstWindowSeconds,
    'burstMax': burstMax,
    'hideContentOnLockscreen': hideContentOnLockscreen,
    'sound': sound.id,
  };

  NotificationSettings copyWith({
    int? burstWindowSeconds,
    int? burstMax,
    bool? hideContentOnLockscreen,
    MessageSound? sound,
  }) {
    return NotificationSettings(
      burstWindowSeconds: burstWindowSeconds ?? this.burstWindowSeconds,
      burstMax: burstMax ?? this.burstMax,
      hideContentOnLockscreen:
          hideContentOnLockscreen ?? this.hideContentOnLockscreen,
      sound: sound ?? this.sound,
    );
  }
}

class StoredMessage {
  const StoredMessage({
    required this.dedupeKey,
    required this.id,
    required this.topic,
    required this.topicLabel,
    required this.title,
    required this.body,
    required this.rawPayload,
    required this.receivedAtEpochMillis,
    required this.retained,
  });

  final String dedupeKey;
  final String id;
  final String topic;
  final String topicLabel;
  final String title;
  final String body;
  final String rawPayload;
  final int receivedAtEpochMillis;
  final bool retained;

  DateTime get receivedAt =>
      DateTime.fromMillisecondsSinceEpoch(receivedAtEpochMillis);
}

sealed class BeettyConnectionState {
  const BeettyConnectionState();
}

class BeettyDisconnected extends BeettyConnectionState {
  const BeettyDisconnected();
}

class BeettyConnecting extends BeettyConnectionState {
  const BeettyConnecting();
}

class BeettyConnected extends BeettyConnectionState {
  const BeettyConnected({this.warning});

  /// A problem that leaves the connection up, such as a subscription the
  /// broker refused.
  final String? warning;
}

class BeettyReconnecting extends BeettyConnectionState {
  const BeettyReconnecting(this.nextDelaySeconds, {this.reason});
  final int nextDelaySeconds;

  /// Why the last attempt failed (wrong password, bad certificate, …).
  final String? reason;
}

/// Deliberately not connected until the network allows it: offline, or on
/// mobile data in the background with [BeettyConfig.backgroundWifiOnly].
class BeettyPaused extends BeettyConnectionState {
  const BeettyPaused(this.reason);
  final String reason;
}

class BeettyFailed extends BeettyConnectionState {
  const BeettyFailed(this.message);
  final String message;
}

/// Connected only when every state is connected; otherwise the worst one
/// (failed, disconnected, paused, reconnecting, connecting). No states:
/// disconnected.
BeettyConnectionState aggregateConnectionState(
  Iterable<BeettyConnectionState> states,
) {
  int rank(BeettyConnectionState state) => switch (state) {
    BeettyFailed() => 5,
    BeettyDisconnected() => 4,
    BeettyPaused() => 3,
    BeettyReconnecting() => 2,
    BeettyConnecting() => 1,
    BeettyConnected() => 0,
  };
  BeettyConnectionState? worst;
  for (final state in states) {
    if (worst == null || rank(state) > rank(worst)) worst = state;
  }
  return worst ?? const BeettyDisconnected();
}

class BeettyState {
  const BeettyState({
    required this.config,
    required this.messages,
    required this.connection,
    required this.running,
    this.brokerConnections = const {},
    this.error,
  });

  final BeettyConfig config;
  final List<StoredMessage> messages;

  /// The aggregate of [brokerConnections] (see [aggregateConnectionState]).
  final BeettyConnectionState connection;

  /// State of each active broker (one with topics), keyed by broker id.
  final Map<String, BeettyConnectionState> brokerConnections;
  final bool running;
  final String? error;

  /// The state of broker [brokerId]; inactive brokers are disconnected.
  BeettyConnectionState connectionFor(String brokerId) =>
      brokerConnections[brokerId] ?? const BeettyDisconnected();

  BeettyState copyWith({
    BeettyConfig? config,
    List<StoredMessage>? messages,
    BeettyConnectionState? connection,
    Map<String, BeettyConnectionState>? brokerConnections,
    bool? running,
    String? error,
    bool clearError = false,
  }) {
    return BeettyState(
      config: config ?? this.config,
      messages: messages ?? this.messages,
      connection: connection ?? this.connection,
      brokerConnections: brokerConnections ?? this.brokerConnections,
      running: running ?? this.running,
      error: clearError ? null : (error ?? this.error),
    );
  }
}

class IncomingMessage {
  const IncomingMessage({
    required this.broker,
    required this.topic,
    required this.payload,
    required this.retained,
  });

  /// Id of the broker the message arrived from.
  final String broker;
  final String topic;
  final String payload;
  final bool retained;
}

String newClientId() {
  final random = Random.secure();
  const alphabet = '0123456789abcdef';
  final suffix = List.generate(
    12,
    (_) => alphabet[random.nextInt(alphabet.length)],
  ).join();
  return 'beetty-$suffix';
}

extension StringBlanks on String {
  bool get isNotBlank => trim().isNotEmpty;
}

/// MQTT filter rules: `#` only as the whole last level, `+` only as a whole
/// level. Brokers reject anything else, often by closing the connection.
bool isValidTopicFilter(String filter) {
  final levels = filter.split('/');
  for (var i = 0; i < levels.length; i++) {
    final level = levels[i];
    if (level.contains('#') && (level != '#' || i != levels.length - 1)) {
      return false;
    }
    if (level.contains('+') && level != '+') return false;
  }
  return true;
}
