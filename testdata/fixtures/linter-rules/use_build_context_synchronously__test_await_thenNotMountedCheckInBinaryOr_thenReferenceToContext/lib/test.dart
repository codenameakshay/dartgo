import 'package:flutter/widgets.dart';

void foo(BuildContext context) async {
  await f();
  if (1 == 2 || !context.mounted) return;
  Navigator.of(context);
}

Future<void> f() async {}
