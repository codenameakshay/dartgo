import 'package:meta/meta.dart';

class A {
  void _foo() {}
}

extension type E(A it) implements A {
  @redeclare
  void _foo() {}
}
