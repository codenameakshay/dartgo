void f() {
  try {} on A catch (_) {}
}

abstract class A implements Error {}
