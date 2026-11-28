class A {
  int operator [](int index) => 0;
}
f(A a) {
  a['0'];
}