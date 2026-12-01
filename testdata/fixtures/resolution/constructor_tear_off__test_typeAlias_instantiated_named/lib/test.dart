class A<T> {
  A.foo();
}
typedef TA = A<int>;

bar() {
  TA.foo;
}
