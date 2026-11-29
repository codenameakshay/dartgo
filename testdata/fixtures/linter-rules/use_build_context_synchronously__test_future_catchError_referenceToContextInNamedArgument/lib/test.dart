import 'package:flutter/widgets.dart';
void foo(BuildContext context, Future<void> f) async {
  f.catchError((_) {}, test: (_) {
    Navigator.of(context);
    return false;
  });
}
