import 'package:flutter/foundation.dart';
import 'package:flutter_local_notifications/flutter_local_notifications.dart';

import '../core/markdown_text.dart';
import '../core/models.dart';
import 'notification_background.dart';

class BeettyNotificationService {
  BeettyNotificationService({this.onOpenMessage});

  final void Function(String messageId)? onOpenMessage;
  final FlutterLocalNotificationsPlugin _plugin =
      FlutterLocalNotificationsPlugin();
  final Map<String, List<int>> _burst = {};
  final Map<String, bool> _summaryPosted = {};

  static const _messagesChannel = AndroidNotificationChannel(
    'beetty_messages',
    'Messages',
    description: 'Messages from subscribed MQTT topics',
    importance: Importance.high,
  );

  static const _connectionChannel = AndroidNotificationChannel(
    'beetty_connection',
    'Connection',
    description: 'Background MQTT connection status',
    importance: Importance.low,
    showBadge: false,
  );

  Future<void> initialize() async {
    const android = AndroidInitializationSettings('ic_stat_beetty');
    const darwin = DarwinInitializationSettings(
      requestAlertPermission: true,
      requestBadgePermission: true,
      requestSoundPermission: true,
    );
    const settings = InitializationSettings(
      android: android,
      macOS: darwin,
      web: WebInitializationSettings(),
    );
    await _plugin.initialize(
      settings: settings,
      onDidReceiveNotificationResponse: (response) {
        final payload = response.payload;
        if (payload != null && payload.isNotEmpty) {
          onOpenMessage?.call(payload);
        }
      },
      onDidReceiveBackgroundNotificationResponse: notificationTapBackground,
    );
    if (kIsWeb) return;
    final androidPlugin = _plugin
        .resolvePlatformSpecificImplementation<
          AndroidFlutterLocalNotificationsPlugin
        >();
    await androidPlugin?.createNotificationChannel(_messagesChannel);
    await androidPlugin?.createNotificationChannel(_connectionChannel);
    await androidPlugin?.requestNotificationsPermission();
  }

  /// Browsers only show the notification prompt after a user gesture.
  Future<void> requestPermission() async {
    if (!kIsWeb) return;
    try {
      final webPlugin = _plugin
          .resolvePlatformSpecificImplementation<
            WebFlutterLocalNotificationsPlugin
          >();
      await webPlugin?.requestNotificationsPermission();
    } catch (error) {
      debugPrint('Could not request notification permission: $error');
    }
  }

  Future<String?> initialMessageId() async {
    final details = await _plugin.getNotificationAppLaunchDetails();
    if (details?.didNotificationLaunchApp ?? false) {
      return details?.notificationResponse?.payload;
    }
    return null;
  }

  Future<void> showMessage(
    StoredMessage message,
    TopicConfig topic,
    NotificationSettings settings,
  ) async {
    final now = DateTime.now().millisecondsSinceEpoch;
    final windowMillis = settings.burstWindowSeconds.clamp(1, 3600) * 1000;
    final maxInWindow = settings.burstMax.clamp(1, 100);
    final recent = _burst.putIfAbsent(topic.id, () => <int>[]);
    recent.removeWhere((time) => now - time > windowMillis);
    if (recent.isEmpty) _summaryPosted[topic.id] = false;
    recent.add(now);

    if (recent.length > maxInWindow) {
      if (_summaryPosted[topic.id] == true) return;
      _summaryPosted[topic.id] = true;
      await _show(
        title: topic.displayName,
        body: '${recent.length} new messages',
        payload: null,
        settings: settings,
        topic: topic,
      );
      return;
    }

    // "Hide content on lockscreen" is enforced by the private visibility in
    // _show: Android hides the content only on a secure lock screen, so it
    // stays readable once unlocked.
    final title = message.title.ifBlank(topic.displayName);
    final body = message.body;
    await _show(
      title: title,
      body: body,
      payload: message.id,
      settings: settings,
      topic: topic,
    );
  }

  Future<void> _show({
    required String title,
    required String body,
    required String? payload,
    required NotificationSettings settings,
    required TopicConfig topic,
  }) async {
    final hide = settings.hideContentOnLockscreen;
    // Notifications are plain text on every platform: strip Markdown syntax
    // so bodies never show unrendered markup.
    final text = notificationText(title: title, body: body);
    final plainTitle = text.title;
    final plainBody = text.body;
    final details = NotificationDetails(
      android: AndroidNotificationDetails(
        _messagesChannel.id,
        _messagesChannel.name,
        channelDescription: _messagesChannel.description,
        icon: 'ic_stat_beetty',
        importance: Importance.high,
        priority: Priority.high,
        category: AndroidNotificationCategory.message,
        styleInformation: BigTextStyleInformation(plainBody),
        groupKey: 'beetty-topic-${topic.id}',
        autoCancel: true,
        visibility: hide
            ? NotificationVisibility.private
            : NotificationVisibility.public,
        actions: const [
          AndroidNotificationAction(
            'dismiss',
            'Dismiss',
            showsUserInterface: false,
            cancelNotification: true,
          ),
        ],
      ),
      macOS: const DarwinNotificationDetails(
        presentAlert: true,
        presentBanner: true,
        presentList: true,
        presentSound: true,
      ),
      web: const WebNotificationDetails(),
    );
    try {
      await _plugin.show(
        id: payload.hashCode & 0x7fffffff,
        title: plainTitle,
        body: plainBody,
        notificationDetails: details,
        payload: payload,
      );
    } catch (error) {
      // Browser notifications need permission, and the user may decline.
      debugPrint('Could not show notification: $error');
    }
  }
}

extension on String {
  String ifBlank(String fallback) => trim().isEmpty ? fallback : this;
}

/// Plain-text title/body for a notification: strips Markdown syntax, which no
/// notification surface renders. Plain input passes through unchanged.
({String title, String body}) notificationText({
  required String title,
  required String body,
}) {
  return (title: markdownToPlainText(title), body: markdownToPlainText(body));
}
