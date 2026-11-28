class A<T> {
  m(T t) {}
}
f(A<String> a) {
  a.m(1);
}