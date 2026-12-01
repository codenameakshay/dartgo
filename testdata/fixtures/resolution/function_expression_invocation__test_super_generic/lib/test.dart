class A<T> {
  T call(T value) => value;
}

class B extends A<int> {
  @override
  int call(int value) => value * 2;

  int f() => super(1);
}
