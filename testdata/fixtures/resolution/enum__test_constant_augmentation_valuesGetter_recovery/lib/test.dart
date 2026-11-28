enum A {
  v1
}

augment enum A {;
  static int get values => 0;
}

augment enum A {
  v2
}

void f() {
  A.values;
}
