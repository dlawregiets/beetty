import 'dart:io';

import 'package:drift/native.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_local_notifications/flutter_local_notifications.dart';
import 'package:path/path.dart' as p;

import '../data/database.dart';

/// Runs in the notification plugin's background isolate when the user taps
/// the "Dismiss" notification action. The action is Android-only.
@pragma('vm:entry-point')
Future<void> notificationTapBackground(NotificationResponse response) async {
  if (response.actionId != 'dismiss') return;
  final messageId = response.payload;
  if (messageId == null || messageId.isEmpty) return;
  WidgetsFlutterBinding.ensureInitialized();

  final file = _databaseFile();
  if (!await file.exists()) return;
  final database = AppDatabase(NativeDatabase.createInBackground(file));
  try {
    await database.dismiss(messageId);
  } finally {
    await database.close();
  }
}

/// The background engine has no path_provider plugin, so this path must come
/// from dart:io. `Directory.systemTemp` is the app's cache directory; its
/// parent is the app data directory, which carries the `.debug` suffix.
File _databaseFile() {
  if (Platform.isAndroid) {
    return File(
      p.join(Directory.systemTemp.parent.path, 'databases', 'beetty.db'),
    );
  }
  final home = Platform.environment['HOME'] ?? '';
  return File(
    p.join(home, 'Library', 'Application Support', 'Beetty', 'beetty.db'),
  );
}
