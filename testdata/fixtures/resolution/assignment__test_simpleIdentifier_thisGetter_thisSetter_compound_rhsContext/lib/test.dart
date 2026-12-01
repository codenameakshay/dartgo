T valueOfType<T>() => throw 0;

class C {
  int get x => 0;
  set x(num _) {}

  void f() {
    x += valueOfType();
  }
}
