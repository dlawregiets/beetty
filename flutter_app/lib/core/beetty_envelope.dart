import 'dart:convert';

/// A message composed in a Beetty client, wrapped with the sender's client id.
///
/// The envelope is what actually travels over MQTT. Receivers unwrap
/// [message] for display/templates and use [clientId] to suppress
/// notifications for their own looped-back messages.
class BeettyEnvelope {
  const BeettyEnvelope({required this.clientId, required this.message});

  final String clientId;
  final String message;

  Map<String, dynamic> toJson() => {'clientId': clientId, 'message': message};

  /// Returns the envelope when [value] looks like one, else null.
  ///
  /// Deliberately lenient about extra properties so newer envelopes still
  /// parse on older clients.
  static BeettyEnvelope? tryParse(dynamic value) {
    if (value is! Map) return null;
    final clientId = value['clientId'];
    final message = value['message'];
    if (clientId is! String || clientId.trim().isEmpty) return null;
    if (message is! String) return null;
    return BeettyEnvelope(clientId: clientId, message: message);
  }
}

/// Builds the exact JSON payload a Beetty client publishes.
String encodeBeettyMessage({required String clientId, required String message}) {
  return jsonEncode(
    BeettyEnvelope(clientId: clientId, message: message).toJson(),
  );
}

/// Whether a received envelope was sent by this client.
///
/// Blank ids never match: an unknown sender must still notify.
bool isOwnBeettyMessage({
  required String? senderClientId,
  required String ownClientId,
}) {
  final sender = senderClientId?.trim() ?? '';
  if (sender.isEmpty || ownClientId.trim().isEmpty) return false;
  return sender == ownClientId;
}
