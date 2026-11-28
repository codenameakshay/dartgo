void f(A x) {
  if (x case R<int> _) {}
}

enum A implements R<num> { v }
class R<T> {}
