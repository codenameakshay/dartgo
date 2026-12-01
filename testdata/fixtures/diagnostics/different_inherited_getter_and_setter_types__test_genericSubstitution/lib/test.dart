class A<T, U> {
  void set foo(T _) {}
  U get foo => throw 0;
}

class C extends A<int, num> {
  var foo = 0;
}
