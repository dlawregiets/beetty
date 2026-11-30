import 'package:beetty/core/formatting.dart';
import 'package:beetty/core/models.dart';
import 'package:beetty/theme/beetty_theme.dart';
import 'package:beetty/ui/feed_screen.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

StoredMessage _message({
  String id = '1',
  String body = 'a body',
  DateTime? receivedAt,
}) {
  final when = receivedAt ?? DateTime.now();
  return StoredMessage(
    dedupeKey: id,
    id: id,
    topic: 'beetty/share',
    topicLabel: 'Share',
    title: 'Title $id',
    body: body,
    rawPayload: body,
    receivedAtEpochMillis: when.millisecondsSinceEpoch,
    retained: false,
  );
}

Widget _feed(List<StoredMessage> messages, {double textScale = 1.0}) {
  final state = BeettyState(
    config: const BeettyConfig(
      topics: [TopicConfig(id: 't1', filter: 'beetty/share')],
    ),
    messages: messages,
    connection: const BeettyConnected(),
    running: true,
  );
  return MaterialApp(
    theme: buildBeettyTheme(),
    home: MediaQuery.withClampedTextScaling(
      maxScaleFactor: 3,
      child: MediaQuery(
        data: MediaQueryData(textScaler: TextScaler.linear(textScale)),
        child: FeedScreen(
          state: state,
          selectedId: null,
          appVersion: '0.0.0',
          onSelect: (_) {},
          onDismiss: (_) {},
          onDismissAll: () {},
          onBackFromDetail: () {},
          onSend: () {},
          onSettings: () {},
          onAddTopic: () {},
        ),
      ),
    ),
  );
}

void main() {
  testWidgets('feed separates messages by day', (tester) async {
    final now = DateTime.now();
    await tester.pumpWidget(
      _feed([
        _message(id: '1', receivedAt: now),
        _message(id: '2', receivedAt: now.subtract(const Duration(days: 1))),
      ]),
    );

    expect(find.text('TODAY'), findsOneWidget);
    expect(find.text('YESTERDAY'), findsOneWidget);
  });

  testWidgets('search filters the feed', (tester) async {
    await tester.pumpWidget(
      _feed([
        _message(id: '1', body: 'alpha message'),
        _message(id: '2', body: 'beta message'),
      ]),
    );

    expect(find.textContaining('alpha message'), findsOneWidget);
    await tester.enterText(find.byType(TextField).first, 'beta');
    await tester.pump();

    expect(find.textContaining('alpha message'), findsNothing);
    expect(find.textContaining('beta message'), findsOneWidget);
  });

  testWidgets('feed lays out at 2x text scale without overflowing', (
    tester,
  ) async {
    await tester.pumpWidget(
      _feed([
        _message(body: 'a fairly long body that would wrap in a card'),
      ], textScale: 2.0),
    );
    // Overflow and layout errors are reported as test failures by Flutter.
    expect(tester.takeException(), isNull);
    expect(find.textContaining('a fairly long body'), findsOneWidget);
  });

  test('day labels read as today, yesterday, then a date', () {
    final now = DateTime(2026, 11, 14, 12);
    expect(formatDayLabel(DateTime(2026, 11, 14, 1), now: now), 'Today');
    expect(formatDayLabel(DateTime(2026, 11, 13, 23), now: now), 'Yesterday');
    expect(formatDayLabel(DateTime(2026, 11, 9), now: now), 'Nov 9');
    expect(formatDayLabel(DateTime(2025, 11, 9), now: now), 'Nov 9, 2025');
  });
}
