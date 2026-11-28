void bar<T extends void Function<U>(U)>(T foo) {
  foo<int>;
}
