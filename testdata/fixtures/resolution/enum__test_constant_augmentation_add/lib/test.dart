enum A {
  v1
}

augment enum A {
  v2
}

void f() {
  A.v2;
}
