import 'dart:io';

import 'package:drift/native.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_local_notifications/flutter_local_notifications.dart';

import '../data/database.dart';

/// Runs in the notification plugin's background isolate when the user taps
/// the "Dismiss" notification action. The action is Android-only.
@pragma('vm:entry-point')
Future<void> notificationTapBackground(NotificationResponse response) async {
  if (response.actionId != 'dismiss') return;
  final messageId = response.payload;
  if (messageId == null || messageId.isEmpty) return;
  WidgetsFlutterBinding.ensureInitialized();

  final file = Platform.isAndroid
      ? File('/data/user/0/com.dlawregiets.beetty/databases/beetty.db')
      : File(
          '${Platform.environment['HOME']}/Library/Application Support/Beetty/beetty.db',
        );
  if (!await file.exists()) return;
  final database = AppDatabase(NativeDatabase.createInBackground(file));
  try {
    await database.dismiss(messageId);
  } finally {
    await database.close();
  }
}
