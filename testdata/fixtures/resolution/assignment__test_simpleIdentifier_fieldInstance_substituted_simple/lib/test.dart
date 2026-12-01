class A<T> {
  late T x;
}

class B extends A<num> {
  void f() {
    x = 2;
  }
}
