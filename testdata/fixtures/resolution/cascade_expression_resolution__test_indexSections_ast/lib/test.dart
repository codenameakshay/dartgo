class A {
  dynamic operator[](int index) => 0;
  operator[]=(int index, dynamic value) {}
}

void f(A a) {
  a..[0]..[1] = 1..[2] += 1..[3] ??= 1;
}
