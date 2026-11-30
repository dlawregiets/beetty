/// Formats the app version for display, e.g. "1.6.3 (23)".
///
/// Falls back to "dev" when no version is known (for example a web build
/// served without its generated version.json).
String formatAppVersion({
  required String version,
  required String buildNumber,
}) {
  final cleanVersion = version.trim();
  final cleanBuild = buildNumber.trim();
  if (cleanVersion.isEmpty) return 'dev';
  if (cleanBuild.isEmpty) return cleanVersion;
  return '$cleanVersion ($cleanBuild)';
}
