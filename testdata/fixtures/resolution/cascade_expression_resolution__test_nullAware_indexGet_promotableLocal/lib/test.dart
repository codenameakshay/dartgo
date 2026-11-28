abstract class C {
  D? get d;
}

abstract class D {
  void f(int i);
  void g(int i);
  D operator[](int i);
}

test(C c, int? i) {
  c..d?[0].f(i!)..d?.g(i!);
}

