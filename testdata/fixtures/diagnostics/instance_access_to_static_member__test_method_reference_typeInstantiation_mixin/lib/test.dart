mixin A {
  static m<T>() {}
}
f(A a) {
  a.m<int>;
}
