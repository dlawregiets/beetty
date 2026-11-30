import 'package:flutter/foundation.dart';

/// The native Android app: the only build with a foreground service, network
/// monitoring and share intents, so the only one that listens in the
/// background.
bool get isAndroidApp =>
    !kIsWeb && defaultTargetPlatform == TargetPlatform.android;
