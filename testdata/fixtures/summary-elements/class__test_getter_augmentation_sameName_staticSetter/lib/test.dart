class A {
  static set foo(int _) {}
}
augment class A {
  augment int get foo => 0;
}
