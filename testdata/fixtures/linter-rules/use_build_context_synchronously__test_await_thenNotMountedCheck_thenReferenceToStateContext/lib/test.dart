import 'package:flutter/widgets.dart';

abstract class C extends State<StatefulWidget> {
  void foo() async {
    await f();
    if (!context.mounted) return;
    Navigator.of(context);
  }
}

Future<void> f() async {}
