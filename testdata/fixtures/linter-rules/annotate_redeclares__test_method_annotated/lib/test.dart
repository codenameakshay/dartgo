import 'package:meta/meta.dart';
class A {
  void m() {}
}

extension type E(A a) implements A {
  @redeclare
  void m() {}
}
