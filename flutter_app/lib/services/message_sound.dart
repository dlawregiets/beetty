import 'package:audioplayers/audioplayers.dart';
import 'package:flutter/foundation.dart';

import '../core/models.dart';

/// Android already plays the system sound for each notification, so the
/// in-app tone is only offered where that sound is missing or out of the app's
/// control.
bool inAppMessageSoundSupported({
  required bool isWeb,
  required TargetPlatform platform,
}) {
  if (isWeb) return true;
  return platform != TargetPlatform.android;
}

/// Whether this build shows the tone picker and plays the tone itself.
bool get playsInAppMessageSound =>
    inAppMessageSoundSupported(isWeb: kIsWeb, platform: defaultTargetPlatform);

/// Plays the short in-app tone that accompanies a new message.
abstract class MessageSoundPlayer {
  Future<void> play(MessageSound sound);

  void dispose() {}
}

/// Implementation backed by audioplayers, one cached player per tone.
class AudioMessageSoundPlayer implements MessageSoundPlayer {
  final Map<String, AudioPlayer> _players = {};

  @override
  Future<void> play(MessageSound sound) async {
    final asset = sound.asset;
    if (asset == null) return;
    try {
      final player = _players.putIfAbsent(asset, () {
        final player = AudioPlayer();
        // Short effects should not keep a session around after they finish.
        player.setReleaseMode(ReleaseMode.stop);
        return player;
      });
      await player.stop();
      // AssetSource resolves relative to `assets/`, and the tones live there.
      await player.play(AssetSource(asset.substring('assets/'.length)));
    } catch (error) {
      // Browsers block audio until the user has interacted with the page, and
      // a platform without an audio session should not break the feed.
      debugPrint('Could not play the ${sound.id} sound: $error');
    }
  }

  @override
  void dispose() {
    for (final player in _players.values) {
      player.dispose();
    }
    _players.clear();
  }
}
