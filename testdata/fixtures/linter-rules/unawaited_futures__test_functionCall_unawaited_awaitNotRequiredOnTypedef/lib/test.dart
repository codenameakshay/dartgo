import 'package:meta/meta.dart';
void f(C c) async {
  c.td();
}
@awaitNotRequired
typedef Td = Future<void> Function();
abstract class C {
  Td td = () async {};
}
