import 'package:flutter/widgets.dart';

Future<int> f(BuildContext context) async => 0;

void foo(BuildContext context) async {
  var x = 1 == 2 ? await f(context) : 7;
}
