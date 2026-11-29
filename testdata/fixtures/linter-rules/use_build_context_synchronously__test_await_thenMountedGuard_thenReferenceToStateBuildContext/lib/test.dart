import 'package:flutter/widgets.dart';

abstract class C extends State<StatefulWidget> {
  void foo(BuildContext context) async {
    await f();
    if (context.mounted) return;
    Navigator.of(this.context);
  }
}

Future<void> f() async {}
