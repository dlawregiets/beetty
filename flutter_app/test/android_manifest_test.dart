import 'dart:io';

import 'package:flutter_test/flutter_test.dart';

void main() {
  final manifest = File('android/app/src/main/AndroidManifest.xml');
  final xml = manifest.readAsStringSync();

  test('MainActivity is singleTask so shares reuse the running engine', () {
    // singleTop starts a second activity (and a second FlutterEngine, hence a
    // duplicate MQTT client id) when a share arrives while Beetty is backgrounded.
    expect(xml, contains('android:launchMode="singleTask"'));
    expect(xml, isNot(contains('android:launchMode="singleTop"')));
  });

  test('the network watcher may read connectivity', () {
    // ConnectivityManager callbacks throw a SecurityException without it.
    expect(xml, contains('android.permission.ACCESS_NETWORK_STATE'));
  });

  test('MainActivity still accepts shared text', () {
    expect(xml, contains('android.intent.action.SEND'));
    expect(xml, contains('android:mimeType="text/plain"'));
  });

  test('the Android 13+ splash shows the bee however the app is opened', () {
    // App stores such as F-Droid and Droid-ify start the app without asking
    // for the icon; icon_preferred shows it anyway.
    for (final dir in ['values-v33', 'values-night-v33']) {
      final styles = File('android/app/src/main/res/$dir/styles.xml')
          .readAsStringSync();
      expect(
        styles,
        contains(
          '<item name="android:windowSplashScreenBehavior">icon_preferred</item>',
        ),
        reason: dir,
      );
      expect(
        styles,
        contains(
          '<item name="android:windowSplashScreenBackground">#FF1A1A1A</item>',
        ),
        reason: dir,
      );
    }
  });

  test('the listening service is specialUse, which Android 15 allows', () {
    // dataSync services are capped at 6 hours a day in the background and
    // may not start from BOOT_COMPLETED on Android 15+.
    expect(xml, contains('android:foregroundServiceType="specialUse"'));
    expect(xml, contains('android.permission.FOREGROUND_SERVICE_SPECIAL_USE'));
    expect(xml, contains('android.app.PROPERTY_SPECIAL_USE_FGS_SUBTYPE'));
    expect(xml, isNot(contains('dataSync')));
  });
}
