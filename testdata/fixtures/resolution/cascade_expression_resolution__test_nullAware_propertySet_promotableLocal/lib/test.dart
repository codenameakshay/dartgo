abstract class C {
  int? x;
  void f(int i);
}

test(C c, int? i) {
  c..x ??= i!..f(i!);
}
