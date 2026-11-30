import 'package:beetty/core/models.dart';
import 'package:beetty/services/mqtt_service.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('reconnects default to a persistent session (cleanStart=false)', () {
    final message = buildConnectMessage(
      clientId: 'beetty-test-client',
      cleanSession: false,
    );
    expect(message.payload.clientIdentifier, 'beetty-test-client');
    expect(message.variableHeader!.connectFlags.cleanStart, isFalse);
  });

  test('an explicit clean session still starts clean', () {
    final message = buildConnectMessage(
      clientId: 'beetty-test-client',
      cleanSession: true,
    );
    expect(message.payload.clientIdentifier, 'beetty-test-client');
    expect(message.variableHeader!.connectFlags.cleanStart, isTrue);
  });

  test('reconnect delays double from 1s and cap at 5 minutes', () {
    expect(
      [
        for (var attempt = 0; attempt < 12; attempt++)
          reconnectDelaySeconds(attempt),
      ],
      [1, 2, 4, 8, 16, 32, 64, 128, 256, 300, 300, 300],
    );
    expect(reconnectDelaySeconds(1000), 300);
  });

  test('a failed connect advances the backoff once and says why', () async {
    final states = <BeettyConnectionState>[];
    final service = MqttService(onMessage: (_) {}, onConnection: states.add);
    await service.start(
      const BrokerConfig(id: 'x', url: 'mqtt://127.0.0.1:1'),
      'beetty-test',
      const [TopicConfig(id: 't', filter: 'a/#')],
    );
    await service.stop();
    final retries = states.whereType<BeettyReconnecting>().toList();
    expect(retries, hasLength(1));
    expect(retries.single.nextDelaySeconds, 1);
    expect(retries.single.reason, isNotNull);
  });
}
