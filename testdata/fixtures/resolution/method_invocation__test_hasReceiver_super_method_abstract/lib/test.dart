abstract class A {
  T m<T>(T value);
}

abstract class B extends A {
  int f() => super.m<int>(0);
}
