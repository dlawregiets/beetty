import 'package:beetty/ui/widgets.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  testWidgets('the undo snackbar disappears on its own', (tester) async {
    final messengerKey = GlobalKey<ScaffoldMessengerState>();
    await tester.pumpWidget(
      MaterialApp(
        scaffoldMessengerKey: messengerKey,
        home: const Scaffold(body: SizedBox.shrink()),
      ),
    );

    messengerKey.currentState!.showSnackBar(
      undoSnackBar(message: 'Message dismissed', onUndo: () {}),
    );
    await tester.pumpAndSettle();
    expect(find.text('Message dismissed'), findsOneWidget);
    expect(find.text('Undo'), findsOneWidget);

    // Well past the duration: a snackbar with an action must still go away.
    await tester.pump(const Duration(seconds: 6));
    await tester.pumpAndSettle();
    expect(find.text('Message dismissed'), findsNothing);
  });

  testWidgets('the undo action still fires', (tester) async {
    final messengerKey = GlobalKey<ScaffoldMessengerState>();
    var undone = 0;
    await tester.pumpWidget(
      MaterialApp(
        scaffoldMessengerKey: messengerKey,
        home: const Scaffold(body: SizedBox.shrink()),
      ),
    );

    messengerKey.currentState!.showSnackBar(
      undoSnackBar(message: 'Dismissed', onUndo: () => undone++),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.text('Undo'));
    await tester.pumpAndSettle();

    expect(undone, 1);
  });
}
