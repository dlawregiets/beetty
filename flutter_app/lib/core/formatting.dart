import 'dart:convert';

import 'models.dart';

String formatTime(DateTime dateTime) {
  final local = dateTime.toLocal();
  return '${local.hour.toString().padLeft(2, '0')}:'
      '${local.minute.toString().padLeft(2, '0')}';
}

String formatFullTime(DateTime dateTime) {
  final local = dateTime.toLocal();
  return '${local.year}-'
      '${local.month.toString().padLeft(2, '0')}-'
      '${local.day.toString().padLeft(2, '0')} '
      '${local.hour.toString().padLeft(2, '0')}:'
      '${local.minute.toString().padLeft(2, '0')}';
}

String connectionLabel(BeettyConnectionState state) {
  return switch (state) {
    BeettyDisconnected() => 'Disconnected',
    BeettyConnecting() => 'Connecting…',
    BeettyConnected(:final warning?) => 'Connected ($warning)',
    BeettyConnected() => 'Connected',
    BeettyReconnecting(:final reason?) =>
      'Reconnecting in ${state.nextDelaySeconds}s ($reason)',
    BeettyReconnecting() => 'Reconnecting in ${state.nextDelaySeconds}s',
    BeettyPaused() => state.reason,
    BeettyFailed() => 'Error: ${state.message}',
  };
}

/// The aggregate connection label for the header and the Android service:
/// with one active broker exactly [connectionLabel]; with several, `Connected`
/// when all are up and `<k>/<n> connected` otherwise. A pause (which applies
/// to every broker at once) shows its reason.
String connectionSummaryLabel(
  BeettyConnectionState aggregate,
  Map<String, BeettyConnectionState> brokers,
) {
  if (brokers.length < 2 || aggregate is BeettyPaused) {
    return connectionLabel(aggregate);
  }
  final connected = brokers.values.whereType<BeettyConnected>().length;
  if (connected == brokers.length) return 'Connected';
  return '$connected/${brokers.length} connected';
}

/// Settings status-bar text: the URL of the only broker, or a broker count.
String brokerStatusText(BeettyConfig config) {
  if (config.brokers.length == 1) {
    return 'Broker ${config.brokers.single.url}';
  }
  return '${config.brokers.length} brokers';
}

/// Day heading for a message timestamp: Today, Yesterday, or a date.
String formatDayLabel(DateTime date, {DateTime? now}) {
  final today = (now ?? DateTime.now()).toLocal();
  final day = date.toLocal();
  final startOfToday = DateTime(today.year, today.month, today.day);
  final startOfDay = DateTime(day.year, day.month, day.day);
  final difference = startOfToday.difference(startOfDay).inDays;
  if (difference == 0) return 'Today';
  if (difference == 1) return 'Yesterday';
  const months = [
    'Jan',
    'Feb',
    'Mar',
    'Apr',
    'May',
    'Jun',
    'Jul',
    'Aug',
    'Sep',
    'Oct',
    'Nov',
    'Dec',
  ];
  final label = '${months[day.month - 1]} ${day.day}';
  return day.year == today.year ? label : '$label, ${day.year}';
}

/// Maximum body size rendered on the message detail page.
const maxDisplayBodyBytes = 100 * 1024;

/// Caps [body] at roughly [maxBytes] UTF-8 bytes so pathological payloads
/// cannot stall the renderer. Decoding with `allowMalformed` keeps a cut
/// that lands mid-character safe; a replacement character can add a byte or
/// two past the cap. Returns the text to display and whether it was cut.
({String text, bool truncated}) truncateBodyForDisplay(
  String body, [
  int maxBytes = maxDisplayBodyBytes,
]) {
  final bytes = utf8.encode(body);
  if (bytes.length <= maxBytes) return (text: body, truncated: false);
  return (
    text: utf8.decode(bytes.sublist(0, maxBytes), allowMalformed: true),
    truncated: true,
  );
}
