class A {
  int? foo() => 0;
}

main() {
  A a = A()..foo()?.abs();
  a;
}
