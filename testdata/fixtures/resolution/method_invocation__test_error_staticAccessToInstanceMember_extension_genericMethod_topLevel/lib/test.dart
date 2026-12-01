extension E<T> on List<T> {
  T foo() => throw 0;
}

var x = E.foo();
