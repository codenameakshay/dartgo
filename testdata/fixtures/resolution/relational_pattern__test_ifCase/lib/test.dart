class A {
  bool operator ==(_) => true;
}

void f(A x) {
  if (x case == 0) {}
}
