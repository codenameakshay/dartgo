import 'package:flutter/widgets.dart';
void foo(BuildContext context, Future<void> f) async {
  f.then((_) {
    Navigator.of(context);
  });
}
