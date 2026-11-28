void test<T>(T t) {}

void f<S>(S s) {
  if (s is int) {
    test(s);
  }
}

