extension E<T> on T? {
  T foo() => throw 0;
}

void f(int? a) {
  a.foo();
}
