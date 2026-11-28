import 'package:meta/meta.dart';
void f(C c) async {
  c.p;
}
abstract class C {
  @awaitNotRequired
  Future<int> get p;
}
