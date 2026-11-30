import 'dart:async';
import 'dart:convert';

import 'package:beetty/core/config_store.dart';
import 'package:beetty/core/formatting.dart';
import 'package:beetty/core/models.dart';
import 'package:beetty/core/storage.dart';
import 'package:beetty/data/database.dart';
import 'package:beetty/engine/beetty_engine.dart';
import 'package:beetty/services/mqtt_service.dart';
import 'package:beetty/services/network_monitor.dart';
import 'package:crypto/crypto.dart';
import 'package:drift/native.dart';
import 'package:flutter_test/flutter_test.dart';

class _MemoryStorage implements BeettyStorage {
  _MemoryStorage(this.config);

  String? config;
  String? backup;

  @override
  Future<String?> readConfig() async => config;

  @override
  Future<void> writeConfig(String contents) async => config = contents;

  @override
  Future<String?> readConfigBackup() async => backup;

  @override
  Future<void> writeConfigBackup(String contents) async => backup = contents;
}

class _FakeNetwork implements NetworkMonitor {
  final _controller = StreamController<NetworkStatus>.broadcast();

  @override
  Stream<NetworkStatus> watch() => _controller.stream;

  void emit(NetworkStatus status) => _controller.add(status);
}

const _wifi = NetworkStatus(online: true, wifi: true, id: 'wlan');
const _cellular = NetworkStatus(online: true, wifi: false, id: 'rmnet');
const _offline = NetworkStatus(online: false, wifi: false);

class _FakeMqtt implements MqttService {
  _FakeMqtt({required this.onMessage, required this.onConnection});

  @override
  final void Function(IncomingMessage message) onMessage;
  @override
  final void Function(BeettyConnectionState state) onConnection;

  BrokerConfig? broker;
  List<TopicConfig> topics = const [];
  final published = <String>[];
  var stopped = false;
  var retries = 0;
  static var failNextStart = false;
  BeettyConnectionState _state = const BeettyDisconnected();

  @override
  BeettyConnectionState get state => _state;

  void emit(BeettyConnectionState state) {
    _state = state;
    onConnection(state);
  }

  void receive(String topic, String payload) => onMessage(
    IncomingMessage(
      broker: broker!.id,
      topic: topic,
      payload: payload,
      retained: false,
    ),
  );

  @override
  Future<void> start(
    BrokerConfig broker,
    String clientId,
    List<TopicConfig> topics,
  ) async {
    this.broker = broker;
    this.topics = topics;
    // Yield like a real connect, so overlapping restarts can interleave.
    await Future<void>.delayed(Duration.zero);
    if (failNextStart) {
      failNextStart = false;
      throw StateError('start failed');
    }
    emit(const BeettyConnecting());
  }

  @override
  void retryNow() => retries++;

  @override
  Future<void> stop() async {
    stopped = true;
    emit(const BeettyDisconnected());
  }

  @override
  bool publish(String topic, String payload, int qos) {
    if (_state is! BeettyConnected) return false;
    published.add(topic);
    return true;
  }

  @override
  Future<void> dispose() => stop();
}

const _twoBrokers = BeettyConfig(
  version: 2,
  clientId: 'beetty-test',
  brokers: [
    BrokerConfig(id: 'default', name: 'Default'),
    BrokerConfig(id: 'work', name: 'Work', url: 'mqtt://work:1883'),
    BrokerConfig(id: 'idle', name: 'Idle', url: 'mqtt://idle:1883'),
  ],
  topics: [
    TopicConfig(
      id: 'home',
      name: 'Home alerts',
      broker: 'default',
      filter: 'alerts/#',
      publishEnabled: true,
      publishTopic: 'alerts/beetty',
    ),
    TopicConfig(
      id: 'work',
      name: 'Work alerts',
      broker: 'work',
      filter: 'alerts/#',
      publishEnabled: true,
      publishTopic: 'alerts/beetty',
    ),
    TopicConfig(id: 'quiet', name: 'Quiet', broker: 'work', filter: 'quiet'),
  ],
);

void main() {
  late AppDatabase database;
  late List<_FakeMqtt> fakes;
  late _MemoryStorage lastStorage;

  Future<BeettyEngine> engineFor(
    BeettyConfig config, {
    NetworkMonitor? network,
    bool foreground = true,
    String? rawConfig,
  }) async {
    database = AppDatabase(NativeDatabase.memory());
    fakes = [];
    final storage = _MemoryStorage(rawConfig ?? jsonEncode(config.toJson()));
    lastStorage = storage;
    final engine = BeettyEngine(
      configStore: ConfigStore(storage),
      database: database,
      networkMonitor: network,
      foreground: foreground,
      mqttFactory: ({required onMessage, required onConnection}) {
        final fake = _FakeMqtt(
          onMessage: onMessage,
          onConnection: onConnection,
        );
        fakes.add(fake);
        return fake;
      },
    );
    await engine.initialize();
    return engine;
  }

  _FakeMqtt fakeFor(String brokerId) =>
      fakes.singleWhere((f) => f.broker?.id == brokerId);

  Future<void> settle() =>
      Future<void>.delayed(const Duration(milliseconds: 30));

  tearDown(() => database.close());

  test('one connection per broker that has topics', () async {
    final engine = await engineFor(_twoBrokers);
    await engine.start();
    expect(fakes.map((f) => f.broker!.id), ['default', 'work']);
    expect(fakeFor('default').topics.map((t) => t.id), ['home']);
    expect(fakeFor('work').topics.map((t) => t.id), ['work', 'quiet']);
    await engine.stop();
  });

  test('the same filter on two brokers routes to its own broker', () async {
    final engine = await engineFor(_twoBrokers);
    await engine.start();
    fakeFor('work').receive('alerts/door', '{"id":"42","title":"Door"}');
    await settle();
    final message = engine.state.messages.single;
    expect(message.topicLabel, 'Work alerts');
    expect(message.dedupeKey, 'b:work:id:alerts/door:42');

    fakeFor('default').receive('alerts/door', '{"id":"42","title":"Door"}');
    await settle();
    final home = engine.state.messages.firstWhere(
      (m) => m.topicLabel == 'Home alerts',
    );
    // Topics on broker "default" keep the pre-multi-broker key exactly.
    expect(home.dedupeKey, 'id:alerts/door:42');
    expect(engine.state.messages, hasLength(2));

    // A topic on another broker never matches.
    fakeFor('default').receive('quiet', 'hello');
    await settle();
    expect(engine.state.messages, hasLength(2));
    await engine.stop();
  });

  test('hash dedupe keys keep their format, prefixed off default', () async {
    final engine = await engineFor(_twoBrokers);
    await engine.start();
    fakeFor('default').receive('alerts/x', 'plain text');
    fakeFor('work').receive('alerts/x', 'plain text');
    await settle();
    final hash = sha256.convert(utf8.encode('plain text'));
    final keys = engine.state.messages.map((m) => m.dedupeKey).toSet();
    expect(
      keys.any((k) => RegExp('^hash:alerts/x:$hash:\\d+\$').hasMatch(k)),
      isTrue,
      reason: '$keys',
    );
    expect(
      keys.any((k) => RegExp('^b:work:hash:alerts/x:$hash:\\d+\$').hasMatch(k)),
      isTrue,
      reason: '$keys',
    );
    await engine.stop();
  });

  test('sending uses the topic broker and its connection state', () async {
    final engine = await engineFor(_twoBrokers);
    await engine.start();
    fakeFor('work').emit(const BeettyConnected());

    expect(await engine.sendMessage('home', 'hi'), 'Not connected to Default');
    expect(await engine.sendMessage('work', 'hi'), isNull);
    expect(fakeFor('work').published, ['alerts/beetty']);
    expect(fakeFor('default').published, isEmpty);
    await engine.stop();
  });

  test('existing send validation messages still hold', () async {
    final engine = await engineFor(_twoBrokers);
    await engine.start();
    fakeFor('work').emit(const BeettyConnected());
    expect(await engine.sendMessage('missing', 'hi'), 'Topic not found');
    expect(
      await engine.sendMessage('quiet', 'hi'),
      'Sending is not enabled for Quiet',
    );
    expect(await engine.sendMessage('work', '  '), 'Message is empty');
    await engine.stop();
  });

  test('aggregate connection is the worst active broker state', () async {
    final engine = await engineFor(_twoBrokers);
    await engine.start();
    fakeFor('default').emit(const BeettyConnected());
    fakeFor('work').emit(const BeettyReconnecting(4));
    expect(engine.state.connection, isA<BeettyReconnecting>());
    expect(engine.state.brokerConnections.keys, ['default', 'work']);
    expect(engine.state.brokerConnections['default'], isA<BeettyConnected>());
    expect(
      connectionSummaryLabel(
        engine.state.connection,
        engine.state.brokerConnections,
      ),
      '1/2 connected',
    );

    fakeFor('work').emit(const BeettyConnected());
    expect(engine.state.connection, isA<BeettyConnected>());
    expect(
      connectionSummaryLabel(
        engine.state.connection,
        engine.state.brokerConnections,
      ),
      'Connected',
    );

    await engine.stop();
    expect(engine.state.connection, isA<BeettyDisconnected>());
    expect(engine.state.brokerConnections, isEmpty);
  });

  test('one active broker reports its state exactly as before', () async {
    final engine = await engineFor(
      const BeettyConfig(
        version: 2,
        clientId: 'beetty-test',
        topics: [TopicConfig(id: 't', filter: 'a/#')],
      ),
    );
    await engine.start();
    expect(fakes, hasLength(1));
    fakes.single.emit(const BeettyReconnecting(8));
    expect(
      connectionSummaryLabel(
        engine.state.connection,
        engine.state.brokerConnections,
      ),
      'Reconnecting in 8s',
    );
    fakes.single.emit(const BeettyConnected());
    expect(engine.state.connection, isA<BeettyConnected>());
    expect(
      connectionSummaryLabel(
        engine.state.connection,
        engine.state.brokerConnections,
      ),
      'Connected',
    );
    await engine.stop();
  });

  test('updating the config drops only the affected connections', () async {
    final engine = await engineFor(_twoBrokers);
    await engine.start();
    final first = List.of(fakes);
    final next = _twoBrokers.copyWith(
      topics: _twoBrokers.topics.where((t) => t.broker == 'work').toList(),
    );
    expect(await engine.updateConfig(next), isEmpty);
    expect(fakes, hasLength(first.length), reason: 'work is unchanged');
    expect(fakeFor('default').stopped, isTrue);
    expect(fakeFor('work').stopped, isFalse);
    // Callbacks from replaced connections no longer touch the state.
    fakeFor('default').emit(const BeettyFailed('old'));
    expect(engine.state.brokerConnections.keys, ['work']);
    await engine.stop();
  });

  group('network gate', () {
    const single = BeettyConfig(
      version: 2,
      clientId: 'beetty-test',
      topics: [TopicConfig(id: 't', filter: 'a/#')],
    );
    const wifiOnly = BeettyConfig(
      version: 2,
      clientId: 'beetty-test',
      topics: [TopicConfig(id: 't', filter: 'a/#')],
      backgroundWifiOnly: true,
    );

    String label(BeettyEngine engine) => connectionSummaryLabel(
      engine.state.connection,
      engine.state.brokerConnections,
    );

    test('offline at start: no connection until the network returns', () async {
      final network = _FakeNetwork();
      final engine = await engineFor(_twoBrokers, network: network);
      network.emit(_offline);
      await settle();
      await engine.start();
      await settle();
      expect(fakes, isEmpty);
      expect(engine.state.brokerConnections.keys, ['default', 'work']);
      expect(engine.state.connection, isA<BeettyPaused>());
      expect(label(engine), 'Waiting for network');
      expect(
        connectionLabel(engine.state.connectionFor('work')),
        'Waiting for network',
      );

      network.emit(_wifi);
      await settle();
      expect(fakes.map((f) => f.broker!.id), ['default', 'work']);
      expect(engine.state.connection, isA<BeettyConnecting>());
      await engine.stop();
    });

    test(
      'losing the network stops retrying; regaining it reconnects',
      () async {
        final network = _FakeNetwork();
        final engine = await engineFor(single, network: network);
        network.emit(_wifi);
        await engine.start();
        await settle();
        final first = fakes.single..emit(const BeettyConnected());

        network.emit(_offline);
        await settle();
        expect(first.state, isA<BeettyDisconnected>());
        expect(label(engine), 'Waiting for network');
        expect(fakes, hasLength(1));

        network.emit(_wifi);
        await settle();
        expect(fakes, hasLength(2));
        expect(fakes.last.broker!.id, 'default');
        await engine.stop();
      },
    );

    test('switching networks reconnects at once', () async {
      final network = _FakeNetwork();
      final engine = await engineFor(single, network: network);
      network.emit(_wifi);
      await engine.start();
      await settle();
      fakes.single.emit(const BeettyConnected());

      network.emit(_cellular);
      await settle();
      expect(fakes, hasLength(2));
      expect(fakes.first.state, isA<BeettyDisconnected>());
      await engine.stop();
    });

    test('repeated reports of the same network change nothing', () async {
      final network = _FakeNetwork();
      final engine = await engineFor(single, network: network);
      network.emit(_wifi);
      await engine.start();
      await settle();
      fakes.single.emit(const BeettyConnected());
      network
        ..emit(_wifi)
        ..emit(_wifi);
      await settle();
      expect(fakes, hasLength(1));
      expect(engine.state.connection, isA<BeettyConnected>());
      await engine.stop();
    });

    test('Wi-Fi only: background on mobile data pauses', () async {
      final network = _FakeNetwork();
      final engine = await engineFor(wifiOnly, network: network);
      network.emit(_cellular);
      await engine.start();
      await settle();
      expect(fakes, hasLength(1), reason: 'foreground connects on any network');
      fakes.single.emit(const BeettyConnected());

      engine.setForeground(false);
      await settle();
      expect(fakes.single.state, isA<BeettyDisconnected>());
      expect(label(engine), 'Paused until Wi-Fi');

      network.emit(_wifi);
      await settle();
      expect(fakes, hasLength(2), reason: 'Wi-Fi resumes in the background');

      network.emit(_cellular);
      await settle();
      expect(fakes.last.state, isA<BeettyDisconnected>());
      expect(label(engine), 'Paused until Wi-Fi');

      engine.setForeground(true);
      await settle();
      expect(fakes, hasLength(3), reason: 'opening the app reconnects');
      await engine.stop();
    });

    test('without Wi-Fi only, backgrounding keeps the connection', () async {
      final network = _FakeNetwork();
      final engine = await engineFor(single, network: network);
      network.emit(_cellular);
      await engine.start();
      await settle();
      fakes.single.emit(const BeettyConnected());
      engine.setForeground(false);
      await settle();
      expect(fakes, hasLength(1));
      expect(engine.state.connection, isA<BeettyConnected>());
      await engine.stop();
    });

    test('turning Wi-Fi only on while in the background pauses', () async {
      final network = _FakeNetwork();
      final engine = await engineFor(single, network: network);
      network.emit(_cellular);
      await engine.start();
      await settle();
      engine.setForeground(false);
      await settle();
      await engine.updateConfig(
        engine.config.copyWith(backgroundWifiOnly: true),
      );
      await settle();
      expect(fakes.every((f) => f.state is BeettyDisconnected), isTrue);
      expect(label(engine), 'Paused until Wi-Fi');
      await engine.stop();
    });
    test(
      'a settings save racing a network switch leaves one connection',
      () async {
        final network = _FakeNetwork();
        final engine = await engineFor(single, network: network);
        network.emit(_wifi);
        await engine.start();
        await settle();
        final saving = engine.updateConfig(
          engine.config.copyWith(
            retention: const RetentionConfig(maxMessages: 10),
          ),
        );
        network.emit(_cellular);
        await saving;
        await settle();
        expect(fakes.where((f) => !f.stopped), hasLength(1));
        await engine.stop();
      },
    );

    test('stop during a network restart leaves nothing connected', () async {
      final network = _FakeNetwork();
      final engine = await engineFor(single, network: network);
      network.emit(_wifi);
      await engine.start();
      await settle();
      network.emit(_cellular);
      await engine.stop();
      await settle();
      expect(fakes.every((f) => f.stopped), isTrue);
      expect(engine.state.running, isFalse);
    });

    test('opening the app retries brokers waiting to reconnect', () async {
      final network = _FakeNetwork();
      final engine = await engineFor(single, network: network);
      network.emit(_wifi);
      await engine.start();
      await settle();
      engine.setForeground(false);
      await settle();
      engine.setForeground(true);
      await settle();
      expect(fakes.single.retries, 1);
      await engine.stop();
    });

    test('Wi-Fi only is honoured when starting in the background', () async {
      final network = _FakeNetwork();
      final engine = await engineFor(
        wifiOnly,
        network: network,
        foreground: false,
      );
      network.emit(_cellular);
      await settle();
      await engine.start();
      await settle();
      expect(fakes, isEmpty);
      expect(label(engine), 'Paused until Wi-Fi');
      await engine.stop();
    });

    test('a failed network restart is reported', () async {
      final network = _FakeNetwork();
      final engine = await engineFor(single, network: network);
      network.emit(_wifi);
      await engine.start();
      await settle();
      _FakeMqtt.failNextStart = true;
      network.emit(_cellular);
      await settle();
      expect(engine.state.error, contains('start failed'));
      await engine.stop();
    });

    test(
      'toggling Wi-Fi only in the foreground keeps the connection',
      () async {
        final network = _FakeNetwork();
        final engine = await engineFor(single, network: network);
        network.emit(_cellular);
        await engine.start();
        await settle();
        await engine.updateConfig(
          engine.config.copyWith(backgroundWifiOnly: true),
        );
        await settle();
        expect(fakes, hasLength(1));
        expect(fakes.single.stopped, isFalse);
        await engine.stop();
      },
    );
  });
  group('full review fixes', () {
    test('an unreadable config is never overwritten by defaults', () async {
      final engine = await engineFor(_twoBrokers, rawConfig: '{"brokers": [');
      expect(engine.state.error, contains('Could not read config'));
      expect(lastStorage.config, '{"brokers": [');
      await engine.updateConfig(_twoBrokers);
      expect(
        lastStorage.backup,
        '{"brokers": [',
        reason: 'saving over it keeps the unreadable original',
      );
    });

    test('a retained message re-sent later is stored once', () async {
      const config = BeettyConfig(
        version: 2,
        clientId: 'beetty-test',
        topics: [TopicConfig(id: 't', filter: 'a/#', dedupeWindowSeconds: 1)],
      );
      final engine = await engineFor(config);
      await engine.start();
      await settle();
      void retained() => fakes.single.onMessage(
        const IncomingMessage(
          broker: 'default',
          topic: 'a/status',
          payload: 'on',
          retained: true,
        ),
      );
      retained();
      await Future<void>.delayed(const Duration(milliseconds: 1100));
      retained();
      await settle();
      expect(engine.state.messages, hasLength(1));
      await engine.stop();
    });

    test('JSON payloads render templates without a schema', () async {
      const config = BeettyConfig(
        version: 2,
        clientId: 'beetty-test',
        topics: [
          TopicConfig(
            id: 't',
            name: 'Alerts',
            filter: 'alerts',
            templateTitle: 'Alert: {{level}}',
            templateBody: '{{message}}',
          ),
        ],
      );
      final engine = await engineFor(config);
      await engine.start();
      await settle();
      fakes.single.receive(
        'alerts',
        '{"id":"1","level":"high","message":"door open"}',
      );
      await settle();
      final message = engine.state.messages.single;
      expect(message.title, 'Alert: high');
      expect(message.body, 'door open');
      await engine.stop();
    });

    test('plain text is shown raw and skips templates', () async {
      const config = BeettyConfig(
        version: 2,
        clientId: 'beetty-test',
        topics: [
          TopicConfig(
            id: 't',
            name: 'Alerts',
            filter: 'alerts',
            templateTitle: 'Alert: {{level}}',
            templateBody: '{{message}}',
          ),
        ],
      );
      final engine = await engineFor(config);
      await engine.start();
      await settle();
      fakes.single.receive('alerts', 'door open');
      await settle();
      final message = engine.state.messages.single;
      expect(message.title, 'Alerts');
      expect(message.body, 'door open');
      await engine.stop();
    });

    test('editing one broker\'s topic keeps the other connections', () async {
      final engine = await engineFor(_twoBrokers);
      await engine.start();
      await settle();
      final home = fakeFor('default');
      final next = _twoBrokers.copyWith(
        topics: [
          for (final topic in _twoBrokers.topics)
            topic.id == 'quiet' ? topic.copyWith(filter: 'quieter') : topic,
        ],
      );
      await engine.updateConfig(next);
      await settle();
      expect(home.stopped, isFalse);
      expect(
        fakes.where((f) => f.broker?.id == 'work' && !f.stopped),
        hasLength(1),
      );
      await engine.stop();
    });
  });
}
