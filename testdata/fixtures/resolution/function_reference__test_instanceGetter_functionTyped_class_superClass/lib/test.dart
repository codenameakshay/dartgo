abstract class A {
  late void Function<T>(T) foo;
}

abstract class B extends A {
  void f() {
    foo<int>;
  }
}
