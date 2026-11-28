m() {
  var a = new A();
  a.n(() => 0);
}
class A {
  n(void f(int i)) {}
}
