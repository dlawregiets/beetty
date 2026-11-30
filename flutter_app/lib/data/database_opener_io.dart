import 'package:drift/drift.dart';
import 'package:drift/native.dart';

import '../core/platform_storage.dart';

Future<QueryExecutor> openBeettyDatabaseExecutor() async {
  final file = await beettyDatabaseFile();
  return NativeDatabase.createInBackground(file);
}
