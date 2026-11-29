import 'package:flutter/widgets.dart';
void foo(BuildContext context, Future<void> f) async {
  f.catchError(test: (_) => false, (_) {
    Navigator.of(context);
  });
}
