void f(A x) {
  if (x case R<String> _) {}
}

enum A<T> implements R<T> {
  v1<int>(),
  v2<double>(),
}

class R<T> {}
