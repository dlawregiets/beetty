import 'package:web/web.dart' as web;

import 'key_value_storage.dart';
import 'storage.dart';

/// Stores the config in browser local storage.
///
/// A small in-memory mirror keeps the app usable when storage is unavailable
/// (for example in a locked-down private window).
class BrowserBeettyStorage extends KeyValueBeettyStorage {
  BrowserBeettyStorage() {
    try {
      _storage = web.window.localStorage;
    } catch (_) {
      _storage = null;
    }
  }

  web.Storage? _storage;
  final Map<String, String> _memory = {};

  @override
  String? getItem(String key) {
    final memory = _memory[key];
    if (memory != null) return memory;
    try {
      return _storage?.getItem(key);
    } catch (_) {
      return null;
    }
  }

  @override
  void setItem(String key, String value) {
    _memory[key] = value;
    try {
      _storage?.setItem(key, value);
    } catch (_) {
      // Keep the in-memory copy.
    }
  }
}

Future<BeettyStorage> createBeettyStorage() async => BrowserBeettyStorage();
