import 'dart:convert';
import 'dart:typed_data';

import 'package:archive/archive.dart';
import 'package:flutter/foundation.dart' show kIsWeb;

import 'models.dart';

class ConfigImportResult {
  const ConfigImportResult({this.config, this.error});

  final BeettyConfig? config;
  final String? error;
}

class ConfigBundleCodec {
  Future<Uint8List> export(BeettyConfig config) async {
    final exported = config.copyWith(
      clientId: '',
      brokers: [
        for (final broker in config.brokers) broker.copyWith(password: ''),
      ],
    );
    const encoder = JsonEncoder.withIndent('  ');
    final configBytes = utf8.encode(encoder.convert(exported.toJson()));
    final archive = Archive()
      ..addFile(ArchiveFile('config.json', configBytes.length, configBytes));
    return ZipEncoder().encodeBytes(archive);
  }

  Future<ConfigImportResult> import(Uint8List bytes) async {
    try {
      final archive = ZipDecoder().decodeBytes(bytes);
      Uint8List? configBytes;
      for (final file in archive) {
        if (file.isFile && file.name == 'config.json') {
          configBytes = file.content;
          break;
        }
      }
      if (configBytes == null) {
        return const ConfigImportResult(
          error: 'The bundle does not contain config.json',
        );
      }
      final json = jsonDecode(utf8.decode(configBytes));
      if (json is! Map) {
        return const ConfigImportResult(error: 'Invalid config.json');
      }
      final config = BeettyConfig.fromJson(json.cast<String, dynamic>());
      final imported = config.copyWith(
        clientId: '',
        brokers: [
          for (final broker in config.brokers) broker.copyWith(password: ''),
        ],
      );
      final errors = imported.validate(browser: kIsWeb);
      if (errors.isNotEmpty) {
        return ConfigImportResult(error: errors.join('\n'));
      }
      return ConfigImportResult(config: imported);
    } catch (error) {
      return ConfigImportResult(error: 'Could not import config: $error');
    }
  }
}
