enum E {
  v;
  static void set foo(_) {}
}

augment enum E {;
  augment static abstract int foo;
}
