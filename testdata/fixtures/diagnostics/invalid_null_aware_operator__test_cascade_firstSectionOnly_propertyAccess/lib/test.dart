class C {
  int get property => 0;
}

f(C c) {
  // Note: no diagnostic on the second `..property`.
  c?..property..property;
}
