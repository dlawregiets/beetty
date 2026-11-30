// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'database.dart';

// ignore_for_file: type=lint
class $MessagesTable extends Messages with TableInfo<$MessagesTable, Message> {
  @override
  final GeneratedDatabase attachedDatabase;
  final String? _alias;
  $MessagesTable(this.attachedDatabase, [this._alias]);
  static const VerificationMeta _dedupeKeyMeta = const VerificationMeta(
    'dedupeKey',
  );
  @override
  late final GeneratedColumn<String> dedupeKey = GeneratedColumn<String>(
    'dedupe_key',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _idMeta = const VerificationMeta('id');
  @override
  late final GeneratedColumn<String> id = GeneratedColumn<String>(
    'id',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _topicMeta = const VerificationMeta('topic');
  @override
  late final GeneratedColumn<String> topic = GeneratedColumn<String>(
    'topic',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _topicLabelMeta = const VerificationMeta(
    'topicLabel',
  );
  @override
  late final GeneratedColumn<String> topicLabel = GeneratedColumn<String>(
    'topic_label',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _titleMeta = const VerificationMeta('title');
  @override
  late final GeneratedColumn<String> title = GeneratedColumn<String>(
    'title',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _bodyMeta = const VerificationMeta('body');
  @override
  late final GeneratedColumn<String> body = GeneratedColumn<String>(
    'body',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _rawPayloadMeta = const VerificationMeta(
    'rawPayload',
  );
  @override
  late final GeneratedColumn<String> rawPayload = GeneratedColumn<String>(
    'raw_payload',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _receivedAtMeta = const VerificationMeta(
    'receivedAt',
  );
  @override
  late final GeneratedColumn<int> receivedAt = GeneratedColumn<int>(
    'received_at',
    aliasedName,
    false,
    type: DriftSqlType.int,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _retainedMeta = const VerificationMeta(
    'retained',
  );
  @override
  late final GeneratedColumn<int> retained = GeneratedColumn<int>(
    'retained',
    aliasedName,
    false,
    type: DriftSqlType.int,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _dismissedMeta = const VerificationMeta(
    'dismissed',
  );
  @override
  late final GeneratedColumn<int> dismissed = GeneratedColumn<int>(
    'dismissed',
    aliasedName,
    false,
    type: DriftSqlType.int,
    requiredDuringInsert: false,
    defaultValue: const Constant(0),
  );
  @override
  List<GeneratedColumn> get $columns => [
    dedupeKey,
    id,
    topic,
    topicLabel,
    title,
    body,
    rawPayload,
    receivedAt,
    retained,
    dismissed,
  ];
  @override
  String get aliasedName => _alias ?? actualTableName;
  @override
  String get actualTableName => $name;
  static const String $name = 'message';
  @override
  VerificationContext validateIntegrity(
    Insertable<Message> instance, {
    bool isInserting = false,
  }) {
    final context = VerificationContext();
    final data = instance.toColumns(true);
    if (data.containsKey('dedupe_key')) {
      context.handle(
        _dedupeKeyMeta,
        dedupeKey.isAcceptableOrUnknown(data['dedupe_key']!, _dedupeKeyMeta),
      );
    } else if (isInserting) {
      context.missing(_dedupeKeyMeta);
    }
    if (data.containsKey('id')) {
      context.handle(_idMeta, id.isAcceptableOrUnknown(data['id']!, _idMeta));
    } else if (isInserting) {
      context.missing(_idMeta);
    }
    if (data.containsKey('topic')) {
      context.handle(
        _topicMeta,
        topic.isAcceptableOrUnknown(data['topic']!, _topicMeta),
      );
    } else if (isInserting) {
      context.missing(_topicMeta);
    }
    if (data.containsKey('topic_label')) {
      context.handle(
        _topicLabelMeta,
        topicLabel.isAcceptableOrUnknown(data['topic_label']!, _topicLabelMeta),
      );
    } else if (isInserting) {
      context.missing(_topicLabelMeta);
    }
    if (data.containsKey('title')) {
      context.handle(
        _titleMeta,
        title.isAcceptableOrUnknown(data['title']!, _titleMeta),
      );
    } else if (isInserting) {
      context.missing(_titleMeta);
    }
    if (data.containsKey('body')) {
      context.handle(
        _bodyMeta,
        body.isAcceptableOrUnknown(data['body']!, _bodyMeta),
      );
    } else if (isInserting) {
      context.missing(_bodyMeta);
    }
    if (data.containsKey('raw_payload')) {
      context.handle(
        _rawPayloadMeta,
        rawPayload.isAcceptableOrUnknown(data['raw_payload']!, _rawPayloadMeta),
      );
    } else if (isInserting) {
      context.missing(_rawPayloadMeta);
    }
    if (data.containsKey('received_at')) {
      context.handle(
        _receivedAtMeta,
        receivedAt.isAcceptableOrUnknown(data['received_at']!, _receivedAtMeta),
      );
    } else if (isInserting) {
      context.missing(_receivedAtMeta);
    }
    if (data.containsKey('retained')) {
      context.handle(
        _retainedMeta,
        retained.isAcceptableOrUnknown(data['retained']!, _retainedMeta),
      );
    } else if (isInserting) {
      context.missing(_retainedMeta);
    }
    if (data.containsKey('dismissed')) {
      context.handle(
        _dismissedMeta,
        dismissed.isAcceptableOrUnknown(data['dismissed']!, _dismissedMeta),
      );
    }
    return context;
  }

  @override
  Set<GeneratedColumn> get $primaryKey => {dedupeKey};
  @override
  Message map(Map<String, dynamic> data, {String? tablePrefix}) {
    final effectivePrefix = tablePrefix != null ? '$tablePrefix.' : '';
    return Message(
      dedupeKey: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}dedupe_key'],
      )!,
      id: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}id'],
      )!,
      topic: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}topic'],
      )!,
      topicLabel: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}topic_label'],
      )!,
      title: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}title'],
      )!,
      body: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}body'],
      )!,
      rawPayload: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}raw_payload'],
      )!,
      receivedAt: attachedDatabase.typeMapping.read(
        DriftSqlType.int,
        data['${effectivePrefix}received_at'],
      )!,
      retained: attachedDatabase.typeMapping.read(
        DriftSqlType.int,
        data['${effectivePrefix}retained'],
      )!,
      dismissed: attachedDatabase.typeMapping.read(
        DriftSqlType.int,
        data['${effectivePrefix}dismissed'],
      )!,
    );
  }

  @override
  $MessagesTable createAlias(String alias) {
    return $MessagesTable(attachedDatabase, alias);
  }
}

class Message extends DataClass implements Insertable<Message> {
  final String dedupeKey;
  final String id;
  final String topic;
  final String topicLabel;
  final String title;
  final String body;
  final String rawPayload;
  final int receivedAt;
  final int retained;
  final int dismissed;
  const Message({
    required this.dedupeKey,
    required this.id,
    required this.topic,
    required this.topicLabel,
    required this.title,
    required this.body,
    required this.rawPayload,
    required this.receivedAt,
    required this.retained,
    required this.dismissed,
  });
  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    map['dedupe_key'] = Variable<String>(dedupeKey);
    map['id'] = Variable<String>(id);
    map['topic'] = Variable<String>(topic);
    map['topic_label'] = Variable<String>(topicLabel);
    map['title'] = Variable<String>(title);
    map['body'] = Variable<String>(body);
    map['raw_payload'] = Variable<String>(rawPayload);
    map['received_at'] = Variable<int>(receivedAt);
    map['retained'] = Variable<int>(retained);
    map['dismissed'] = Variable<int>(dismissed);
    return map;
  }

  MessagesCompanion toCompanion(bool nullToAbsent) {
    return MessagesCompanion(
      dedupeKey: Value(dedupeKey),
      id: Value(id),
      topic: Value(topic),
      topicLabel: Value(topicLabel),
      title: Value(title),
      body: Value(body),
      rawPayload: Value(rawPayload),
      receivedAt: Value(receivedAt),
      retained: Value(retained),
      dismissed: Value(dismissed),
    );
  }

  factory Message.fromJson(
    Map<String, dynamic> json, {
    ValueSerializer? serializer,
  }) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return Message(
      dedupeKey: serializer.fromJson<String>(json['dedupeKey']),
      id: serializer.fromJson<String>(json['id']),
      topic: serializer.fromJson<String>(json['topic']),
      topicLabel: serializer.fromJson<String>(json['topicLabel']),
      title: serializer.fromJson<String>(json['title']),
      body: serializer.fromJson<String>(json['body']),
      rawPayload: serializer.fromJson<String>(json['rawPayload']),
      receivedAt: serializer.fromJson<int>(json['receivedAt']),
      retained: serializer.fromJson<int>(json['retained']),
      dismissed: serializer.fromJson<int>(json['dismissed']),
    );
  }
  @override
  Map<String, dynamic> toJson({ValueSerializer? serializer}) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return <String, dynamic>{
      'dedupeKey': serializer.toJson<String>(dedupeKey),
      'id': serializer.toJson<String>(id),
      'topic': serializer.toJson<String>(topic),
      'topicLabel': serializer.toJson<String>(topicLabel),
      'title': serializer.toJson<String>(title),
      'body': serializer.toJson<String>(body),
      'rawPayload': serializer.toJson<String>(rawPayload),
      'receivedAt': serializer.toJson<int>(receivedAt),
      'retained': serializer.toJson<int>(retained),
      'dismissed': serializer.toJson<int>(dismissed),
    };
  }

  Message copyWith({
    String? dedupeKey,
    String? id,
    String? topic,
    String? topicLabel,
    String? title,
    String? body,
    String? rawPayload,
    int? receivedAt,
    int? retained,
    int? dismissed,
  }) => Message(
    dedupeKey: dedupeKey ?? this.dedupeKey,
    id: id ?? this.id,
    topic: topic ?? this.topic,
    topicLabel: topicLabel ?? this.topicLabel,
    title: title ?? this.title,
    body: body ?? this.body,
    rawPayload: rawPayload ?? this.rawPayload,
    receivedAt: receivedAt ?? this.receivedAt,
    retained: retained ?? this.retained,
    dismissed: dismissed ?? this.dismissed,
  );
  Message copyWithCompanion(MessagesCompanion data) {
    return Message(
      dedupeKey: data.dedupeKey.present ? data.dedupeKey.value : this.dedupeKey,
      id: data.id.present ? data.id.value : this.id,
      topic: data.topic.present ? data.topic.value : this.topic,
      topicLabel: data.topicLabel.present
          ? data.topicLabel.value
          : this.topicLabel,
      title: data.title.present ? data.title.value : this.title,
      body: data.body.present ? data.body.value : this.body,
      rawPayload: data.rawPayload.present
          ? data.rawPayload.value
          : this.rawPayload,
      receivedAt: data.receivedAt.present
          ? data.receivedAt.value
          : this.receivedAt,
      retained: data.retained.present ? data.retained.value : this.retained,
      dismissed: data.dismissed.present ? data.dismissed.value : this.dismissed,
    );
  }

  @override
  String toString() {
    return (StringBuffer('Message(')
          ..write('dedupeKey: $dedupeKey, ')
          ..write('id: $id, ')
          ..write('topic: $topic, ')
          ..write('topicLabel: $topicLabel, ')
          ..write('title: $title, ')
          ..write('body: $body, ')
          ..write('rawPayload: $rawPayload, ')
          ..write('receivedAt: $receivedAt, ')
          ..write('retained: $retained, ')
          ..write('dismissed: $dismissed')
          ..write(')'))
        .toString();
  }

  @override
  int get hashCode => Object.hash(
    dedupeKey,
    id,
    topic,
    topicLabel,
    title,
    body,
    rawPayload,
    receivedAt,
    retained,
    dismissed,
  );
  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      (other is Message &&
          other.dedupeKey == this.dedupeKey &&
          other.id == this.id &&
          other.topic == this.topic &&
          other.topicLabel == this.topicLabel &&
          other.title == this.title &&
          other.body == this.body &&
          other.rawPayload == this.rawPayload &&
          other.receivedAt == this.receivedAt &&
          other.retained == this.retained &&
          other.dismissed == this.dismissed);
}

class MessagesCompanion extends UpdateCompanion<Message> {
  final Value<String> dedupeKey;
  final Value<String> id;
  final Value<String> topic;
  final Value<String> topicLabel;
  final Value<String> title;
  final Value<String> body;
  final Value<String> rawPayload;
  final Value<int> receivedAt;
  final Value<int> retained;
  final Value<int> dismissed;
  final Value<int> rowid;
  const MessagesCompanion({
    this.dedupeKey = const Value.absent(),
    this.id = const Value.absent(),
    this.topic = const Value.absent(),
    this.topicLabel = const Value.absent(),
    this.title = const Value.absent(),
    this.body = const Value.absent(),
    this.rawPayload = const Value.absent(),
    this.receivedAt = const Value.absent(),
    this.retained = const Value.absent(),
    this.dismissed = const Value.absent(),
    this.rowid = const Value.absent(),
  });
  MessagesCompanion.insert({
    required String dedupeKey,
    required String id,
    required String topic,
    required String topicLabel,
    required String title,
    required String body,
    required String rawPayload,
    required int receivedAt,
    required int retained,
    this.dismissed = const Value.absent(),
    this.rowid = const Value.absent(),
  }) : dedupeKey = Value(dedupeKey),
       id = Value(id),
       topic = Value(topic),
       topicLabel = Value(topicLabel),
       title = Value(title),
       body = Value(body),
       rawPayload = Value(rawPayload),
       receivedAt = Value(receivedAt),
       retained = Value(retained);
  static Insertable<Message> custom({
    Expression<String>? dedupeKey,
    Expression<String>? id,
    Expression<String>? topic,
    Expression<String>? topicLabel,
    Expression<String>? title,
    Expression<String>? body,
    Expression<String>? rawPayload,
    Expression<int>? receivedAt,
    Expression<int>? retained,
    Expression<int>? dismissed,
    Expression<int>? rowid,
  }) {
    return RawValuesInsertable({
      if (dedupeKey != null) 'dedupe_key': dedupeKey,
      if (id != null) 'id': id,
      if (topic != null) 'topic': topic,
      if (topicLabel != null) 'topic_label': topicLabel,
      if (title != null) 'title': title,
      if (body != null) 'body': body,
      if (rawPayload != null) 'raw_payload': rawPayload,
      if (receivedAt != null) 'received_at': receivedAt,
      if (retained != null) 'retained': retained,
      if (dismissed != null) 'dismissed': dismissed,
      if (rowid != null) 'rowid': rowid,
    });
  }

  MessagesCompanion copyWith({
    Value<String>? dedupeKey,
    Value<String>? id,
    Value<String>? topic,
    Value<String>? topicLabel,
    Value<String>? title,
    Value<String>? body,
    Value<String>? rawPayload,
    Value<int>? receivedAt,
    Value<int>? retained,
    Value<int>? dismissed,
    Value<int>? rowid,
  }) {
    return MessagesCompanion(
      dedupeKey: dedupeKey ?? this.dedupeKey,
      id: id ?? this.id,
      topic: topic ?? this.topic,
      topicLabel: topicLabel ?? this.topicLabel,
      title: title ?? this.title,
      body: body ?? this.body,
      rawPayload: rawPayload ?? this.rawPayload,
      receivedAt: receivedAt ?? this.receivedAt,
      retained: retained ?? this.retained,
      dismissed: dismissed ?? this.dismissed,
      rowid: rowid ?? this.rowid,
    );
  }

  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    if (dedupeKey.present) {
      map['dedupe_key'] = Variable<String>(dedupeKey.value);
    }
    if (id.present) {
      map['id'] = Variable<String>(id.value);
    }
    if (topic.present) {
      map['topic'] = Variable<String>(topic.value);
    }
    if (topicLabel.present) {
      map['topic_label'] = Variable<String>(topicLabel.value);
    }
    if (title.present) {
      map['title'] = Variable<String>(title.value);
    }
    if (body.present) {
      map['body'] = Variable<String>(body.value);
    }
    if (rawPayload.present) {
      map['raw_payload'] = Variable<String>(rawPayload.value);
    }
    if (receivedAt.present) {
      map['received_at'] = Variable<int>(receivedAt.value);
    }
    if (retained.present) {
      map['retained'] = Variable<int>(retained.value);
    }
    if (dismissed.present) {
      map['dismissed'] = Variable<int>(dismissed.value);
    }
    if (rowid.present) {
      map['rowid'] = Variable<int>(rowid.value);
    }
    return map;
  }

  @override
  String toString() {
    return (StringBuffer('MessagesCompanion(')
          ..write('dedupeKey: $dedupeKey, ')
          ..write('id: $id, ')
          ..write('topic: $topic, ')
          ..write('topicLabel: $topicLabel, ')
          ..write('title: $title, ')
          ..write('body: $body, ')
          ..write('rawPayload: $rawPayload, ')
          ..write('receivedAt: $receivedAt, ')
          ..write('retained: $retained, ')
          ..write('dismissed: $dismissed, ')
          ..write('rowid: $rowid')
          ..write(')'))
        .toString();
  }
}

abstract class _$AppDatabase extends GeneratedDatabase {
  _$AppDatabase(QueryExecutor e) : super(e);
  $AppDatabaseManager get managers => $AppDatabaseManager(this);
  late final $MessagesTable messages = $MessagesTable(this);
  @override
  Iterable<TableInfo<Table, Object?>> get allTables =>
      allSchemaEntities.whereType<TableInfo<Table, Object?>>();
  @override
  List<DatabaseSchemaEntity> get allSchemaEntities => [messages];
}

typedef $$MessagesTableCreateCompanionBuilder = MessagesCompanion Function({
  required String dedupeKey,
  required String id,
  required String topic,
  required String topicLabel,
  required String title,
  required String body,
  required String rawPayload,
  required int receivedAt,
  required int retained,
  Value<int> dismissed,
  Value<int> rowid,
});
typedef $$MessagesTableUpdateCompanionBuilder = MessagesCompanion Function({
  Value<String> dedupeKey,
  Value<String> id,
  Value<String> topic,
  Value<String> topicLabel,
  Value<String> title,
  Value<String> body,
  Value<String> rawPayload,
  Value<int> receivedAt,
  Value<int> retained,
  Value<int> dismissed,
  Value<int> rowid,
});

class $$MessagesTableFilterComposer
    extends Composer<_$AppDatabase, $MessagesTable> {
  $$MessagesTableFilterComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  ColumnFilters<String> get dedupeKey => $composableBuilder(
    column: $table.dedupeKey,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get id => $composableBuilder(
    column: $table.id,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get topic => $composableBuilder(
    column: $table.topic,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get topicLabel => $composableBuilder(
    column: $table.topicLabel,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get title => $composableBuilder(
    column: $table.title,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get body => $composableBuilder(
    column: $table.body,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get rawPayload => $composableBuilder(
    column: $table.rawPayload,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<int> get receivedAt => $composableBuilder(
    column: $table.receivedAt,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<int> get retained => $composableBuilder(
    column: $table.retained,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<int> get dismissed => $composableBuilder(
    column: $table.dismissed,
    builder: (column) => ColumnFilters(column),
  );
}

class $$MessagesTableOrderingComposer
    extends Composer<_$AppDatabase, $MessagesTable> {
  $$MessagesTableOrderingComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  ColumnOrderings<String> get dedupeKey => $composableBuilder(
    column: $table.dedupeKey,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get id => $composableBuilder(
    column: $table.id,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get topic => $composableBuilder(
    column: $table.topic,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get topicLabel => $composableBuilder(
    column: $table.topicLabel,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get title => $composableBuilder(
    column: $table.title,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get body => $composableBuilder(
    column: $table.body,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get rawPayload => $composableBuilder(
    column: $table.rawPayload,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<int> get receivedAt => $composableBuilder(
    column: $table.receivedAt,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<int> get retained => $composableBuilder(
    column: $table.retained,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<int> get dismissed => $composableBuilder(
    column: $table.dismissed,
    builder: (column) => ColumnOrderings(column),
  );
}

class $$MessagesTableAnnotationComposer
    extends Composer<_$AppDatabase, $MessagesTable> {
  $$MessagesTableAnnotationComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  GeneratedColumn<String> get dedupeKey =>
      $composableBuilder(column: $table.dedupeKey, builder: (column) => column);

  GeneratedColumn<String> get id =>
      $composableBuilder(column: $table.id, builder: (column) => column);

  GeneratedColumn<String> get topic =>
      $composableBuilder(column: $table.topic, builder: (column) => column);

  GeneratedColumn<String> get topicLabel => $composableBuilder(
    column: $table.topicLabel,
    builder: (column) => column,
  );

  GeneratedColumn<String> get title =>
      $composableBuilder(column: $table.title, builder: (column) => column);

  GeneratedColumn<String> get body =>
      $composableBuilder(column: $table.body, builder: (column) => column);

  GeneratedColumn<String> get rawPayload => $composableBuilder(
    column: $table.rawPayload,
    builder: (column) => column,
  );

  GeneratedColumn<int> get receivedAt => $composableBuilder(
    column: $table.receivedAt,
    builder: (column) => column,
  );

  GeneratedColumn<int> get retained =>
      $composableBuilder(column: $table.retained, builder: (column) => column);

  GeneratedColumn<int> get dismissed =>
      $composableBuilder(column: $table.dismissed, builder: (column) => column);
}

class $$MessagesTableTableManager
    extends
        RootTableManager<
          _$AppDatabase,
          $MessagesTable,
          Message,
          $$MessagesTableFilterComposer,
          $$MessagesTableOrderingComposer,
          $$MessagesTableAnnotationComposer,
          $$MessagesTableCreateCompanionBuilder,
          $$MessagesTableUpdateCompanionBuilder,
          (Message, BaseReferences<_$AppDatabase, $MessagesTable, Message>),
          Message,
          PrefetchHooks Function()
        > {
  $$MessagesTableTableManager(_$AppDatabase db, $MessagesTable table)
    : super(
        TableManagerState(
          db: db,
          table: table,
          createFilteringComposer: () =>
              $$MessagesTableFilterComposer($db: db, $table: table),
          createOrderingComposer: () =>
              $$MessagesTableOrderingComposer($db: db, $table: table),
          createComputedFieldComposer: () =>
              $$MessagesTableAnnotationComposer($db: db, $table: table),
          updateCompanionCallback:
              ({
                Value<String> dedupeKey = const Value.absent(),
                Value<String> id = const Value.absent(),
                Value<String> topic = const Value.absent(),
                Value<String> topicLabel = const Value.absent(),
                Value<String> title = const Value.absent(),
                Value<String> body = const Value.absent(),
                Value<String> rawPayload = const Value.absent(),
                Value<int> receivedAt = const Value.absent(),
                Value<int> retained = const Value.absent(),
                Value<int> dismissed = const Value.absent(),
                Value<int> rowid = const Value.absent(),
              }) => MessagesCompanion(
                dedupeKey: dedupeKey,
                id: id,
                topic: topic,
                topicLabel: topicLabel,
                title: title,
                body: body,
                rawPayload: rawPayload,
                receivedAt: receivedAt,
                retained: retained,
                dismissed: dismissed,
                rowid: rowid,
              ),
          createCompanionCallback:
              ({
                required String dedupeKey,
                required String id,
                required String topic,
                required String topicLabel,
                required String title,
                required String body,
                required String rawPayload,
                required int receivedAt,
                required int retained,
                Value<int> dismissed = const Value.absent(),
                Value<int> rowid = const Value.absent(),
              }) => MessagesCompanion.insert(
                dedupeKey: dedupeKey,
                id: id,
                topic: topic,
                topicLabel: topicLabel,
                title: title,
                body: body,
                rawPayload: rawPayload,
                receivedAt: receivedAt,
                retained: retained,
                dismissed: dismissed,
                rowid: rowid,
              ),
          withReferenceMapper: (p0) => p0
              .map(
                (e) => (
                  e.readTable<$MessagesTable, Message>(table),
                  BaseReferences<_$AppDatabase, $MessagesTable, Message>(
                    db,
                    table,
                    e,
                  ),
                ),
              )
              .toList(),
          prefetchHooksCallback: null,
        ),
      );
}

typedef $$MessagesTableProcessedTableManager =
    ProcessedTableManager<
      _$AppDatabase,
      $MessagesTable,
      Message,
      $$MessagesTableFilterComposer,
      $$MessagesTableOrderingComposer,
      $$MessagesTableAnnotationComposer,
      $$MessagesTableCreateCompanionBuilder,
      $$MessagesTableUpdateCompanionBuilder,
      (Message, BaseReferences<_$AppDatabase, $MessagesTable, Message>),
      Message,
      PrefetchHooks Function()
    >;

class $AppDatabaseManager {
  final _$AppDatabase _db;
  $AppDatabaseManager(this._db);
  $$MessagesTableTableManager get messages =>
      $$MessagesTableTableManager(_db, _db.messages);
}
