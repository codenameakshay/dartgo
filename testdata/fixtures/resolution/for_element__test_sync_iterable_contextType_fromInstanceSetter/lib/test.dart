T g<T>() => throw 0;

class C {
  set x(int value) {}

  void f() {
    [for (x in g()) 0];
  }
}
