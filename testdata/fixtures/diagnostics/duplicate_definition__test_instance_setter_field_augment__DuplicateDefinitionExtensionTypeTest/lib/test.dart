extension type E(int it) {
  void set foo(int _) {}
}

augment extension type E {
  augment abstract int foo;
}
