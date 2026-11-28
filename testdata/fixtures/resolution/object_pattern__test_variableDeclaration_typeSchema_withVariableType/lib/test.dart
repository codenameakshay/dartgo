void f() {
  var A(foo: int a) = new A();
}

class A<T> {
  T get foo => throw 0;
}
