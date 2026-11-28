abstract class C {
  D get d;
  void f(int i);
}

abstract class D {
  int? operator[](int i);
  operator[]=(int i, int? j);
}

test(C c, int? i) {
  c..d[0] ??= i!..f(i!);
}
