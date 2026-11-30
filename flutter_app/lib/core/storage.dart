/// Platform-backed persistence for Beetty's config.
///
/// Native builds use files in the app support directory. Web builds store the
/// same text in browser local storage, so the rest of the app can stay
/// platform-agnostic.
abstract interface class BeettyStorage {
  /// Returns the saved config JSON, or `null` when no config exists yet.
  Future<String?> readConfig();

  Future<void> writeConfig(String contents);

  /// Returns the version-1 config kept when it was migrated, if any.
  Future<String?> readConfigBackup();

  /// Keeps the original version-1 config before its migrated form is saved.
  Future<void> writeConfigBackup(String contents);
}
