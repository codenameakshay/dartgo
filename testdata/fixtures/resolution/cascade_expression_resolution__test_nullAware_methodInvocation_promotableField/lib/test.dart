class C {
  final D? _d;
  C(this._d);
}

abstract class D {
  void f();
  void g();
}

test(C c) {
  c.._d?.f().._d?.g();
}
