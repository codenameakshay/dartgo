void f() {
  T g<T>({required T a}) => throw 0;
  g(a: 0);
}
