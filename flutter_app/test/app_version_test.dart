import 'package:beetty/core/app_version.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('formats the full version with build number', () {
    expect(formatAppVersion(version: '1.6.3', buildNumber: '23'), '1.6.3 (23)');
  });

  test('omits the build number when it is missing', () {
    expect(formatAppVersion(version: '1.6.3', buildNumber: ''), '1.6.3');
    expect(formatAppVersion(version: '1.6.3', buildNumber: '  '), '1.6.3');
  });

  test('falls back to dev without a version', () {
    expect(formatAppVersion(version: '', buildNumber: '23'), 'dev');
    expect(formatAppVersion(version: '  ', buildNumber: ''), 'dev');
  });
}
