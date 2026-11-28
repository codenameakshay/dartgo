class A {
  bool operator >(A other) => true;
}

void f(A x) {
  switch (x) {
    case > 0:
      break;
  }
}
