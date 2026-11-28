extension E on int {
  static void set foo(_) {}
}

augment extension E {
  augment static abstract int foo;
}
