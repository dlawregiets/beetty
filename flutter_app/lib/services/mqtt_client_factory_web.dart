import 'package:mqtt_client/mqtt_browser_client.dart';
import 'package:mqtt_client/mqtt_client.dart';

MqttClient createBeettyMqttClient(Uri uri, String clientId) {
  final port = uri.hasPort ? uri.port : (uri.scheme == 'wss' ? 443 : 80);
  final endpoint = uri.replace(port: port);
  final client = MqttBrowserClient.withPort(
    endpoint.toString(),
    clientId,
    port,
  );
  client.websocketProtocols = MqttClientConstants.protocolsSingleDefault;
  return client;
}
