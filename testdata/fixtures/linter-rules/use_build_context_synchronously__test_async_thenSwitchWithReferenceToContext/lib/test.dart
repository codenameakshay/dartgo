import 'package:flutter/widgets.dart';

void foo(BuildContext context) async {
  await c();
  switch (1) {
    case 1:
      Navigator.of(context);
      break;
  }
}

Future<void> c() async {}
