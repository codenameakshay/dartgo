abstract class A {
  late void Function<T>(T) foo;

  bar() {
    foo<int>;
  }
}

