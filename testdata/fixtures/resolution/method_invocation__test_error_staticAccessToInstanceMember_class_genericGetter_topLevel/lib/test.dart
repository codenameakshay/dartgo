class A<T> {
  T Function() get foo => throw 0;
}

var x = A.foo();
