import 'package:flutter/widgets.dart';
void send(BuildContext context) {}
void f(BuildContext context) async {
  await 1;
  send(context);
}
