import 'dart:async';
import 'dart:convert';
import 'dart:math';

import 'package:flutter/foundation.dart' show kIsWeb;
import 'package:mqtt_client/mqtt_client.dart';

import '../core/broker_url.dart';
import '../core/models.dart';
import 'mqtt_client_factory.dart';

/// Creates the connection for one broker; tests inject fakes.
typedef MqttServiceFactory = MqttService Function({
  required void Function(IncomingMessage message) onMessage,
  required void Function(BeettyConnectionState state) onConnection,
});

/// One MQTT connection to one broker, with its own reconnect/backoff.
class MqttService {
  MqttService({required this.onMessage, required this.onConnection});

  final void Function(IncomingMessage message) onMessage;
  final void Function(BeettyConnectionState state) onConnection;

  MqttClient? _client;
  StreamSubscription<List<MqttReceivedMessage<MqttMessage>>>? _updates;
  Timer? _reconnectTimer;
  List<TopicConfig> _topics = const [];
  String _brokerId = defaultBrokerId;
  BeettyConnectionState _state = const BeettyDisconnected();
  var _attempt = 0;
  var _stopped = true;
  var _connecting = false;

  BeettyConnectionState get state => _state;

  Future<void> start(
    BrokerConfig broker,
    String clientId,
    List<TopicConfig> topics,
  ) async {
    await stop();
    _stopped = false;
    _brokerId = broker.id;
    _topics = topics;
    _attempt = 0;
    await _connect(broker, clientId);
  }

  /// Retries now when waiting out a reconnect backoff, starting the backoff
  /// over. Does nothing while connected, connecting or stopped.
  void retryNow() {
    final broker = _lastBroker;
    final clientId = _lastClientId;
    if (_stopped || _connecting || _reconnectTimer == null) return;
    if (broker == null || clientId == null) return;
    _reconnectTimer?.cancel();
    _reconnectTimer = null;
    _attempt = 0;
    _connect(broker, clientId);
  }

  Future<void> stop() async {
    _stopped = true;
    _reconnectTimer?.cancel();
    _reconnectTimer = null;
    _connecting = false;
    await _updates?.cancel();
    _updates = null;
    final client = _client;
    _client = null;
    if (client != null) {
      try {
        client.disconnect();
      } catch (_) {}
    }
    _emit(const BeettyDisconnected());
  }

  Future<void> _connect(BrokerConfig broker, String clientId) async {
    if (_stopped || _connecting) return;
    _connecting = true;
    _reconnectTimer?.cancel();
    _reconnectTimer = null;
    await _updates?.cancel();
    _updates = null;
    _emit(const BeettyConnecting());

    final Uri uri;
    try {
      final problem = brokerUrlError(broker.url, browser: kIsWeb);
      if (problem != null) throw FormatException(problem);
      uri = Uri.parse(broker.url.trim());
    } catch (error) {
      _connecting = false;
      _emit(BeettyFailed('$error'));
      return;
    }

    _lastBroker = broker;
    _lastClientId = clientId;
    final client = createBeettyMqttClient(uri, clientId);
    client.keepAlivePeriod = broker.keepAliveSeconds;
    // Without this a ping that never gets an answer (a NAT that dropped the
    // mapping, a broker host that died without closing the socket) is never
    // noticed, and the connection shows Connected while messages are lost.
    client.disconnectOnNoResponsePeriod = noPingResponseSeconds;
    // Always send an explicit CONNECT message. The library's default ends in
    // startClean(), which would wipe the broker-side session on every
    // (re)connect and discard anything queued while we were offline.
    // Persistent sessions (cleanStart=false) let the broker hold QoS 1/2
    // messages for us until we reconnect under the same client id.
    final connectMessage = buildConnectMessage(
      clientId: clientId,
      cleanSession: broker.cleanSession,
    );
    client.connectionMessage = connectMessage;
    client.autoReconnect = false;
    client.logging(on: false);
    client.connectTimeoutPeriod = 10000;
    client.onDisconnected = _handleDisconnected;
    client.onSubscribeFail = (topic) {
      if (_stopped || !identical(_client, client)) return;
      _emit(BeettyConnected(warning: 'subscription to $topic refused'));
    };

    _client = client;
    try {
      final status = await client.connect(
        broker.username.trim().isEmpty ? null : broker.username,
        broker.password.isEmpty ? null : broker.password,
      );
      if (_stopped) {
        _disconnectQuietly(client);
        return;
      }
      if (status?.state != MqttConnectionState.connected) {
        throw StateError('Broker did not accept the connection');
      }
      _updates = client.updates?.listen(_onUpdates);
      for (final topic in _topics) {
        client.subscribe(topic.filter, MqttQos.values[topic.qos.clamp(0, 2)]);
      }
      _attempt = 0;
      _connecting = false;
      _emit(const BeettyConnected());
    } catch (error) {
      _connecting = false;
      if (_stopped) return;
      // Quietly: disconnect() calls onDisconnected, which would schedule a
      // second reconnect and advance the backoff twice per failure.
      _disconnectQuietly(client);
      _scheduleReconnect(broker, clientId, error);
    }
  }

  void _disconnectQuietly(MqttClient client) {
    client.onDisconnected = null;
    try {
      client.disconnect();
    } catch (_) {}
  }

  void _handleDisconnected() {
    if (_stopped || _connecting) return;
    _scheduleReconnectForLastConfig();
  }

  BrokerConfig? _lastBroker;
  String? _lastClientId;

  void _scheduleReconnectForLastConfig() {
    final broker = _lastBroker;
    final clientId = _lastClientId;
    if (broker == null || clientId == null || _stopped) return;
    _scheduleReconnect(broker, clientId, null);
  }

  void _scheduleReconnect(BrokerConfig broker, String clientId, Object? error) {
    _lastBroker = broker;
    _lastClientId = clientId;
    if (_stopped) return;
    _reconnectTimer?.cancel();
    final delay = reconnectDelaySeconds(_attempt);
    _attempt++;
    _emit(BeettyReconnecting(delay, reason: _describe(error)));
    _reconnectTimer = Timer(Duration(seconds: delay), () {
      _connect(broker, clientId);
    });
  }

  void _onUpdates(List<MqttReceivedMessage<MqttMessage>> messages) {
    if (_stopped) return;
    for (final received in messages) {
      final payload = received.payload;
      if (payload is! MqttPublishMessage) continue;
      try {
        final text = utf8.decode(
          payload.payload.message.toList(),
          allowMalformed: true,
        );
        onMessage(
          IncomingMessage(
            broker: _brokerId,
            topic: received.topic,
            payload: text,
            retained: payload.header?.retain ?? false,
          ),
        );
      } catch (_) {
        // Ignore malformed MQTT payloads; the broker/connection remains valid.
      }
    }
  }

  bool publish(String topic, String payload, int qos) {
    final client = _client;
    if (client == null || _state is! BeettyConnected) return false;
    try {
      final builder = MqttClientPayloadBuilder()..addString(payload);
      client.publishMessage(
        topic,
        MqttQos.values[qos.clamp(0, 2)],
        builder.payload!,
      );
      return true;
    } catch (_) {
      // The connection itself may still be fine; a real drop is reported
      // through onDisconnected. Marking it failed here blocked sending.
      return false;
    }
  }

  void _emit(BeettyConnectionState state) {
    _state = state;
    onConnection(state);
  }

  Future<void> dispose() async {
    await stop();
  }
}

/// Seconds to wait for a ping response before treating the connection as
/// dead.
const noPingResponseSeconds = 15;

/// A short, readable reason for a failed connect, or null when there is none.
String? _describe(Object? error) {
  if (error == null) return null;
  var text = '$error'.trim();
  for (final prefix in ['Exception: ', 'Bad state: ', 'FormatException: ']) {
    if (text.startsWith(prefix)) text = text.substring(prefix.length);
  }
  final colon = text.indexOf('::');
  if (colon >= 0) text = text.substring(text.indexOf(' ', colon) + 1);
  text = text.split('\n').first.trim();
  if (text.isEmpty) return null;
  return text.length > 80 ? '${text.substring(0, 77)}…' : text;
}

/// Longest wait between reconnect attempts. Retrying an unreachable broker
/// more often than this mostly wakes the radio for nothing; losing and
/// regaining the network reconnects at once anyway (see `BeettyEngine`).
const maxReconnectDelaySeconds = 300;

/// Seconds to wait before reconnect attempt [attempt] (0-based): 1, 2, 4, …
/// doubling up to [maxReconnectDelaySeconds].
int reconnectDelaySeconds(int attempt) =>
    min(maxReconnectDelaySeconds, 1 << min(attempt, 9));

/// Builds the CONNECT message for a (re)connect.
///
/// Persistent sessions are the default: without an explicit message the
/// mqtt_client library sends `startClean()`, which discards the broker-side
/// session (subscriptions and any queued offline messages) on every connect.
/// With `cleanSession: false` the broker keeps the session under our stable
/// client id, so QoS 1/2 messages published while we are offline are
/// delivered when we reconnect.
MqttConnectMessage buildConnectMessage({
  required String clientId,
  required bool cleanSession,
}) {
  final message = MqttConnectMessage().withClientIdentifier(clientId);
  if (cleanSession) {
    message.startClean();
  }
  return message;
}
