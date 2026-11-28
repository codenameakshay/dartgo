typedef A<T> = (T, T);

void f(A<int> a) {
  A<String> b = a;
}
