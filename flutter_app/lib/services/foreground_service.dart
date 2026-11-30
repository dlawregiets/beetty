import 'package:flutter/services.dart';

import '../core/platform.dart';

class AndroidForegroundService {
  const AndroidForegroundService._();

  static const _channel = MethodChannel('beetty/service');

  static bool get _isAndroid => isAndroidApp;

  static Future<void> start(String text) async {
    if (!_isAndroid) return;
    try {
      await _channel.invokeMethod<void>('start', {'text': text});
    } catch (_) {
      // The service is best-effort; the app still works without it.
    }
  }

  static Future<void> update(String text) async {
    if (!_isAndroid) return;
    try {
      await _channel.invokeMethod<void>('update', {'text': text});
    } catch (_) {}
  }

  static Future<void> stop() async {
    if (!_isAndroid) return;
    try {
      await _channel.invokeMethod<void>('stop');
    } catch (_) {}
  }
}
