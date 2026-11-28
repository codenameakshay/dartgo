extension A on int {
  static int get foo => 0;
}

augment extension A {
  augment static int foo = 1;
}
