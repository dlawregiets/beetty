import 'package:beetty/core/formatting.dart';
import 'package:beetty/core/models.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('reconnecting shows why the last attempt failed', () {
    expect(
      connectionLabel(const BeettyReconnecting(4, reason: 'not authorized')),
      'Reconnecting in 4s (not authorized)',
    );
    expect(connectionLabel(const BeettyReconnecting(4)), 'Reconnecting in 4s');
  });

  test('a refused subscription shows on a connected broker', () {
    expect(
      connectionLabel(const BeettyConnected(warning: 'a/# refused')),
      'Connected (a/# refused)',
    );
  });

  test('invalid MQTT topic filters are rejected', () {
    for (final filter in ['a/#/b', 'a#', 'a+/b', '#/x']) {
      final config = BeettyConfig(
        topics: [TopicConfig(id: 't', filter: filter)],
      );
      expect(
        config.validate(browser: false).join(),
        contains('not a valid MQTT topic filter'),
        reason: filter,
      );
    }
    for (final filter in ['a/#', '+/b', '#', 'a/+/c']) {
      final config = BeettyConfig(
        topics: [TopicConfig(id: 't', filter: filter)],
      );
      expect(config.validate(browser: false), isEmpty, reason: filter);
    }
  });
}
