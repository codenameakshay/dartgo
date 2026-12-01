extension E<T> on T {
  T foo<U>() => throw 0;
}

void f(Never? x) {
  (x).foo<int>;
}
