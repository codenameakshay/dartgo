enum E {
  v;
  void set foo(int _) {}
}

augment enum E {;
  augment final int foo = 0;
}
