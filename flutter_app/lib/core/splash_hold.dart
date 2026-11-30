import 'dart:async';

import 'package:flutter/widgets.dart';

/// Keeps the Android launch screen up for a minimum time by deferring
/// Flutter's first frame: Android shows the launch screen until that frame.
/// The web loader keeps its own minimum in web/index.html.
class SplashHold {
  SplashHold({
    required this.minimum,
    required this.elapsed,
    required this.allowFirstFrame,
  });

  /// How long the launch screen stays up unless the user taps it.
  static const defaultMinimum = Duration(seconds: 1);

  /// Defers [binding]'s first frame now and measures from this moment.
  factory SplashHold.start(
    WidgetsBinding binding, {
    Duration minimum = defaultMinimum,
  }) {
    binding.deferFirstFrame();
    final clock = Stopwatch()..start();
    return SplashHold(
      minimum: minimum,
      elapsed: () => clock.elapsed,
      allowFirstFrame: binding.allowFirstFrame,
    );
  }

  final Duration minimum;

  /// Time since launch.
  final Duration Function() elapsed;

  /// Lets Flutter render its first frame.
  final VoidCallback allowFirstFrame;
  bool _released = false;
  bool _skipped = false;
  Timer? _timer;
  final Completer<void> _done = Completer<void>();

  /// How much longer the splash must stay up.
  Duration get remaining {
    final left = minimum - elapsed();
    return left.isNegative ? Duration.zero : left;
  }

  /// Lets Flutter draw once [minimum] has passed, or at once after [skip].
  /// Safe to call more than once; completes when the frame is allowed.
  Future<void> release() {
    if (!_released) {
      _released = true;
      final wait = remaining;
      if (_skipped || wait == Duration.zero) {
        _allow();
      } else {
        _timer = Timer(wait, _allow);
      }
    }
    return _done.future;
  }

  /// Ends the minimum early (the user tapped the splash). Before [release],
  /// the app is not ready yet, so the frame is allowed as soon as it is.
  void skip() {
    _skipped = true;
    if (_released) _allow();
  }

  void _allow() {
    if (_done.isCompleted) return;
    _timer?.cancel();
    allowFirstFrame();
    _done.complete();
  }
}
