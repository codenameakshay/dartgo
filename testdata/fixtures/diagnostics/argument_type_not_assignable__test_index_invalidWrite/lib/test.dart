class A {
  operator []=(int index, int value) {}
}
f(A a) {
  a['0'] = 0;
}