import 'package:meta/meta.dart';

@awaitNotRequired
typedef Td = Future<void> Function();

void f(Td p) async {
  p();
}
