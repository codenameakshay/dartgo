abstract class C {
  D? get d;
}

abstract class D {
  void f(int i);
  void g(int i);
}

test(C c, int? i) {
  c..d?.f(i!)..d?.g(i!);
}
