class A {
  void bar<T>() {}
}

extension on B {
  A get foo => A();
}

abstract class B {
  void f() {
    foo.bar<int>;
  }
}
