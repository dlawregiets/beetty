/// Broker URLs are platform-specific: native builds speak MQTT over TCP,
/// while browsers can only open MQTT over WebSockets.
const _nativeSchemes = {'mqtt', 'mqtts'};
const _webSchemes = {'ws', 'wss'};

String defaultBrokerUrl({required bool browser}) {
  return browser ? 'ws://localhost:9001/mqtt' : 'mqtt://localhost:1883';
}

/// Returns a user-facing validation error for [value], or `null` when valid.
String? brokerUrlError(String value, {required bool browser}) {
  final trimmed = value.trim();
  if (trimmed.isEmpty) return 'Broker URL is required';
  final uri = Uri.tryParse(trimmed);
  if (uri == null || uri.host.isEmpty) return 'Broker URL is invalid';
  final allowed = browser ? _webSchemes : _nativeSchemes;
  if (!allowed.contains(uri.scheme)) {
    return browser
        ? 'Browser builds need a WebSocket broker URL (ws:// or wss://)'
        : 'Broker URL must start with mqtt:// or mqtts://';
  }
  return null;
}

int brokerPort(Uri uri) {
  if (uri.hasPort) return uri.port;
  return switch (uri.scheme) {
    'mqtts' => 8883,
    'wss' => 443,
    'ws' => 80,
    _ => 1883,
  };
}
