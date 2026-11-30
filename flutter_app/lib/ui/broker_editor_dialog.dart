import 'package:flutter/foundation.dart' show kIsWeb;
import 'package:flutter/material.dart';

import '../core/broker_url.dart';
import '../core/models.dart';
import '../theme/beetty_theme.dart';

/// Opens the broker editor. [broker] is null for a new broker; the result is
/// the edited broker (a new one has an empty id for the caller to assign),
/// or null when cancelled.
Future<BrokerConfig?> showBrokerEditor(
  BuildContext context, {
  BrokerConfig? broker,
}) {
  return showDialog<BrokerConfig>(
    context: context,
    builder: (context) => _BrokerEditorDialog(broker: broker),
  );
}

class _BrokerEditorDialog extends StatefulWidget {
  const _BrokerEditorDialog({required this.broker});

  final BrokerConfig? broker;

  @override
  State<_BrokerEditorDialog> createState() => _BrokerEditorDialogState();
}

class _BrokerEditorDialogState extends State<_BrokerEditorDialog> {
  late final BrokerConfig _initial =
      widget.broker ??
      BrokerConfig(
        id: '',
        url: defaultBrokerUrl(browser: kIsWeb),
      );
  late final _name = TextEditingController(text: _initial.name);
  late final _url = TextEditingController(text: _initial.url);
  late final _username = TextEditingController(text: _initial.username);
  late final _password = TextEditingController(text: _initial.password);
  late final _keepAlive = TextEditingController(
    text: _initial.keepAliveSeconds.toString(),
  );
  late var _cleanSession = _initial.cleanSession;
  String? _urlError;
  String? _keepAliveError;

  @override
  void dispose() {
    _name.dispose();
    _url.dispose();
    _username.dispose();
    _password.dispose();
    _keepAlive.dispose();
    super.dispose();
  }

  void _save() {
    final keepAlive = int.tryParse(_keepAlive.text.trim());
    setState(() {
      _urlError = brokerUrlError(_url.text, browser: kIsWeb);
      _keepAliveError = keepAlive == null || keepAlive < 5 || keepAlive > 3600
          ? 'Keepalive must be between 5 and 3600 seconds'
          : null;
    });
    if (_urlError != null || _keepAliveError != null) return;
    Navigator.pop(
      context,
      _initial.copyWith(
        name: _name.text.trim(),
        url: _url.text.trim(),
        username: _username.text,
        password: _password.text,
        keepAliveSeconds: keepAlive,
        cleanSession: _cleanSession,
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: Text(widget.broker == null ? 'Add broker' : 'Edit broker'),
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            TextField(
              controller: _name,
              decoration: const InputDecoration(labelText: 'Name'),
            ),
            const SizedBox(height: 10),
            TextField(
              controller: _url,
              decoration: InputDecoration(
                labelText: 'URL',
                errorText: _urlError,
                helperText: kIsWeb
                    ? 'Browser builds need an MQTT WebSocket URL: '
                          'ws:// or wss://'
                    : 'MQTT over TCP: mqtt:// or mqtts://',
              ),
            ),
            const SizedBox(height: 10),
            TextField(
              controller: _username,
              decoration: const InputDecoration(
                labelText: 'Username (optional)',
              ),
            ),
            const SizedBox(height: 10),
            TextField(
              controller: _password,
              obscureText: true,
              decoration: const InputDecoration(
                labelText: 'Password (optional)',
              ),
            ),
            const SizedBox(height: 10),
            TextField(
              controller: _keepAlive,
              keyboardType: TextInputType.number,
              decoration: InputDecoration(
                labelText: 'Keepalive seconds',
                errorText: _keepAliveError,
              ),
            ),
            SwitchListTile(
              contentPadding: EdgeInsets.zero,
              value: _cleanSession,
              onChanged: (value) => setState(() => _cleanSession = value),
              title: const Text('Clean session'),
              subtitle: Text(
                'Off keeps queued messages while this device is offline.',
                style: Theme.of(context).textTheme.bodySmall
                    ?.copyWith(color: beettyMuted),
              ),
            ),
          ],
        ),
      ),
      actions: [
        OutlinedButton(
          onPressed: () => Navigator.pop(context),
          child: const Text('Cancel'),
        ),
        FilledButton(onPressed: _save, child: const Text('Save broker')),
      ],
    );
  }
}
