class A {
  set foo(num value) {}
}
extension E on A {
  set foo(value) {}
}
extension F on A {
  set foo(bool value) {}
}
void f(A a) {
  E(a).foo = 'value';
}
