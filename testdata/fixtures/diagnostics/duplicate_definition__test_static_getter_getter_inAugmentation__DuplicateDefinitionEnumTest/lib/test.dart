enum E {
  v;
  static int get foo => 0;
}

augment enum E {;
  static int get foo => 0;
}
