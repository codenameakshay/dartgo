class A {
  late void Function<T>(T) foo;
}

bar(A a) {
  a.foo<int>;
}
