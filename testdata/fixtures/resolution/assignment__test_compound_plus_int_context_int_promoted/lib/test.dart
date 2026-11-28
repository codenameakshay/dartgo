T f<T>() => throw Error();
g(num a) {
  if (a is int) {
    a += f();
  }
}
