extension type E(int it) {
  int get foo => 0;
}

augment extension type E {
  augment abstract int foo;
}
