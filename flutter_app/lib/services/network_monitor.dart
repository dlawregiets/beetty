import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';

import '../core/platform.dart';

/// The device's default network as far as connecting to brokers goes.
@immutable
class NetworkStatus {
  const NetworkStatus({required this.online, required this.wifi, this.id});

  /// Used until the platform reports, and on platforms that never do.
  static const assumeOnline = NetworkStatus(online: true, wifi: true);

  /// A default network with internet access exists.
  final bool online;

  /// The default network is Wi-Fi or Ethernet, not mobile data.
  final bool wifi;

  /// Identifies the default network; a change means existing sockets are
  /// likely dead even though the device stayed online.
  final String? id;

  factory NetworkStatus.fromMap(Map<Object?, Object?> map) => NetworkStatus(
    online: map['online'] == true,
    wifi: map['wifi'] == true,
    id: map['id'] as String?,
  );

  @override
  bool operator ==(Object other) =>
      other is NetworkStatus &&
      other.online == online &&
      other.wifi == wifi &&
      other.id == id;

  @override
  int get hashCode => Object.hash(online, wifi, id);

  @override
  String toString() => 'NetworkStatus(online: $online, wifi: $wifi, id: $id)';
}

/// Reports the default network: its current status on listen, then changes.
abstract class NetworkMonitor {
  Stream<NetworkStatus> watch();

  /// Android reports through `ConnectivityManager`; elsewhere the network is
  /// assumed to be always available.
  factory NetworkMonitor.platform() =>
      isAndroidApp ? const _AndroidNetworkMonitor() : const _AlwaysOnline();

  const factory NetworkMonitor.alwaysOnline() = _AlwaysOnline;
}

class _AlwaysOnline implements NetworkMonitor {
  const _AlwaysOnline();

  @override
  Stream<NetworkStatus> watch() => const Stream.empty();
}

class _AndroidNetworkMonitor implements NetworkMonitor {
  const _AndroidNetworkMonitor();

  static const _channel = EventChannel('beetty/network');

  @override
  Stream<NetworkStatus> watch() => _channel
      .receiveBroadcastStream()
      .where((event) => event is Map)
      .map((event) => NetworkStatus.fromMap(event as Map<Object?, Object?>))
      // The monitor is best-effort: on errors keep the last known status.
      .handleError((Object _) {});
}
