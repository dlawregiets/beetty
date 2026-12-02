import 'package:beetty/core/models.dart';
import 'package:beetty/data/database.dart';
import 'package:drift/native.dart';
import 'package:flutter_test/flutter_test.dart';

StoredMessage _message(String id, {String topic = 'beetty/share'}) {
  return StoredMessage(
    dedupeKey: 'test:$id',
    id: id,
    topic: topic,
    topicLabel: 'Share',
    title: 'Title $id',
    body: 'Body $id',
    rawPayload: 'Body $id',
    receivedAtEpochMillis: 0,
    retained: false,
  );
}

void main() {
  late AppDatabase database;

  setUp(() {
    database = AppDatabase(NativeDatabase.memory());
  });

  tearDown(() async {
    await database.close();
  });

  test('dismissAll returns the ids it hid and can be undone', () async {
    await database.insertIfNew(_message('a'));
    await database.insertIfNew(_message('b'));
    expect(await database.recent(200), hasLength(2));

    final ids = await database.dismissAll();
    expect(ids, hasLength(2));
    expect(await database.recent(200), isEmpty);
    // Second call is a no-op: nothing left to dismiss.
    expect(await database.dismissAll(), isEmpty);

    await database.restore(ids);
    expect((await database.recent(200)).map((m) => m.id).toSet(), {'a', 'b'});
  });

  test('dismissAll with a topic filter hides only that topic', () async {
    await database.insertIfNew(_message('a'));
    await database.insertIfNew(_message('b', topic: 'beetty/alerts'));

    expect(await database.dismissAll(topicFilter: 'beetty/alerts'), ['b']);
    expect((await database.recent(200)).map((m) => m.id), ['a']);
  });

  test('single dismiss leaves the rest visible', () async {
    await database.insertIfNew(_message('a'));
    await database.insertIfNew(_message('b'));

    await database.dismiss('a');
    final remaining = await database.recent(200);
    expect(remaining.map((m) => m.id), ['b']);
  });

  test(
    'a version-1 database drops the schema columns and keeps messages',
    () async {
      var seeded = false;
      final legacy = AppDatabase(
        NativeDatabase.memory(
          setup: (raw) {
            if (seeded) return;
            seeded = true;
            raw.execute('''
            CREATE TABLE message (
              dedupe_key TEXT NOT NULL,
              id TEXT NOT NULL,
              topic TEXT NOT NULL,
              topic_label TEXT NOT NULL,
              title TEXT NOT NULL,
              body TEXT NOT NULL,
              raw_payload TEXT NOT NULL,
              received_at INTEGER NOT NULL,
              schema_status TEXT NOT NULL,
              schema_errors TEXT NOT NULL,
              retained INTEGER NOT NULL,
              dismissed INTEGER NOT NULL DEFAULT 0,
              PRIMARY KEY (dedupe_key)
            )
          ''');
            raw.execute(
              "INSERT INTO message VALUES "
              "('old', 'old', 'a', 'A', 'Old', 'Old body', 'Old body', 0, "
              "'INVALID', 'bad', 0, 0)",
            );
            raw.execute('PRAGMA user_version = 1');
          },
        ),
      );
      addTearDown(legacy.close);

      final messages = await legacy.recent(200);
      expect(messages.map((m) => m.id), ['old']);
      // The upgraded table accepts new inserts without the dropped columns.
      expect(await legacy.insertIfNew(_message('new')), isTrue);
      final columns = await legacy
          .customSelect("PRAGMA table_info('message')")
          .get();
      expect(
        columns.map((row) => row.read<String>('name')),
        isNot(contains('schema_status')),
      );
      expect(
        columns.map((row) => row.read<String>('name')),
        isNot(contains('schema_errors')),
      );
    },
  );
}
