class A {
  T m<T>(T value) => value;
}

class B extends A {
  int f() => super.m<int>.call(0);
}
