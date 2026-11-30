import 'dart:convert';
import 'dart:io';

import 'package:beetty/core/config_store.dart';
import 'package:beetty/core/key_value_storage.dart';
import 'package:beetty/core/platform_storage.dart';
import 'package:flutter_test/flutter_test.dart';

/// Browser storage with a plain map standing in for `window.localStorage`.
class _MapStorage extends KeyValueBeettyStorage {
  final Map<String, String> items = {};

  @override
  String? getItem(String key) => items[key];

  @override
  void setItem(String key, String value) => items[key] = value;
}

final _v1 = File('../testdata/config/v1.json').readAsStringSync();

void main() {
  group('native storage', () {
    late Directory dir;

    setUp(() => dir = Directory.systemTemp.createTempSync('beetty-store'));
    tearDown(() => dir.deleteSync(recursive: true));

    test('a v1 config is backed up once, then saved as v2', () async {
      final storage = FileBeettyStorage(dir);
      final configFile = File('${dir.path}/config.json')
        ..writeAsStringSync(_v1);
      final backup = File('${dir.path}/config.v1.json');

      final store = ConfigStore(storage);
      final config = await store.load();
      expect(config.brokers.single.id, 'default');
      expect(backup.existsSync(), isFalse, reason: 'written before save');
      await store.save(config);

      expect(backup.readAsStringSync(), _v1);
      final saved = jsonDecode(configFile.readAsStringSync()) as Map;
      expect(saved['version'], 2);
      expect(saved.containsKey('broker'), isFalse);
      expect((saved['brokers'] as List).single['id'], 'default');

      // A later v1 file never overwrites the first backup.
      configFile.writeAsStringSync(_v1.replaceAll('secret', 'other'));
      final again = ConfigStore(storage);
      await again.save(await again.load());
      expect(backup.readAsStringSync(), _v1);
    });

    test('a v2 config writes no backup', () async {
      final storage = FileBeettyStorage(dir);
      File('${dir.path}/config.json').writeAsStringSync(
        File('../testdata/config/v2.json').readAsStringSync(),
      );
      final store = ConfigStore(storage);
      final config = await store.load();
      await store.save(config);
      expect(config.brokers.map((b) => b.id), ['home', 'work']);
      expect(File('${dir.path}/config.v1.json').existsSync(), isFalse);
    });

    test('a brand-new config has one default broker', () async {
      final config = await ConfigStore(FileBeettyStorage(dir)).load();
      expect(config.version, 2);
      final broker = config.brokers.single;
      expect(broker.id, 'default');
      expect(broker.name, 'Default');
      expect(broker.url, 'mqtt://localhost:1883');
      expect(config.clientId, startsWith('beetty-'));
    });
  });

  test('browser storage keeps the v1 backup under beetty.config.v1', () async {
    final storage = _MapStorage()..items['beetty.config'] = _v1;
    final store = ConfigStore(storage);
    await store.save(await store.load());
    expect(storage.items['beetty.config.v1'], _v1);
    final saved = jsonDecode(storage.items['beetty.config']!) as Map;
    expect(saved['version'], 2);

    storage.items['beetty.config'] = _v1.replaceAll('secret', 'other');
    final again = ConfigStore(storage);
    await again.save(await again.load());
    expect(storage.items['beetty.config.v1'], _v1);
  });
}
