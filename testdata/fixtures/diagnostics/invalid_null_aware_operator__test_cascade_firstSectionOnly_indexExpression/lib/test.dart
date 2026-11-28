class C {
  int operator[](int index) => 0;
}

f(C c) {
  // Note: no diagnostic on the second `..[0]`.
  c?..[0]..[0];
}
