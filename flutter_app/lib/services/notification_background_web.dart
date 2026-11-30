import 'package:flutter_local_notifications/flutter_local_notifications.dart';

/// Browser notifications are dismissed by the browser, so there is no
/// background isolate action to handle.
Future<void> notificationTapBackground(NotificationResponse response) async {}
