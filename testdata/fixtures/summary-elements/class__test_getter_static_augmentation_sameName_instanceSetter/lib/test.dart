class A {
  set foo(int _) {}
}
augment class A {
  augment static int get foo => 0;
}
