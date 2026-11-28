class C {
  double call(int p) => 0.0;
}

void f(C c) {
  c.call(0);
}
