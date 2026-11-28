class A<T> {
  T foo() => throw 0;
}

class B extends A<int> {
  void bar() {
    this.foo();
  }
}
