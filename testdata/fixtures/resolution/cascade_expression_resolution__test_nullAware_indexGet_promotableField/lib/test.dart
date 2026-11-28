class C {
  final D? _d;
  C(this._d);
}

abstract class D {
  void f();
  void g();
  D operator[](int i);
}

test(C c) {
  c.._d?[0].f().._d?.g();
}
