import 'dart:convert';

import 'package:beetty/core/formatting.dart';
import 'package:beetty/core/models.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('short bodies pass through untouched', () {
    const body = 'Hello, https://example.com';
    final result = truncateBodyForDisplay(body);
    expect(result.text, body);
    expect(result.truncated, isFalse);
  });

  test('bodies at exactly the limit are not cut', () {
    final body = 'a' * maxDisplayBodyBytes;
    final result = truncateBodyForDisplay(body);
    expect(result.text, body);
    expect(result.truncated, isFalse);
  });

  test('long bodies are capped at 100 KB', () {
    final body = 'a' * (maxDisplayBodyBytes + 1000);
    final result = truncateBodyForDisplay(body);
    expect(utf8.encode(result.text).length, maxDisplayBodyBytes);
    expect(result.truncated, isTrue);
  });

  test('a cut landing mid-character stays valid text', () {
    // Each emoji is 4 UTF-8 bytes; padding to maxBytes - 2 lands the cut
    // inside one. allowMalformed must turn the fragment into U+FFFD rather
    // than throwing or emitting a lone surrogate.
    final body = '${'x' * (maxDisplayBodyBytes - 2)}😀';
    final result = truncateBodyForDisplay(body);
    // A replacement character (3 bytes) for the 2-byte fragment can push a
    // byte or two past the cap; the point is boundedness, not exactness.
    expect(
      utf8.encode(result.text).length,
      lessThanOrEqualTo(maxDisplayBodyBytes + 8),
    );
    expect(result.truncated, isTrue);
    expect(result.text, contains('�'));
    expect(result.text.endsWith('�'), isTrue);
  });

  test('empty body is untouched', () {
    final result = truncateBodyForDisplay('');
    expect(result.text, isEmpty);
    expect(result.truncated, isFalse);
  });

  test('settings status shows the broker URL with one broker', () {
    const config = BeettyConfig(
      brokers: [BrokerConfig(id: 'default', url: 'mqtt://host:1883')],
    );
    expect(brokerStatusText(config), 'Broker mqtt://host:1883');
  });

  test('settings status counts several brokers', () {
    const config = BeettyConfig(
      brokers: [
        BrokerConfig(id: 'a'),
        BrokerConfig(id: 'b'),
      ],
    );
    expect(brokerStatusText(config), '2 brokers');
  });

  test('connection summary counts brokers only when several are down', () {
    expect(
      connectionSummaryLabel(const BeettyReconnecting(4), const {
        'a': BeettyConnected(),
        'b': BeettyReconnecting(4),
        'c': BeettyFailed('x'),
      }),
      '1/3 connected',
    );
    expect(
      connectionSummaryLabel(const BeettyConnected(), const {
        'a': BeettyConnected(),
        'b': BeettyConnected(),
      }),
      'Connected',
    );
    expect(
      connectionSummaryLabel(const BeettyFailed('boom'), const {
        'a': BeettyFailed('boom'),
      }),
      'Error: boom',
    );
    expect(
      connectionSummaryLabel(const BeettyDisconnected(), const {}),
      'Disconnected',
    );
  });

  test('aggregate state is connected only when every broker is', () {
    expect(aggregateConnectionState(const []), isA<BeettyDisconnected>());
    expect(
      aggregateConnectionState(const [BeettyConnected(), BeettyConnected()]),
      isA<BeettyConnected>(),
    );
    expect(
      aggregateConnectionState(const [BeettyConnected(), BeettyConnecting()]),
      isA<BeettyConnecting>(),
    );
    expect(
      aggregateConnectionState(const [
        BeettyConnecting(),
        BeettyFailed('x'),
        BeettyReconnecting(2),
      ]),
      isA<BeettyFailed>(),
    );
  });

  test('a paused connection says why, with one broker or several', () {
    const waiting = BeettyPaused('Waiting for network');
    expect(connectionLabel(waiting), 'Waiting for network');
    expect(
      connectionSummaryLabel(waiting, const {'a': waiting, 'b': waiting}),
      'Waiting for network',
    );
    expect(
      aggregateConnectionState(const [BeettyConnected(), waiting]),
      isA<BeettyPaused>(),
    );
  });
}
