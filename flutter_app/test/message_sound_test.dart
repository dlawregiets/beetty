import 'package:beetty/core/models.dart';
import 'package:beetty/services/message_sound.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('every sound id round-trips', () {
    for (final sound in MessageSound.values) {
      expect(MessageSound.fromId(sound.id), sound);
    }
  });

  test('unknown and missing ids fall back to chime', () {
    expect(MessageSound.fromId(null), MessageSound.chime);
    expect(MessageSound.fromId(''), MessageSound.chime);
    expect(MessageSound.fromId('airhorn'), MessageSound.chime);
  });

  test('off has no asset, and the other tones have distinct ones', () {
    expect(MessageSound.off.asset, isNull);
    final assets = [
      for (final sound in MessageSound.values)
        if (sound.asset != null) sound.asset!,
    ];
    expect(assets, hasLength(MessageSound.values.length - 1));
    expect(assets.toSet(), hasLength(assets.length));
    for (final asset in assets) {
      expect(asset, startsWith('assets/sounds/'));
      expect(asset, endsWith('.wav'));
    }
  });

  test('notification settings persist the selected sound', () {
    const settings = NotificationSettings(sound: MessageSound.ping);
    final decoded = NotificationSettings.fromJson(settings.toJson());
    expect(decoded.sound, MessageSound.ping);
    expect(settings.toJson()['sound'], 'ping');
  });

  test('configs without a sound key default to chime', () {
    final decoded = NotificationSettings.fromJson({'burstMax': 3});
    expect(decoded.sound, MessageSound.chime);
    expect(decoded.burstMax, 3);
  });

  test('copyWith keeps the sound unless it is replaced', () {
    const settings = NotificationSettings(sound: MessageSound.bell);
    expect(settings.copyWith(burstMax: 2).sound, MessageSound.bell);
    expect(
      settings.copyWith(sound: MessageSound.blip).sound,
      MessageSound.blip,
    );
  });

  test('the off sound is a no-op that needs no audio platform', () async {
    final player = AudioMessageSoundPlayer();
    await player.play(MessageSound.off);
    player.dispose();
  });

  test('Android leaves the sound to the system notification', () {
    expect(
      inAppMessageSoundSupported(
        isWeb: false,
        platform: TargetPlatform.android,
      ),
      isFalse,
    );
  });

  test('desktop and web play the tone in the app', () {
    for (final platform in [
      TargetPlatform.macOS,
      TargetPlatform.linux,
      TargetPlatform.windows,
      TargetPlatform.iOS,
    ]) {
      expect(
        inAppMessageSoundSupported(isWeb: false, platform: platform),
        isTrue,
        reason: '$platform should offer the message sound',
      );
    }
    // A browser on Android still gets the in-app tone: page notifications
    // cannot use the Android notification sound.
    expect(
      inAppMessageSoundSupported(isWeb: true, platform: TargetPlatform.android),
      isTrue,
    );
  });
}
