class A<T> {
  T foo() => throw 0;

  void bar() {
    this.foo();
  }
}
