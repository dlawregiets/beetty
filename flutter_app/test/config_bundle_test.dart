import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:beetty/core/config_bundle.dart';
import 'package:beetty/core/models.dart';
import 'package:archive/archive.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('round-trips a config and strips secrets', () async {
    final codec = ConfigBundleCodec();
    final config = BeettyConfig(
      clientId: 'should-not-export',
      brokers: const [
        BrokerConfig(id: 'default', password: 'secret'),
        BrokerConfig(
          id: 'work',
          url: 'mqtt://work:1883',
          password: 'other-secret',
        ),
      ],
      topics: const [
        TopicConfig(
          id: 't1',
          name: 'Custom',
          filter: 'custom/#',
          templateTitle: '{{title}}',
        ),
      ],
    );

    final bytes = await codec.export(config);
    expect(bytes, isNotEmpty);
    final exportedJson = jsonDecode(
      utf8.decode(
        ZipDecoder().decodeBytes(bytes).findFile('config.json')!.content,
      ),
    ) as Map;
    expect(exportedJson.containsKey('broker'), isFalse);
    expect((exportedJson['brokers'] as List).map((b) => b['password']), [
      '',
      '',
    ]);

    final imported = await codec.import(bytes);
    expect(imported.error, isNull);
    final importedConfig = imported.config!;
    expect(importedConfig.clientId, isEmpty);
    expect(importedConfig.brokers.map((b) => b.id), ['default', 'work']);
    expect(importedConfig.brokers.map((b) => b.password), ['', '']);
    expect(importedConfig.topics.single.templateTitle, '{{title}}');
  });

  test('importing a v1 bundle migrates it', () async {
    final codec = ConfigBundleCodec();
    final v1 = File('../testdata/config/v1.json').readAsBytesSync();
    final archive = Archive()
      ..addFile(ArchiveFile('config.json', v1.length, v1));
    final result = await codec.import(
      Uint8List.fromList(ZipEncoder().encodeBytes(archive)),
    );
    expect(result.error, isNull);
    final config = result.config!;
    expect(config.version, 2);
    final broker = config.brokers.single;
    expect(broker.id, 'default');
    expect(broker.name, 'Default');
    expect(broker.url, 'mqtt://broker.local:1883');
    expect(broker.password, isEmpty);
    expect(config.topics.map((t) => t.broker), ['default', 'default']);
  });

  test('rejects a missing config entry', () async {
    final codec = ConfigBundleCodec();
    final result = await codec.import(
      Uint8List.fromList('not a zip'.codeUnits),
    );
    expect(result.error, isNotNull);
  });
}
