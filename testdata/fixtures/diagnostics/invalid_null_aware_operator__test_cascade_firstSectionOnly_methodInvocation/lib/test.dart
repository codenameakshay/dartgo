class C {
  int method() => 0;
}

f(C c) {
  // Note: no diagnostic on the second `..method()`.
  c?..method()..method();
}
