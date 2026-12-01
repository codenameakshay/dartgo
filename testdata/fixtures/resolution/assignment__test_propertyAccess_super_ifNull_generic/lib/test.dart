class A<T> {
  T? get x => null;
  set x(T? value) {}
}

class B extends A<int> {
  void f() {
    super.x ??= 1;
  }
}
