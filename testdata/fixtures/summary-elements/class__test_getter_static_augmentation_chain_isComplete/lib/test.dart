class A {
  static int get foo;
}

augment class A {
  augment static int get foo => 0;
}

augment class A {
  augment static int get foo;
}
