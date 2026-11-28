void f() {
  try {} on B catch (_) {}
}

abstract class A implements Error {}
abstract class B extends A {}
