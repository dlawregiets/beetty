import 'storage.dart';

const webConfigKey = 'beetty.config';
const webConfigBackupKey = 'beetty.config.v1';

/// [BeettyStorage] over a string key-value store such as browser local
/// storage. Subclasses supply [getItem] and [setItem].
abstract class KeyValueBeettyStorage implements BeettyStorage {
  String? getItem(String key);

  void setItem(String key, String value);

  @override
  Future<String?> readConfig() async => getItem(webConfigKey);

  @override
  Future<void> writeConfig(String contents) async =>
      setItem(webConfigKey, contents);

  @override
  Future<String?> readConfigBackup() async => getItem(webConfigBackupKey);

  @override
  Future<void> writeConfigBackup(String contents) async =>
      setItem(webConfigBackupKey, contents);
}
