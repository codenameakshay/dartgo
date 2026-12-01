class A {
  T m<T>(T value) => value;
}
void f(A a, String m) {
  a..m(m);
}
