class A {
  static void foo() {}
}
augment class A {
  augment static int get foo => 0;
}
