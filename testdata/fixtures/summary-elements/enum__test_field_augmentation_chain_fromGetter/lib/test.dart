enum A {
  v;
  int get foo => 0;
}

augment enum A {;
  augment final int foo = 1;
}
