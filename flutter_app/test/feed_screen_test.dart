import 'package:beetty/core/formatting.dart';
import 'package:beetty/core/models.dart';
import 'package:beetty/theme/beetty_theme.dart';
import 'package:beetty/ui/feed_screen.dart';
import 'package:beetty/ui/widgets.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

StoredMessage _message({
  String id = '1',
  String body = 'a body',
  String topic = 'beetty/share',
  DateTime? receivedAt,
}) {
  final when = receivedAt ?? DateTime.now();
  return StoredMessage(
    dedupeKey: id,
    id: id,
    topic: topic,
    topicLabel: topic == 'beetty/alerts' ? 'Alerts' : 'Share',
    title: 'Title $id',
    body: body,
    rawPayload: body,
    receivedAtEpochMillis: when.millisecondsSinceEpoch,
    retained: false,
  );
}

Widget _feed(
  List<StoredMessage> messages, {
  double textScale = 1.0,
  String? selectedId,
  ValueChanged<String>? onSelect,
  ValueChanged<String>? onDismiss,
  ValueChanged<String?> onDismissAll = _noDismissAll,
  List<TopicConfig> topics = const [
    TopicConfig(id: 't1', name: 'Share', filter: 'beetty/share'),
    TopicConfig(id: 't2', name: 'Alerts', filter: 'beetty/alerts'),
  ],
}) {
  final state = BeettyState(
    config: BeettyConfig(topics: topics),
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
          selectedId: selectedId,
          appVersion: '0.0.0',
          onSelect: onSelect ?? (_) {},
          onDismiss: onDismiss ?? (_) {},
          onDismissAll: onDismissAll,
          onBackFromDetail: () {},
          onSend: () {},
          onSettings: () {},
          onAddTopic: () {},
        ),
      ),
    ),
  );
}

/// Keeps the feed's selection, as the app does, so key steps are visible.
class _SelectionHost extends StatefulWidget {
  const _SelectionHost({required this.messages});

  final List<StoredMessage> messages;

  @override
  State<_SelectionHost> createState() => _SelectionHostState();
}

class _SelectionHostState extends State<_SelectionHost> {
  String? _selected;

  @override
  Widget build(BuildContext context) {
    return _feed(
      widget.messages,
      selectedId: _selected,
      onSelect: (id) => setState(() => _selected = id),
    );
  }
}

void _noDismissAll(String? topicFilter) {}

/// The read flag of every card in the list, newest first.
List<bool> _cardsRead(WidgetTester tester) => tester
    .widgetList<MessageCard>(find.byType(MessageCard))
    .map((card) => card.read)
    .toList();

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

  testWidgets('dismiss all only covers the filtered topic', (tester) async {
    String? dismissed;
    await tester.pumpWidget(
      _feed(
        [
          _message(id: '1'),
          _message(id: '2', topic: 'beetty/alerts'),
        ],
        onDismissAll: (topicFilter) => dismissed = topicFilter,
      ),
    );

    await tester.tap(find.text('Alerts'));
    await tester.pump();
    await tester.tap(find.byTooltip('Dismiss all messages in Alerts'));
    await tester.pumpAndSettle();

    expect(find.text('Dismiss all messages in Alerts?'), findsOneWidget);
    expect(
      find.text('1 message in Alerts will be hidden from the feed.'),
      findsOneWidget,
    );

    await tester.tap(find.widgetWithText(FilledButton, 'Dismiss all'));
    await tester.pumpAndSettle();
    expect(dismissed, 'beetty/alerts');
  });

  testWidgets('the topic tabs are always shown', (tester) async {
    await tester.pumpWidget(
      _feed(
        const [],
        topics: const [TopicConfig(id: 't1', filter: 'beetty/share')],
      ),
    );
    // One configured topic still gets its tab, and the empty feed keeps it.
    expect(find.text('All'), findsOneWidget);
    expect(find.text('beetty/share'), findsOneWidget);
  });

  testWidgets('a delivered message is unread until it is opened', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1200, 1200);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final first = DateTime(2026, 1, 1, 12);
    await tester.pumpWidget(_feed([_message(id: '1', receivedAt: first)]));
    // What was stored at launch counts as read.
    expect(find.textContaining('○ Share'), findsOneWidget);

    final delivered = [
      _message(id: '1', receivedAt: first),
      _message(id: '2', receivedAt: first.add(const Duration(minutes: 1))),
    ];
    await tester.pumpWidget(_feed(delivered));
    expect(_cardsRead(tester), [true, false]);

    // Opening the unread one turns its dot into an outline.
    await tester.pumpWidget(_feed(delivered, selectedId: '2'));
    expect(_cardsRead(tester), [true, true]);
  });

  testWidgets('a topic tab dots when it was not viewed since delivery', (
    tester,
  ) async {
    final first = DateTime(2026, 1, 1, 12);
    await tester.pumpWidget(_feed([_message(id: '1', receivedAt: first)]));
    await tester.tap(find.text('Share'));
    await tester.pump();
    expect(find.byIcon(Icons.circle), findsNothing);

    await tester.pumpWidget(
      _feed([
        _message(id: '1', receivedAt: first),
        _message(
          id: '2',
          topic: 'beetty/alerts',
          receivedAt: first.add(const Duration(minutes: 1)),
        ),
      ]),
    );
    await tester.pump();

    final alerts = find.widgetWithText(BeettyChip, 'Alerts');
    expect(
      find.descendant(of: alerts, matching: find.byIcon(Icons.circle)),
      findsOneWidget,
    );

    await tester.tap(alerts);
    await tester.pump();
    expect(find.byIcon(Icons.circle), findsNothing);
  });

  testWidgets('arrow keys step through the messages', (tester) async {
    tester.view.physicalSize = const Size(400, 800);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final first = DateTime(2026, 1, 1, 12);
    await tester.pumpWidget(
      _SelectionHost(
        messages: [
          _message(id: '1', receivedAt: first),
          _message(
            id: '2',
            receivedAt: first.subtract(const Duration(minutes: 1)),
          ),
        ],
      ),
    );

    await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await tester.pump();
    expect(find.text('Title 1'), findsOneWidget);

    await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await tester.pump();
    expect(find.text('Title 2'), findsOneWidget);

    await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await tester.pump();
    // The last message is the end of the list.
    expect(find.text('Title 2'), findsOneWidget);

    await tester.sendKeyEvent(LogicalKeyboardKey.arrowUp);
    await tester.pump();
    expect(find.text('Title 1'), findsOneWidget);
  });

  testWidgets('d dismisses the selected message', (tester) async {
    String? dismissed;
    await tester.pumpWidget(
      _feed(
        [_message(id: '1')],
        selectedId: '1',
        onDismiss: (id) => dismissed = id,
      ),
    );

    await tester.sendKeyEvent(LogicalKeyboardKey.keyD);
    await tester.pump();
    expect(dismissed, '1');
  });

  testWidgets('shift+d dismisses the messages in view', (tester) async {
    String? scope = 'unset';
    await tester.pumpWidget(
      _feed([
        _message(id: '1'),
        _message(id: '2', topic: 'beetty/alerts'),
      ], onDismissAll: (topicFilter) => scope = topicFilter),
    );
    await tester.tap(find.text('Alerts'));
    await tester.pump();

    await tester.sendKeyDownEvent(LogicalKeyboardKey.shiftLeft);
    await tester.sendKeyEvent(LogicalKeyboardKey.keyD);
    await tester.sendKeyUpEvent(LogicalKeyboardKey.shiftLeft);
    await tester.pumpAndSettle();

    // The open topic decides the scope, as the button does.
    expect(find.text('Dismiss all messages in Alerts?'), findsOneWidget);
    await tester.tap(find.widgetWithText(FilledButton, 'Dismiss all'));
    await tester.pumpAndSettle();
    expect(scope, 'beetty/alerts');
  });

  testWidgets('d typed into the search field does not dismiss', (
    tester,
  ) async {
    var dismissed = 0;
    await tester.pumpWidget(
      _feed(
        [_message(id: '1')],
        selectedId: '1',
        onDismiss: (_) => dismissed++,
      ),
    );

    await tester.enterText(find.byType(TextField).first, 'd');
    await tester.pump();
    await tester.sendKeyEvent(LogicalKeyboardKey.keyD);
    await tester.pump();
    expect(dismissed, 0);
  });

  test('day labels read as today, yesterday, then a date', () {
    final now = DateTime(2026, 11, 14, 12);
    expect(formatDayLabel(DateTime(2026, 11, 14, 1), now: now), 'Today');
    expect(formatDayLabel(DateTime(2026, 11, 13, 23), now: now), 'Yesterday');
    expect(formatDayLabel(DateTime(2026, 11, 9), now: now), 'Nov 9');
    expect(formatDayLabel(DateTime(2025, 11, 9), now: now), 'Nov 9, 2025');
  });
}
