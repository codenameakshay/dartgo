import 'package:flutter/widgets.dart';
void foo(BuildContext context, Future<void> f) async {
  f.then((_) {
    if (!context.mounted) return;
    Navigator.of(context);
  });
}
