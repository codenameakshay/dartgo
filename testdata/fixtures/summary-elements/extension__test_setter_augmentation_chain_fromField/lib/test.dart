extension A on int {
  static int foo = 0;
}

augment extension A {
  augment static set foo(int _) {}
}
