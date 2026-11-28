class C {
  bool x() => true;
}

f(C? c) {
  return c?.x();
}
