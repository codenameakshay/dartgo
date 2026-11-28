class C {
  bool x() => true;
}

void f(C? c) {
  c?.x();
}
