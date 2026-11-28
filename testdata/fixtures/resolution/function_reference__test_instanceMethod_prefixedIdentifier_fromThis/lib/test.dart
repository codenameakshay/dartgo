class A {
  void bar<T>() {}
}

abstract class B {
  A get foo;
  void f() {
    foo.bar<int>;
  }
}
