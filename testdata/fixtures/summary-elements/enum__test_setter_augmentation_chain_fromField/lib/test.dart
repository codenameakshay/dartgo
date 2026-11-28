enum A {
  v;
  final int foo = 0;
}

augment enum A {;
  augment set foo(int _) {}
}
