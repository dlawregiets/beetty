import 'dart:convert';

import 'package:beetty/core/config_bundle.dart';
import 'package:beetty/core/config_store.dart';
import 'package:beetty/core/models.dart';
import 'package:beetty/core/storage.dart';
import 'package:beetty/data/database.dart';
import 'package:beetty/engine/beetty_engine.dart';
import 'package:beetty/theme/beetty_theme.dart';
import 'package:beetty/ui/settings_screen.dart';
import 'package:beetty/ui/topic_editor_screen.dart';
import 'package:beetty/ui/widgets.dart';
import 'package:drift/native.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

class _MemoryStorage implements BeettyStorage {
  _MemoryStorage(this.config);

  String? config;

  @override
  Future<String?> readConfig() async => config;

  @override
  Future<void> writeConfig(String contents) async => config = contents;

  @override
  Future<String?> readConfigBackup() async => null;

  @override
  Future<void> writeConfigBackup(String contents) async {}
}

const _config = BeettyConfig(
  version: 2,
  clientId: 'beetty-test',
  brokers: [
    BrokerConfig(id: 'home', name: 'Home', url: 'mqtt://home.lan:1883'),
    BrokerConfig(id: 'work', name: 'Work', url: 'mqtt://work.lan:1883'),
  ],
  topics: [
    TopicConfig(id: 't1', name: 'Alerts', broker: 'home', filter: 'alerts'),
  ],
);

Future<(BeettyEngine, _MemoryStorage)> _engine(WidgetTester tester) async {
  final database = AppDatabase(NativeDatabase.memory());
  addTearDown(database.close);
  final storage = _MemoryStorage(jsonEncode(_config.toJson()));
  final engine = BeettyEngine(
    configStore: ConfigStore(storage),
    database: database,
  );
  await tester.runAsync(engine.initialize);
  return (engine, storage);
}

Future<void> _pumpSettings(
  WidgetTester tester,
  BeettyEngine engine,
  BeettyStorage storage,
) async {
  tester.view.physicalSize = const Size(800, 2400);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildBeettyTheme(),
      home: StreamBuilder<BeettyState>(
        stream: engine.stateStream,
        initialData: engine.state,
        builder: (context, snapshot) => SettingsScreen(
          state: snapshot.data!,
          engine: engine,
          configBundle: ConfigBundleCodec(),
          onPlaySound: (_) {},
          appVersion: '0.0.0',
          appBuildNumber: '',
          onBack: () {},
          onAddTopic: () {},
          onEditTopic: (_) {},
        ),
      ),
    ),
  );
}

/// Taps [finder] and lets the engine's async save finish.
Future<void> _tapAndSave(WidgetTester tester, Finder finder) async {
  await tester.tap(finder);
  await tester.runAsync(
    () => Future<void>.delayed(const Duration(milliseconds: 50)),
  );
  await tester.pumpAndSettle();
}

void main() {
  testWidgets('settings lists every broker with its state', (tester) async {
    final (engine, storage) = await _engine(tester);
    await _pumpSettings(tester, engine, storage);

    expect(find.text('BROKERS (2)'), findsOneWidget);
    expect(find.text('Home'), findsOneWidget);
    expect(find.text('mqtt://home.lan:1883'), findsOneWidget);
    expect(find.text('Work'), findsOneWidget);
    expect(find.text('mqtt://work.lan:1883'), findsOneWidget);
    // Home has a topic but is not running; Work has none.
    expect(find.widgetWithText(StatusPill, 'Disconnected'), findsOneWidget);
    expect(find.widgetWithText(StatusPill, 'No topics'), findsOneWidget);
    // The old single-broker form is gone.
    expect(find.widgetWithText(TextField, 'Keepalive seconds'), findsNothing);
    // Row actions keep a 48 dp touch target.
    expect(
      tester.getSize(find.byKey(const Key('broker-edit-home'))).height,
      greaterThanOrEqualTo(48),
    );
  });

  testWidgets('adding a broker gives it a unique slug id', (tester) async {
    final (engine, storage) = await _engine(tester);
    await _pumpSettings(tester, engine, storage);

    await tester.tap(find.text('Add broker'));
    await tester.pumpAndSettle();
    await tester.enterText(find.widgetWithText(TextField, 'Name'), 'Home');
    await tester.enterText(
      find.widgetWithText(TextField, 'URL'),
      'mqtts://cloud.example.com:8883',
    );
    await tester.enterText(
      find.widgetWithText(TextField, 'Keepalive seconds'),
      '90',
    );
    await tester.tap(find.text('Clean session'));
    await _tapAndSave(tester, find.text('Save broker'));

    final added = engine.config.brokers.last;
    expect(engine.config.brokers, hasLength(3));
    expect(added.id, 'home-2');
    expect(added.name, 'Home');
    expect(added.url, 'mqtts://cloud.example.com:8883');
    expect(added.keepAliveSeconds, 90);
    expect(added.cleanSession, isTrue);
    expect(find.text('BROKERS (3)'), findsOneWidget);
    expect(find.text('mqtts://cloud.example.com:8883'), findsOneWidget);
  });

  testWidgets('editing a broker keeps its id', (tester) async {
    final (engine, storage) = await _engine(tester);
    await _pumpSettings(tester, engine, storage);

    await tester.tap(find.byKey(const Key('broker-edit-work')));
    await tester.pumpAndSettle();
    expect(find.widgetWithText(TextField, 'mqtt://work.lan:1883'), findsOne);
    await tester.enterText(find.widgetWithText(TextField, 'Name'), 'Office');
    await _tapAndSave(tester, find.text('Save broker'));

    final edited = engine.config.brokers.last;
    expect(edited.id, 'work');
    expect(edited.name, 'Office');
    expect(edited.url, 'mqtt://work.lan:1883');
    expect(find.text('Office'), findsOneWidget);
  });

  testWidgets('the broker editor rejects an invalid URL', (tester) async {
    final (engine, storage) = await _engine(tester);
    await _pumpSettings(tester, engine, storage);

    await tester.tap(find.text('Add broker'));
    await tester.pumpAndSettle();
    await tester.enterText(find.widgetWithText(TextField, 'URL'), 'http://x');
    await tester.tap(find.text('Save broker'));
    await tester.pumpAndSettle();
    expect(
      find.text('Broker URL must start with mqtt:// or mqtts://'),
      findsOneWidget,
    );
    expect(engine.config.brokers, hasLength(2));
  });

  testWidgets('deleting a broker that topics use is refused', (tester) async {
    final (engine, storage) = await _engine(tester);
    await _pumpSettings(tester, engine, storage);

    await tester.tap(find.byKey(const Key('broker-delete-home')));
    await tester.pumpAndSettle();
    expect(find.text('1 topic(s) still use this broker'), findsOneWidget);
    expect(engine.config.brokers.map((b) => b.id), ['home', 'work']);
  });

  testWidgets('deleting an unused broker removes it', (tester) async {
    final (engine, storage) = await _engine(tester);
    await _pumpSettings(tester, engine, storage);

    await tester.tap(find.byKey(const Key('broker-delete-work')));
    await tester.pumpAndSettle();
    await _tapAndSave(tester, find.widgetWithText(FilledButton, 'Delete'));
    expect(engine.config.brokers.map((b) => b.id), ['home']);
    expect(find.text('BROKERS (1)'), findsOneWidget);
  });

  group('topic editor', () {
    Future<void> pumpEditor(
      WidgetTester tester,
      BeettyEngine engine,
      BeettyStorage storage,
      TopicConfig? topic,
    ) async {
      tester.view.physicalSize = const Size(800, 2400);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildBeettyTheme(),
          home: TopicEditorScreen(
            config: engine.config,
            topic: topic,
            engine: engine,
            onBack: () {},
            onSaved: () {},
          ),
        ),
      );
    }

    testWidgets('a new topic defaults to the first broker', (tester) async {
      final (engine, storage) = await _engine(tester);
      await pumpEditor(tester, engine, storage, null);

      final dropdown = find.byType(DropdownButtonFormField<String>);
      expect(dropdown, findsOneWidget);
      expect(
        find.descendant(of: dropdown, matching: find.text('Home')),
        findsOneWidget,
      );

      await tester.tap(dropdown);
      await tester.pumpAndSettle();
      await tester.tap(find.text('Work').last);
      await tester.pumpAndSettle();
      await tester.enterText(
        find.widgetWithText(TextFormField, 'MQTT topic filter'),
        'work/#',
      );
      await _tapAndSave(tester, find.text('Save topic'));

      final saved = engine.config.topics.firstWhere(
        (t) => t.filter == 'work/#',
      );
      expect(saved.broker, 'work');
    });

    testWidgets('an existing topic shows its broker', (tester) async {
      final (engine, storage) = await _engine(tester);
      final topic = _config.topics.single.copyWith(broker: 'work');
      await pumpEditor(tester, engine, storage, topic);
      final dropdown = find.byType(DropdownButtonFormField<String>);
      expect(
        find.descendant(of: dropdown, matching: find.text('Work')),
        findsOneWidget,
      );
    });
  });

  testWidgets('Wi-Fi only in the background is a saved setting', (
    tester,
  ) async {
    final (engine, storage) = await _engine(tester);
    await _pumpSettings(tester, engine, storage);

    final toggle = find.widgetWithText(
      SwitchListTile,
      'Background on Wi-Fi only',
    );
    expect(toggle, findsOneWidget);
    expect(tester.widget<SwitchListTile>(toggle).value, isFalse);

    await _tapAndSave(tester, toggle);
    expect(engine.config.backgroundWifiOnly, isTrue);
    expect(jsonDecode(storage.config!)['backgroundWifiOnly'], isTrue);
    expect(tester.widget<SwitchListTile>(toggle).value, isTrue);
  });

  testWidgets('settings opens the open-source licenses page', (tester) async {
    final (engine, storage) = await _engine(tester);
    await _pumpSettings(tester, engine, storage);

    await tester.tap(find.text('Open-source licenses'));
    await tester.pumpAndSettle();

    expect(find.byType(LicensePage), findsOneWidget);
    expect(
      find.textContaining('Licensed under the Apache License, Version 2.0'),
      findsOneWidget,
    );
  });
}
