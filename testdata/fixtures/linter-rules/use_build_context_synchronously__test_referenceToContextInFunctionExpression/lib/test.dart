import 'package:flutter/widgets.dart';

void foo(BuildContext context) async {
  () async {
    await f();
    Navigator.of(context);
  }();
}

Future<void> f() async {}
