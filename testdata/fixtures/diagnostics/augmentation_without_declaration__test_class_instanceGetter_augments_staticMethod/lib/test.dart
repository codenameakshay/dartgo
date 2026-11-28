class A {
  static void foo() {}
}
augment class A {
  augment int get foo => 0;
}
