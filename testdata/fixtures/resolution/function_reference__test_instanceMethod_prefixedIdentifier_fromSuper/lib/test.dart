class A {
  void bar<T>() {}
}

abstract class B {
  A get foo;
}

abstract class C extends B {
  void f() {
    foo.bar<int>;
  }
}
