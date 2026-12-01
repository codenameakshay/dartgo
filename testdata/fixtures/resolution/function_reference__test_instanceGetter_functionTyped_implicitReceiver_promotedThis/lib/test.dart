abstract class A {
  void f() {
    if (this is B) {
      foo<int>;
    }
  }
}

abstract class B extends A {
  late void Function<T>(T) foo;
}
