import 'package:flutter/widgets.dart';
void foo(BuildContext context) async {
  Future.wait([], cleanUp: (_) {
    Navigator.of(context);
  });
}
