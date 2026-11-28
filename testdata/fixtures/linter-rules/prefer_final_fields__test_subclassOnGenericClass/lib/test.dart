abstract class C<T> {
  int _x = 0;
}

class D extends C<int> {
  void f() {
    _x = 1;
  }
}
