import 'package:flutter/services.dart';

import '../core/platform.dart';

class ShareService {
  const ShareService._();

  static const _channel = MethodChannel('beetty/share');

  static bool get _isAndroid => isAndroidApp;

  static Future<String?> getInitialSharedText() async {
    if (!_isAndroid) return null;
    try {
      return await _channel.invokeMethod<String>('getInitialSharedText');
    } catch (_) {
      return null;
    }
  }

  static void listen(void Function(String text) onText) {
    if (!_isAndroid) return;
    _channel.setMethodCallHandler((call) async {
      if (call.method == 'sharedText') {
        final text = call.arguments as String?;
        final trimmed = text?.trim();
        if (trimmed != null && trimmed.isNotEmpty) onText(trimmed);
      }
    });
  }
}
