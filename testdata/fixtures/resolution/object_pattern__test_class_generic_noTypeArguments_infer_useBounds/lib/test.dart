class A<T extends num> {}

void f(Object? x) {
  switch (x) {
    case A():
      break;
  }
}
