import 'package:drift/drift.dart';

import '../core/models.dart';
import '../core/topic_matcher.dart';
import 'database_opener.dart';

part 'database.g.dart';

class Messages extends Table {
  @override
  String get tableName => 'message';

  TextColumn get dedupeKey => text().named('dedupe_key')();
  TextColumn get id => text()();
  TextColumn get topic => text()();
  TextColumn get topicLabel => text().named('topic_label')();
  TextColumn get title => text()();
  TextColumn get body => text()();
  TextColumn get rawPayload => text().named('raw_payload')();
  IntColumn get receivedAt => integer().named('received_at')();
  IntColumn get retained => integer()();
  IntColumn get dismissed => integer().withDefault(const Constant(0))();

  @override
  Set<Column> get primaryKey => {dedupeKey};
}

@DriftDatabase(tables: [Messages])
class AppDatabase extends _$AppDatabase {
  AppDatabase(super.e);

  /// Opens the platform database: SQLite on native, drift WASM on the web.
  static Future<AppDatabase> open() async {
    return AppDatabase(await openBeettyDatabaseExecutor());
  }

  @override
  int get schemaVersion => 2;

  @override
  MigrationStrategy get migration => MigrationStrategy(
    onCreate: (m) async {
      await m.createAll();
    },
    onUpgrade: (m, from, to) async {
      if (from < 2) {
        // Drops the retired schema_status and schema_errors columns; every
        // other column is copied over as-is.
        await m.alterTable(TableMigration(messages));
      }
    },
  );

  Future<bool> insertIfNew(StoredMessage message) async {
    final existing =
        await (select(messages)
              ..where((t) => t.dedupeKey.equals(message.dedupeKey))
              ..limit(1))
            .getSingleOrNull();
    if (existing != null) return false;
    await into(messages).insert(_toCompanion(message));
    return true;
  }

  Future<List<StoredMessage>> recent(int limit) async {
    final rows =
        await (select(messages)
              ..where((t) => t.dismissed.equals(0))
              ..orderBy([(t) => OrderingTerm.desc(t.receivedAt)])
              ..limit(limit))
            .get();
    return rows.map(_toStored).toList(growable: false);
  }

  Future<StoredMessage?> findById(String messageId) async {
    final row =
        await (select(messages)
              ..where((t) => t.id.equals(messageId) & t.dismissed.equals(0))
              ..limit(1))
            .getSingleOrNull();
    return row == null ? null : _toStored(row);
  }

  Future<int> dismiss(String messageId) {
    return (update(messages)..where((t) => t.id.equals(messageId))).write(
      const MessagesCompanion(dismissed: Value(1)),
    );
  }

  /// Hides every visible message matching [topicFilter] (null: every topic);
  /// returns the ids so the caller can undo.
  Future<List<String>> dismissAll({String? topicFilter}) async {
    final visible = await (select(
      messages,
    )..where((t) => t.dismissed.equals(0))).get();
    final ids = visible
        .where(
          (row) =>
              topicFilter == null ||
              TopicMatcher.matches(topicFilter, row.topic),
        )
        .map((row) => row.id)
        .toList(growable: false);
    if (ids.isEmpty) return ids;
    await (update(messages)..where((t) => t.id.isIn(ids))).write(
      const MessagesCompanion(dismissed: Value(1)),
    );
    return ids;
  }

  /// Brings dismissed messages back into the feed.
  Future<int> restore(Iterable<String> messageIds) {
    final ids = messageIds.toList(growable: false);
    if (ids.isEmpty) return Future.value(0);
    return (update(messages)..where((t) => t.id.isIn(ids))).write(
      const MessagesCompanion(dismissed: Value(0)),
    );
  }

  Future<void> prune(int maxMessages, int cutoffEpochMillis) async {
    await (delete(
      messages,
    )..where((t) => t.receivedAt.isSmallerThanValue(cutoffEpochMillis))).go();
    await customStatement(
      'DELETE FROM message WHERE dedupe_key IN ('
      'SELECT dedupe_key FROM message ORDER BY received_at DESC LIMIT -1 OFFSET ?'
      ')',
      [maxMessages],
    );
  }

  Future<int> count() async {
    final expression = messages.dedupeKey.count();
    final query = selectOnly(messages)..addColumns([expression]);
    return (await query.getSingle()).read(expression) ?? 0;
  }

  MessagesCompanion _toCompanion(StoredMessage message) {
    return MessagesCompanion.insert(
      dedupeKey: message.dedupeKey,
      id: message.id,
      topic: message.topic,
      topicLabel: message.topicLabel,
      title: message.title,
      body: message.body,
      rawPayload: message.rawPayload,
      receivedAt: message.receivedAtEpochMillis,
      retained: message.retained ? 1 : 0,
    );
  }

  StoredMessage _toStored(Message row) {
    return StoredMessage(
      dedupeKey: row.dedupeKey,
      id: row.id,
      topic: row.topic,
      topicLabel: row.topicLabel,
      title: row.title,
      body: row.body,
      rawPayload: row.rawPayload,
      receivedAtEpochMillis: row.receivedAt,
      retained: row.retained != 0,
    );
  }
}
