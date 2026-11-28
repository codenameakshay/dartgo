import 'package:meta/meta.dart';
void f(C a) async {
  -a;
}
class C {
  @awaitNotRequired
  Future<int> operator -() async => 7;
}
