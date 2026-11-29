import 'package:flutter/widgets.dart';
import 'dart:async';
void foo(BuildContext context, StreamSubscription<void> s) async {
  s.onData((_) {
    Navigator.of(context);
  });
}
