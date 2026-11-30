import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../theme/beetty_theme.dart';

/// Android 15+ draws edge to edge; opt in explicitly so the safe-area handling
/// in the widgets has predictable insets.
void applySystemUiStyle() {
  unawaited(
    SystemChrome.setEnabledSystemUIMode(SystemUiMode.edgeToEdge)
        .catchError((Object _) {}),
  );
  SystemChrome.setSystemUIOverlayStyle(
    const SystemUiOverlayStyle(
      statusBarColor: Colors.transparent,
      statusBarIconBrightness: Brightness.light,
      statusBarBrightness: Brightness.dark,
      systemNavigationBarColor: beettyBackground,
      systemNavigationBarIconBrightness: Brightness.light,
    ),
  );
}
