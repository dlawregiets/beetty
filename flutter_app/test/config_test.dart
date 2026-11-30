import 'package:beetty/core/models.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('publish topic must be concrete and match the filter', () {
    const wildcardDefault = TopicConfig(
      id: '1',
      filter: 'beetty/#',
      publishEnabled: true,
    );
    expect(BeettyConfig(topics: [wildcardDefault]).validate(), isNotEmpty);

    const concrete = TopicConfig(
      id: '2',
      filter: 'beetty/#',
      publishEnabled: true,
      publishTopic: 'beetty/share',
    );
    expect(BeettyConfig(topics: [concrete]).validate(), isEmpty);

    final outside = concrete.copyWith(publishTopic: 'other/share');
    expect(BeettyConfig(topics: [outside]).validate(), isNotEmpty);
  });

  test('empty publish topic defaults to the concrete filter', () {
    const topic = TopicConfig(
      id: '1',
      filter: 'beetty/share',
      publishEnabled: true,
    );
    expect(BeettyConfig(topics: [topic]).validate(), isEmpty);
  });

  test('browser builds require a WebSocket broker URL', () {
    const web = BeettyConfig(
      brokers: [BrokerConfig(url: 'ws://localhost:9001/mqtt')],
    );
    expect(web.validate(browser: true), isEmpty);
    expect(web.validate(), isNotEmpty);

    const native = BeettyConfig(
      brokers: [BrokerConfig(url: 'mqtt://localhost:1883')],
    );
    expect(native.validate(), isEmpty);
    expect(native.validate(browser: true), isNotEmpty);

    const invalid = BeettyConfig(
      brokers: [BrokerConfig(url: 'http://localhost')],
    );
    expect(invalid.validate(browser: true), isNotEmpty);
  });

  test('config JSON round-trips the existing format', () {
    const config = BeettyConfig(
      clientId: 'beetty-test',
      topics: [
        TopicConfig(
          id: 'share',
          name: 'Shared links',
          filter: 'beetty/share',
          qos: 1,
          dedupeIdPath: '',
          dedupeWindowSeconds: 2,
          notify: true,
          showRawPayload: true,
          publishEnabled: true,
        ),
      ],
    );
    final decoded = BeettyConfig.fromJson(config.toJson());
    expect(decoded.clientId, 'beetty-test');
    expect(decoded.topics.single.filter, 'beetty/share');
    expect(decoded.topics.single.notify, isTrue);
    expect(decoded.topics.single.showRawPayload, isTrue);
    expect(decoded.topics.single.publishEnabled, isTrue);
  });

  test('topics hide the raw payload unless opted in', () {
    const hidden = TopicConfig(id: 'a', filter: 'beetty/a');
    expect(hidden.showRawPayload, isFalse);
    expect(TopicConfig.fromJson(hidden.toJson()).showRawPayload, isFalse);
    expect(hidden.copyWith(showRawPayload: true).showRawPayload, isTrue);
  });

  test('new brokers default to a keepalive under common NAT timeouts', () {
    expect(defaultKeepAliveSeconds, 90);
    expect(const BrokerConfig().keepAliveSeconds, 90);
    expect(BrokerConfig.fromJson(const {'id': 'a'}).keepAliveSeconds, 90);
  });

  test('a stored keepalive is kept as is', () {
    final broker = BrokerConfig.fromJson(const {
      'id': 'a',
      'keepAliveSeconds': 60,
    });
    expect(broker.keepAliveSeconds, 60);
    expect(broker.toJson()['keepAliveSeconds'], 60);
  });

  test('background Wi-Fi only defaults off and round-trips', () {
    expect(const BeettyConfig().backgroundWifiOnly, isFalse);
    expect(
      BeettyConfig.fromJson(const {'version': 2}).backgroundWifiOnly,
      isFalse,
    );
    final on = const BeettyConfig().copyWith(backgroundWifiOnly: true);
    expect(on.toJson()['backgroundWifiOnly'], isTrue);
    expect(BeettyConfig.fromJson(on.toJson()).backgroundWifiOnly, isTrue);
    expect(on.copyWith().backgroundWifiOnly, isTrue);
  });
}
