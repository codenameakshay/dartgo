abstract class C {
  D? get d;
}

abstract class D {
  void f(int i);
  void g(int i);
  D get d;
}

test(C c, int? i) {
  c..d?.d.f(i!)..d?.g(i!);
}

