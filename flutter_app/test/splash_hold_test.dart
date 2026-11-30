import 'package:beetty/core/splash_hold.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  const minimum = Duration(seconds: 2);

  testWidgets('holds the first frame until the minimum has passed', (
    tester,
  ) async {
    var allowed = 0;
    final hold = SplashHold(
      minimum: minimum,
      elapsed: () => const Duration(milliseconds: 500),
      allowFirstFrame: () => allowed++,
    );

    final release = hold.release();
    await tester.pump(const Duration(milliseconds: 1400));
    expect(allowed, 0, reason: 'only 1.9 s since launch');
    await tester.pump(const Duration(milliseconds: 100));
    await release;
    expect(allowed, 1, reason: '2 s since launch');
  });

  testWidgets('releases at once when startup already took longer', (
    tester,
  ) async {
    var allowed = 0;
    final hold = SplashHold(
      minimum: minimum,
      elapsed: () => const Duration(seconds: 3),
      allowFirstFrame: () => allowed++,
    );
    await hold.release();
    expect(allowed, 1);
  });

  testWidgets('releasing twice allows the first frame once', (tester) async {
    var allowed = 0;
    final hold = SplashHold(
      minimum: minimum,
      elapsed: () => const Duration(seconds: 5),
      allowFirstFrame: () => allowed++,
    );
    await hold.release();
    await hold.release();
    expect(allowed, 1);
  });

  testWidgets('skipping during the wait releases at once', (tester) async {
    var allowed = 0;
    final hold = SplashHold(
      minimum: minimum,
      elapsed: () => const Duration(milliseconds: 200),
      allowFirstFrame: () => allowed++,
    );
    final release = hold.release();
    await tester.pump(const Duration(milliseconds: 300));
    expect(allowed, 0);
    hold.skip();
    await release;
    expect(allowed, 1, reason: 'a tap ends the splash early');
    // The pending timer was cancelled: nothing fires later.
    await tester.pump(const Duration(seconds: 3));
    expect(allowed, 1);
  });

  testWidgets('a tap before startup finishes skips the wait', (tester) async {
    var allowed = 0;
    final hold = SplashHold(
      minimum: minimum,
      elapsed: () => Duration.zero,
      allowFirstFrame: () => allowed++,
    );
    hold.skip();
    expect(allowed, 0, reason: 'the app is not ready to draw yet');
    await hold.release();
    expect(allowed, 1);
  });

  test('the splash stays up for at least one second by default', () {
    expect(SplashHold.defaultMinimum, const Duration(seconds: 1));
  });

  test('the remaining time never goes negative', () {
    final hold = SplashHold(
      minimum: minimum,
      elapsed: () => const Duration(seconds: 9),
      allowFirstFrame: () {},
    );
    expect(hold.remaining, Duration.zero);
  });
}
