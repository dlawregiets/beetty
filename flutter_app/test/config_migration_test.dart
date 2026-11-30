import 'dart:convert';
import 'dart:io';

import 'package:beetty/core/models.dart';
import 'package:flutter_test/flutter_test.dart';

Map<String, dynamic> _fixture(String name) {
  final text = File('../testdata/config/$name').readAsStringSync();
  return (jsonDecode(text) as Map).cast<String, dynamic>();
}

void main() {
  group('shared fixtures', () {
    test('v1.json migrates to the same config as v1-migrated.json', () {
      final v1 = _fixture('v1.json');
      final expected = _fixture('v1-migrated.json');
      expect(BeettyConfig.needsMigration(v1), isTrue);
      expect(BeettyConfig.needsMigration(expected), isFalse);

      final migrated = BeettyConfig.fromJson(v1);
      expect(migrated.version, 2);
      expect(migrated.brokers, hasLength(1));
      final broker = migrated.brokers.single;
      expect(broker.id, 'default');
      expect(broker.name, 'Default');
      expect(broker.url, 'mqtt://broker.local:1883');
      expect(broker.username, 'beetty');
      expect(broker.password, 'secret');
      expect(broker.keepAliveSeconds, 30);
      expect(broker.cleanSession, isFalse);
      expect(migrated.topics.map((t) => t.broker), ['default', 'default']);

      final json = migrated.toJson();
      expect(json.containsKey('broker'), isFalse);
      expect(json, BeettyConfig.fromJson(expected).toJson());
      // The brokers list is written exactly as the shared contract shows it.
      expect(json['brokers'], expected['brokers']);
    });

    test('v2.json round-trips without a top-level broker key', () {
      final v2 = _fixture('v2.json');
      final config = BeettyConfig.fromJson(v2);
      final json = config.toJson();
      expect(json.containsKey('broker'), isFalse);
      expect(json['version'], 2);
      expect(json['brokers'], v2['brokers']);
      expect(config.topics.map((t) => t.broker), ['home', 'work']);
      expect(BeettyConfig.fromJson(json).toJson(), json);
      // Topic fields present in the fixture survive unchanged.
      final topics = json['topics'] as List;
      final fixtureTopics = v2['topics'] as List;
      for (var i = 0; i < topics.length; i++) {
        final written = topics[i] as Map;
        (fixtureTopics[i] as Map).forEach((key, value) {
          expect(written[key], value, reason: 'topic $i field $key');
        });
      }
      expect(config.validate(), isEmpty);
    });
  });

  group('migration rules', () {
    test('brokers wins over broker when both are present', () {
      final config = BeettyConfig.fromJson({
        'version': 2,
        'broker': {'url': 'mqtt://old:1883'},
        'brokers': [
          {'id': 'home', 'url': 'mqtt://new:1883'},
        ],
        'topics': [
          {'id': 't', 'filter': 'a/#', 'broker': 'home'},
        ],
      });
      expect(config.brokers.single.id, 'home');
      expect(config.brokers.single.url, 'mqtt://new:1883');
      expect(config.toJson().containsKey('broker'), isFalse);
    });

    test('a v2 topic with a missing or empty broker gets the first broker', () {
      final config = BeettyConfig.fromJson({
        'version': 2,
        'brokers': [
          {'id': 'home', 'url': 'mqtt://home:1883'},
          {'id': 'work', 'url': 'mqtt://work:1883'},
        ],
        'topics': [
          {'id': 'a', 'filter': 'a/#'},
          {'id': 'b', 'filter': 'b/#', 'broker': ''},
          {'id': 'c', 'filter': 'c/#', 'broker': 'work'},
        ],
      });
      expect(config.topics.map((t) => t.broker), ['home', 'home', 'work']);
    });

    test('a v1 config without a broker gets the default broker', () {
      final config = BeettyConfig.fromJson({
        'version': 1,
        'topics': [
          {'id': 'a', 'filter': 'a/#'},
        ],
      });
      expect(config.version, 2);
      expect(config.brokers.single.id, 'default');
      expect(config.brokers.single.name, 'Default');
      expect(config.brokers.single.url, 'mqtt://localhost:1883');
      expect(config.brokers.single.keepAliveSeconds, defaultKeepAliveSeconds);
      expect(config.topics.single.broker, 'default');
    });
  });

  group('validation', () {
    const home = BrokerConfig(id: 'home', name: 'Home');
    const work = BrokerConfig(
      id: 'work',
      name: 'Work',
      url: 'mqtt://work.example.com:1883',
    );

    test('at least one broker is required', () {
      expect(
        const BeettyConfig(brokers: []).validate(),
        contains('At least one broker is required'),
      );
    });

    test('broker ids must be non-empty and unique', () {
      final errors = const BeettyConfig(
        brokers: [
          home,
          BrokerConfig(id: 'home', name: 'Again'),
          BrokerConfig(id: ' ', name: 'Blank'),
        ],
      ).validate();
      expect(errors, contains('Broker 2 (Again): duplicate id "home"'));
      expect(errors, contains('Broker 3 (Blank): missing id'));
    });

    test('broker URL errors name the broker', () {
      final errors = BeettyConfig(
        brokers: [
          home,
          work.copyWith(url: 'http://work'),
        ],
      ).validate();
      expect(errors, [
        'Broker 2 (Work): Broker URL must start with mqtt:// or mqtts://',
      ]);
      final browser = const BeettyConfig(brokers: [home]).validate(browser: true);
      expect(browser, [
        'Broker 1 (Home): Browser builds need a WebSocket broker URL '
            '(ws:// or wss://)',
      ]);
    });

    test('a topic must name an existing broker', () {
      final errors = const BeettyConfig(
        brokers: [home, work],
        topics: [
          TopicConfig(id: 'a', filter: 'a/#', broker: 'work'),
          TopicConfig(id: 'b', filter: 'b/#', broker: 'nope'),
        ],
      ).validate();
      expect(errors, ['Topic 2: unknown broker "nope"']);
    });
  });

  test('display name falls back to the URL host, then the id', () {
    expect(const BrokerConfig(id: 'x', name: 'Home').displayName, 'Home');
    expect(
      const BrokerConfig(
        id: 'x',
        url: 'mqtts://mqtt.example.com:8883',
      ).displayName,
      'mqtt.example.com',
    );
    expect(const BrokerConfig(id: 'x', url: '').displayName, 'x');
  });

  test('new broker ids are unique slugs of the name', () {
    expect(uniqueBrokerId('Home Lab', const []), 'home-lab');
    expect(uniqueBrokerId('Home Lab', const ['home-lab']), 'home-lab-2');
    expect(
      uniqueBrokerId('Home  Lab!', const ['home-lab', 'home-lab-2']),
      'home-lab-3',
    );
    expect(uniqueBrokerId('  ', const []), 'broker');
    expect(uniqueBrokerId('', const ['broker']), 'broker-2');
  });
}
