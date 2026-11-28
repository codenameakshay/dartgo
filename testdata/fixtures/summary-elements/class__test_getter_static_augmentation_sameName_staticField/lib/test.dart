class A {
  static int foo = 0;
}
augment class A {
  augment static int get foo => 0;
}
