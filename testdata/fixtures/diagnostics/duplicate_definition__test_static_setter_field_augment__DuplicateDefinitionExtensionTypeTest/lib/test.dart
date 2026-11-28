extension type E(int it) {
  static void set foo(_) {}
}

augment extension type E {
  augment static abstract int foo;
}
