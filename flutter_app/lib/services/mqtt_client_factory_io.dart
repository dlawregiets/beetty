import 'package:mqtt_client/mqtt_client.dart';
import 'package:mqtt_client/mqtt_server_client.dart';

MqttClient createBeettyMqttClient(Uri uri, String clientId) {
  final port = uri.hasPort ? uri.port : (uri.scheme == 'mqtts' ? 8883 : 1883);
  final client = MqttServerClient.withPort(uri.host, clientId, port);
  client.secure = uri.scheme == 'mqtts';
  return client;
}
