class A<T> {
  T m<U>(T value, U other) => value;
}

class B extends A<int> {
  int f() => super.m<String>(0, 's');
}
