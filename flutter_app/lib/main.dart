import 'dart:async';

import 'package:flutter/foundation.dart'
    show LicenseEntryWithLineBreaks, LicenseRegistry, kIsWeb;
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:package_info_plus/package_info_plus.dart';

import 'core/config_bundle.dart';
import 'core/config_store.dart';
import 'core/splash_hold.dart';
import 'core/platform_storage.dart';
import 'data/database.dart';
import 'engine/beetty_engine.dart';
import 'services/network_monitor.dart';
import 'services/message_sound.dart';
import 'services/notification_service.dart';
import 'services/share_service.dart';
import 'theme/beetty_theme.dart';
import 'ui/app.dart';
import 'ui/system_ui.dart';

Future<void> main() async {
  final binding = WidgetsFlutterBinding.ensureInitialized();
  // Keep the Android launch screen up for at least 1 s. The web page holds
  // its own loader for 1 s (web/index.html): the web engine reports its first
  // frame before Flutter draws, so deferring frames there only adds a gap.
  final splash = kIsWeb ? null : SplashHold.start(binding);
  // A tap on the launch screen ends the minimum early.
  void skipSplash(PointerEvent event) {
    if (event is PointerDownEvent) splash?.skip();
  }

  if (splash != null) binding.pointerRouter.addGlobalRoute(skipSplash);
  LicenseRegistry.addLicense(() async* {
    final text = await rootBundle.loadString('assets/fonts/OFL.txt');
    yield LicenseEntryWithLineBreaks(['JetBrains Mono Nerd Font'], text);
  });
  // Not awaited: on Android the engine may start in the background with no
  // activity, and only an activity answers this call. BeettyApp applies it
  // again whenever the app comes to the foreground.
  applySystemUiStyle();

  try {
    final storage = await createBeettyStorage();
    final configStore = ConfigStore(storage);
    final configBundle = ConfigBundleCodec();
    final database = await AppDatabase.open();
    final openedMessage = ValueNotifier<String?>(null);
    final sharedText = ValueNotifier<String?>(null);
    ShareService.listen((text) => sharedText.value = text);
    BeettyNotificationService? notifications;
    try {
      notifications = BeettyNotificationService(
        onOpenMessage: (id) => openedMessage.value = id,
      );
      await notifications.initialize();
    } catch (error) {
      debugPrint('Notifications unavailable: $error');
    }
    final soundPlayer = AudioMessageSoundPlayer();
    late final BeettyEngine engine;
    engine = BeettyEngine(
      // A boot start launches straight into the background; until the app
      // reports resumed, treat it as not on screen.
      foreground: binding.lifecycleState == AppLifecycleState.resumed,
      configStore: configStore,
      database: database,
      networkMonitor: NetworkMonitor.platform(),
      onRequestNotificationPermission: notifications?.requestPermission,
      onNotify: (message, topic) {
        notifications?.showMessage(message, topic, engine.config.notifications);
        if (playsInAppMessageSound) {
          soundPlayer.play(engine.config.notifications.sound);
        }
      },
    );
    await engine.initialize();
    final initialMessage = await notifications?.initialMessageId();
    if (initialMessage != null) openedMessage.value = initialMessage;
    final initialSharedText = await ShareService.getInitialSharedText();
    if (initialSharedText != null) sharedText.value = initialSharedText;
    var appVersion = 'dev';
    var appBuildNumber = '';
    try {
      final packageInfo = await PackageInfo.fromPlatform();
      if (packageInfo.version.trim().isNotEmpty) {
        appVersion = packageInfo.version;
        appBuildNumber = packageInfo.buildNumber;
      }
    } catch (error) {
      debugPrint('Could not read app version: $error');
    }
    runApp(
      BeettyApp(
        engine: engine,
        configBundle: configBundle,
        openedMessage: openedMessage,
        sharedText: sharedText,
        onPlaySound: soundPlayer.play,
        appVersion: appVersion,
        appBuildNumber: appBuildNumber,
      ),
    );
    // Connect only once the app is on screen: an unreachable broker takes
    // about 30 s to fail (three 10 s attempts), and the app must not sit on
    // the splash screen meanwhile. The header shows Connecting/Reconnecting.
    unawaited(
      engine.start().catchError((Object error, StackTrace stack) {
        debugPrint('Beetty could not start listening: $error\n$stack');
      }),
    );
  } catch (error, stack) {
    debugPrint('Beetty startup failed: $error\n$stack');
    runApp(
      MaterialApp(
        debugShowCheckedModeBanner: false,
        theme: buildBeettyTheme(),
        home: Scaffold(
          body: Center(
            child: Padding(
              padding: const EdgeInsets.all(24),
              child: Text(
                'Beetty could not start.\n\n$error',
                textAlign: TextAlign.center,
                style: const TextStyle(color: beettyText),
              ),
            ),
          ),
        ),
      ),
    );
  } finally {
    if (splash != null) {
      unawaited(
        splash.release().then(
          (_) => binding.pointerRouter.removeGlobalRoute(skipSplash),
        ),
      );
    }
  }
}
