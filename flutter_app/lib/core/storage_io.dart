import 'dart:io';

import 'package:path/path.dart' as p;
import 'package:path_provider/path_provider.dart';

import 'storage.dart';

class FileBeettyStorage implements BeettyStorage {
  FileBeettyStorage(this.dataDirectory);

  final Directory dataDirectory;

  File get configFile => File(p.join(dataDirectory.path, 'config.json'));

  File get configBackupFile =>
      File(p.join(dataDirectory.path, 'config.v1.json'));

  @override
  Future<String?> readConfig() async {
    if (!await configFile.exists()) return null;
    return configFile.readAsString();
  }

  @override
  Future<void> writeConfig(String contents) async {
    await dataDirectory.create(recursive: true);
    await configFile.writeAsString(contents);
  }

  @override
  Future<String?> readConfigBackup() async {
    if (!await configBackupFile.exists()) return null;
    return configBackupFile.readAsString();
  }

  @override
  Future<void> writeConfigBackup(String contents) async {
    await dataDirectory.create(recursive: true);
    await configBackupFile.writeAsString(contents);
  }
}

Future<BeettyStorage> createBeettyStorage() async {
  return FileBeettyStorage(await beettyDataDirectory());
}

Future<Directory> beettyDataDirectory() async {
  if (Platform.isMacOS) {
    final home = Platform.environment['HOME'];
    if (home != null && home.isNotEmpty) {
      final directory = Directory(
        p.join(home, 'Library', 'Application Support', 'Beetty'),
      );
      await directory.create(recursive: true);
      return directory;
    }
  }
  final directory = await getApplicationSupportDirectory();
  await directory.create(recursive: true);
  return directory;
}

Future<File> beettyDatabaseFile() async {
  if (Platform.isAndroid) {
    final support = await getApplicationSupportDirectory();
    final dbDir = Directory(p.join(support.parent.path, 'databases'));
    await dbDir.create(recursive: true);
    return File(p.join(dbDir.path, 'beetty.db'));
  }
  final directory = await beettyDataDirectory();
  return File(p.join(directory.path, 'beetty.db'));
}
