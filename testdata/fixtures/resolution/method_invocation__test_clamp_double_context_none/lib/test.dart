T f<T>() => throw Error();
g(double a) {
  a.clamp(f(), f());
}
