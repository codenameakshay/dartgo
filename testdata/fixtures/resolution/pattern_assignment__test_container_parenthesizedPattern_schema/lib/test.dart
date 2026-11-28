void f(int a) {
  (a) = g();
}

T g<T>() => throw 0;
