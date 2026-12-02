import 'dart:io';

import 'package:beetty/core/config_store.dart';
import 'package:beetty/core/models.dart';
import 'package:beetty/core/storage.dart';
import 'package:beetty/data/database.dart';
import 'package:beetty/engine/beetty_engine.dart';
import 'package:beetty/theme/beetty_theme.dart';
import 'package:beetty/ui/feed_screen.dart';
import 'package:beetty/ui/send_screen.dart';
import 'package:beetty/ui/widgets.dart';
import 'package:drift/native.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

class _MemoryStorage implements BeettyStorage {
  @override
  Future<String?> readConfig() async => null;

  @override
  Future<void> writeConfig(String contents) async {}

  @override
  Future<String?> readConfigBackup() async => null;

  @override
  Future<void> writeConfigBackup(String contents) async {}
}

StoredMessage _message({
  String topic = 'sensors/temp',
  String label = 'Sensors',
  String title = 'Temp high',
  String body = 'It is 30 degrees',
}) {
  return StoredMessage(
    dedupeKey: 'k1',
    id: '1',
    topic: topic,
    topicLabel: label,
    title: title,
    body: body,
    rawPayload: body,
    receivedAtEpochMillis: DateTime.now().millisecondsSinceEpoch,
    retained: false,
  );
}

Widget _feed(List<StoredMessage> messages) {
  return MaterialApp(
    theme: buildBeettyTheme(),
    home: FeedScreen(
      state: BeettyState(
        config: const BeettyConfig(
          topics: [TopicConfig(id: 't1', filter: 'sensors/#')],
        ),
        messages: messages,
        connection: const BeettyConnected(),
        running: true,
      ),
      selectedId: null,
      appVersion: '0.0.0',
      onSelect: (_) {},
      onDismiss: (_) {},
      onDismissAll: (_) {},
      onBackFromDetail: () {},
      onSend: () {},
      onSettings: () {},
      onAddTopic: () {},
    ),
  );
}

/// The style of the span whose text is exactly [text] inside any Text.rich.
TextStyle? _spanStyle(WidgetTester tester, String text) {
  for (final widget in tester.widgetList<Text>(find.byType(Text))) {
    final root = widget.textSpan;
    if (root == null) continue;
    TextStyle? found;
    root.visitChildren((span) {
      if (span is TextSpan && span.text == text) {
        found = span.style;
        return false;
      }
      return true;
    });
    if (found != null) return found;
  }
  return null;
}

void main() {
  testWidgets(
    'feed rows are two lines: title and time, then topic and preview',
    (tester) async {
      tester.view.physicalSize = const Size(360, 740);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(_feed([_message()]));

      final title = find.text('Temp high');
      expect(title, findsOneWidget);
      expect(tester.widget<Text>(title).style?.fontWeight, FontWeight.bold);

      final second = find.textContaining('○ Sensors');
      expect(second, findsOneWidget);
      expect(find.textContaining('It is 30 degrees'), findsOneWidget);
      // The topic name is drawn in the TUI's topic colour.
      expect(_spanStyle(tester, '○ Sensors')?.color, beettyOrange);

      // Line one above line two, the time on the title's line.
      final titleTop = tester.getTopLeft(title).dy;
      expect(tester.getTopLeft(second).dy, greaterThan(titleTop));
      final time = find.byWidgetPredicate(
        (w) => w is Text && RegExp(r'^\d\d:\d\d$').hasMatch(w.data ?? ''),
      );
      expect(time, findsOneWidget);
      expect(tester.getTopLeft(time).dy, closeTo(titleTop, 2));
      expect(tester.takeException(), isNull);
    },
  );

  testWidgets('day headings are pink and bold', (tester) async {
    await tester.pumpWidget(_feed([_message()]));
    final heading = tester.widget<Text>(find.text('TODAY'));
    expect(heading.style?.color, beettyPink);
    expect(heading.style?.fontWeight, FontWeight.bold);
  });

  testWidgets('the empty feed is an outlined box with a pink title', (
    tester,
  ) async {
    await tester.pumpWidget(_feed(const []));

    final title = find.text('Listening for messages');
    expect(title, findsOneWidget);
    final style = tester.widget<Text>(title).style;
    expect(style?.color, beettyPink);
    expect(style?.fontWeight, FontWeight.bold);
    final box = find.ancestor(
      of: title,
      matching: find.byWidgetPredicate((w) {
        if (w is! Container) return false;
        final decoration = w.decoration;
        if (decoration is! BoxDecoration) return false;
        final border = decoration.border;
        return border is Border && border.top.color == beettyBorder;
      }),
    );
    expect(box, findsOneWidget);
    final body = find.descendant(of: box, matching: find.text('Connected'));
    expect(tester.widget<Text>(body).style?.color, beettyMuted);
  });

  testWidgets('the empty feed shows the bee above its box', (tester) async {
    await tester.pumpWidget(_feed(const []));

    final logo = find.byWidgetPredicate((w) => w is BeettyLogo && w.size == 96);
    expect(logo, findsOneWidget);
    final title = find.text('Listening for messages');
    expect(
      tester.getBottomLeft(logo).dy,
      lessThan(tester.getTopLeft(title).dy),
      reason: 'the mascot sits above the outlined box',
    );
  });

  testWidgets('the version badge shows the bee beside the version', (
    tester,
  ) async {
    await tester.pumpWidget(
      MaterialApp(
        theme: buildBeettyTheme(),
        home: const Scaffold(body: BeettyVersionBadge(text: 'Beetty 1.8.3 (56)')),
      ),
    );

    final logo = find.byType(BeettyLogo);
    final text = find.text('Beetty 1.8.3 (56)');
    expect(logo, findsOneWidget);
    expect(text, findsOneWidget);
    expect(tester.widget<Text>(text).style?.color, beettyMuted);
    // Side by side on one line, logo first.
    expect(tester.getCenter(logo).dy, closeTo(tester.getCenter(text).dy, 2));
    expect(tester.getTopRight(logo).dx, lessThan(tester.getTopLeft(text).dx));
  });

  test('the web loading screen shows the bee until the first frame', () {
    final html = File('web/index.html').readAsStringSync();
    expect(html, contains('id="beetty-loading"'));
    expect(html, contains('src="icons/beetty-logo.png"'));
    expect(html, contains('flutter-first-frame'));
    expect(html, contains('BEETTY_SPLASH_MINIMUM_MS = 1000'));
    expect(
      html,
      contains("getElementById('beetty-loading').addEventListener('click'"),
    );
    expect(File('web/icons/beetty-logo.png').existsSync(), isTrue);
  });

  testWidgets('send screen topic chips: selected hot, others chip grey', (
    tester,
  ) async {
    final database = AppDatabase(NativeDatabase.memory());
    addTearDown(database.close);
    final storage = _MemoryStorage();
    final engine = BeettyEngine(
      configStore: ConfigStore(storage),
      database: database,
    );
    await tester.pumpWidget(
      MaterialApp(
        theme: buildBeettyTheme(),
        home: SendMessageScreen(
          state: const BeettyState(
            config: BeettyConfig(
              topics: [
                TopicConfig(
                  id: 'a',
                  name: 'opencode',
                  filter: 'opencode/#',
                  publishEnabled: true,
                  publishTopic: 'opencode/tui',
                ),
                TopicConfig(
                  id: 'b',
                  name: 'alerts',
                  filter: 'alerts',
                  publishEnabled: true,
                ),
              ],
            ),
            messages: [],
            connection: BeettyConnected(),
            running: true,
          ),
          engine: engine,
          prefill: null,
          onBack: () {},
          onSent: () {},
        ),
      ),
    );

    ChoiceChip chipOf(String label) => tester.widget<ChoiceChip>(
      find.ancestor(of: find.text(label), matching: find.byType(ChoiceChip)),
    );

    final selected = chipOf('opencode');
    final other = chipOf('alerts');
    expect(selected.selected, isTrue);
    expect(other.selected, isFalse);
    expect(selected.color?.resolve({WidgetState.selected}), beettyHot);
    expect(other.color?.resolve(<WidgetState>{}), beettyChip);

    final selectedText = tester.widget<Text>(find.text('opencode')).style;
    expect(selectedText?.color, beettyNugget);
    expect(selectedText?.fontWeight, FontWeight.bold);
    expect(selectedText?.decoration, TextDecoration.underline);
    expect(tester.widget<Text>(find.text('alerts')).style?.color, beettyChipText);

    await tester.tap(find.text('alerts'));
    await tester.pump();
    expect(chipOf('alerts').selected, isTrue);
    expect(tester.widget<Text>(find.text('alerts')).style?.color, beettyNugget);
  });

  testWidgets('status bar names the screen in a hot segment', (tester) async {
    await tester.pumpWidget(
      MaterialApp(
        theme: buildBeettyTheme(),
        home: const Scaffold(
          bottomNavigationBar: BeettyStatusBar(
            mode: 'FEED',
            info: '3 topics · 2 messages',
            count: 2,
          ),
        ),
      ),
    );
    expect(find.text('FEED'), findsOneWidget);
    expect(find.text('3 topics · 2 messages'), findsOneWidget);
    final segment = find.ancestor(
      of: find.text('FEED'),
      matching: find.byType(BeettyNugget),
    );
    expect(tester.widget<BeettyNugget>(segment).color, beettyHot);
    final bar = find.byWidgetPredicate(
      (w) => w is Container && w.color == beettyBar,
    );
    expect(bar, findsOneWidget);
  });
}
