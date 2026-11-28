class Foo<T extends Iterable<int>> {
  void method(T iterable) {
    for (String i in iterable) {
      i;
    }
  }
}
