import 'package:meta/meta.dart';
void f(D d) async {
  d.p;
}
abstract class C {
  @awaitNotRequired
  Future<int> get p;
}
class D extends C {
  Future<int> p = Future.value(7);
}
