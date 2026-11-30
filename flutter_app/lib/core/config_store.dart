import 'dart:convert';

import 'package:flutter/foundation.dart';

import 'broker_url.dart';
import 'models.dart';
import 'storage.dart';

class ConfigStore {
  ConfigStore(this.storage);

  final BeettyStorage storage;
  String? lastError;

  /// The original text of a version-1 config read by [load], kept as a
  /// backup before the migrated config is first saved.
  String? _pendingBackup;

  /// Whether the last [load] could not read the saved config. Its defaults
  /// must not be saved on their own (see [BeettyEngine.initialize]).
  bool get loadFailed => _unreadable != null;
  String? _unreadable;

  Future<BeettyConfig> load() async {
    lastError = null;
    _pendingBackup = null;
    _unreadable = null;
    String? text;
    try {
      text = await storage.readConfig();
      if (text == null || text.trim().isEmpty) {
        return _defaultConfig();
      }
      final json = jsonDecode(text);
      if (json is! Map) {
        throw const FormatException('Config root must be an object');
      }
      final map = json.cast<String, dynamic>();
      if (BeettyConfig.needsMigration(map)) _pendingBackup = text;
      return BeettyConfig.fromJson(map);
    } catch (error) {
      lastError = 'Could not read config: $error';
      // Keep the unreadable text: it is backed up before anything replaces
      // it, so brokers, topics and passwords can be recovered by hand.
      _unreadable = text ?? '';
      return _defaultConfig();
    }
  }

  Future<void> save(BeettyConfig config) async {
    final unreadable = _unreadable;
    if (unreadable != null && unreadable.trim().isNotEmpty) {
      await storage.writeConfigBackup(unreadable);
    }
    _unreadable = null;
    final backup = _pendingBackup;
    if (backup != null) {
      // Never overwrite an earlier backup: it holds the first original.
      if (await storage.readConfigBackup() == null) {
        await storage.writeConfigBackup(backup);
      }
      _pendingBackup = null;
    }
    const encoder = JsonEncoder.withIndent('  ');
    await storage.writeConfig(encoder.convert(config.toJson()));
  }

  BeettyConfig ensureClientId(BeettyConfig config) {
    if (config.clientId.trim().isNotEmpty) return config;
    return config.copyWith(clientId: newClientId());
  }

  BeettyConfig _defaultConfig() {
    return BeettyConfig(
      clientId: newClientId(),
      brokers: [
        BrokerConfig(
          id: defaultBrokerId,
          name: 'Default',
          url: defaultBrokerUrl(browser: kIsWeb),
        ),
      ],
    );
  }
}
