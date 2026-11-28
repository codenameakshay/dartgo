void f(A x) {
  if (x case R<int> _) {}
}

final class A extends R<num> {}
class R<T> {}
