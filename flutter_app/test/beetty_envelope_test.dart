import 'dart:convert';

import 'package:beetty/core/beetty_envelope.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('sent text is wrapped with the sender client id', () {
    final payload = encodeBeettyMessage(
      clientId: 'beetty-abc123',
      message: 'https://example.com/shared-link',
    );
    final decoded = jsonDecode(payload) as Map<String, dynamic>;
    expect(decoded['clientId'], 'beetty-abc123');
    expect(decoded['message'], 'https://example.com/shared-link');
    expect(BeettyEnvelope.tryParse(decoded)?.message, decoded['message']);
  });

  test('envelope parsing tolerates extra properties, rejects bad shapes', () {
    expect(
      BeettyEnvelope.tryParse({'clientId': 'beetty-a', 'message': 'hi', 'v': 2})
          ?.clientId,
      'beetty-a',
    );
    expect(BeettyEnvelope.tryParse('just text'), isNull);
    expect(BeettyEnvelope.tryParse(['beetty-a']), isNull);
    expect(BeettyEnvelope.tryParse({'message': 'hi'}), isNull);
    expect(BeettyEnvelope.tryParse({'clientId': '  ', 'message': 'hi'}), isNull);
    expect(BeettyEnvelope.tryParse({'clientId': 'beetty-a'}), isNull);
    expect(
      BeettyEnvelope.tryParse({'clientId': 'beetty-a', 'message': 42}),
      isNull,
    );
  });

  test('only an exact non-blank sender match counts as own message', () {
    expect(
      isOwnBeettyMessage(senderClientId: 'beetty-a', ownClientId: 'beetty-a'),
      isTrue,
    );
    expect(
      isOwnBeettyMessage(senderClientId: 'beetty-a', ownClientId: 'beetty-b'),
      isFalse,
    );
    expect(
      isOwnBeettyMessage(senderClientId: null, ownClientId: 'beetty-a'),
      isFalse,
    );
    expect(
      isOwnBeettyMessage(senderClientId: ' ', ownClientId: 'beetty-a'),
      isFalse,
    );
    expect(
      isOwnBeettyMessage(senderClientId: 'beetty-a', ownClientId: ''),
      isFalse,
    );
  });
}
